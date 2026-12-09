package redisstream

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"template-go/logs"
	"template-go/utils/tool/jsoniter"
)

var (
	ErrNoStream   = errors.New("redisstream: no stream")
	ErrNilHandler = errors.New("redisstream: nil handler")
)

// 消费组创建时的起始位置
const (
	StartID   = "0" // 从 stream 第一条消息开始消费（含建组前的历史消息）
	StartTail = "$" // 只消费建组之后新写入的消息
)

// Handler 消息处理函数。handler 返回 error 时消息不确认（留在 pending 中可被重试），
// 返回 nil 时自动 XACK。panic 会被捕获并按 error 处理。
type Handler func(ctx context.Context, stream, id string, values map[string]any) error

// Options 消费者配置
type Options struct {
	Stream    string        // stream 名称
	Group     string        // 消费组，空则用 DefaultGroup(stream)
	Consumer  string        // 消费者名，空则用 主机名-pid 保证同组内唯一
	Start     string        // 消费组初始位置，StartID 或 StartTail
	Block     time.Duration // XREADGROUP 阻塞时长，0 用默认 300ms，负值不阻塞
	Batch     int64         // 单次拉取条数
	AutoClaim time.Duration // 定期回收空闲超过该时长的 pending 消息，0 关闭
}

// Client Redis Stream 客户端
type Client struct {
	client redis.UniversalClient
}

func New(client redis.UniversalClient) *Client {
	return &Client{client: client}
}

// Add 写入一条消息，values 会自动转成 map[string]any。
// payload 为 map 时直接使用，其余类型(含结构体)序列化为 JSON 存到 data 字段。
func (c *Client) Add(ctx context.Context, stream string, payload any, maxLen int64) (string, error) {
	if stream == "" {
		return "", ErrNoStream
	}

	values, err := encode(payload)
	if err != nil {
		return "", err
	}

	args := &redis.XAddArgs{Stream: stream, Values: values}
	if maxLen > 0 {
		// 近似裁剪，避免每条消息都精确计算长度
		args.MaxLen = maxLen
		args.Approx = true
	}

	id, err := c.client.XAdd(ctx, args).Result()
	if err != nil {
		return "", fmt.Errorf("redisstream: xadd %s: %w", stream, err)
	}
	return id, nil
}

// AddMap 直接写入字段键值对，不做 JSON 包装，便于在 redis 客户端里按字段查看
func (c *Client) AddMap(ctx context.Context, stream string, values map[string]any, maxLen int64) (string, error) {
	if stream == "" {
		return "", ErrNoStream
	}

	args := &redis.XAddArgs{Stream: stream, Values: values}
	if maxLen > 0 {
		args.MaxLen = maxLen
		args.Approx = true
	}

	id, err := c.client.XAdd(ctx, args).Result()
	if err != nil {
		return "", fmt.Errorf("redisstream: xadd %s: %w", stream, err)
	}
	return id, nil
}

// Consume 阻塞消费直到 ctx 结束。
// 同组内多条消息按批次串行处理：处理成功才 XACK，失败的消息留在 pending 里，
// 可通过 AutoClaim 或下一轮重投递再次处理（至少一次语义，handler 需自行保证幂等）。
func (c *Client) Consume(ctx context.Context, opts Options, handler Handler) error {
	if opts.Stream == "" {
		return ErrNoStream
	}
	if handler == nil {
		return ErrNilHandler
	}
	opts = opts.withDefault()

	if err := c.ensureGroup(ctx, opts); err != nil {
		return err
	}

	// pending 消息定期回收
	if opts.AutoClaim > 0 {
		go c.autoClaimLoop(ctx, opts, handler)
	}

	for {
		if ctx.Err() != nil {
			return nil
		}

		msgs, err := c.read(ctx, opts)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			// 阻塞超时返回 redis.Nil 属于正常空轮询，继续下一轮
			if errors.Is(err, redis.Nil) {
				continue
			}
			// 连接抖动等瞬时错误，退避后重试，不中断消费
			logs.Error(ctx, "redisstream 读取失败", zap.String("stream", opts.Stream), zap.Error(err))
			if !sleep(ctx, time.Second) {
				return nil
			}
			continue
		}

		c.handle(ctx, opts, handler, msgs)

		// 非阻塞模式下无消息时退避，避免空转
		if len(msgs) == 0 && opts.Block < 0 {
			if !sleep(ctx, defaultBlock) {
				return nil
			}
		}
	}
}

// ConsumeAsync 后台消费，ctx 取消后退出，常用于服务启动时接入
func (c *Client) ConsumeAsync(ctx context.Context, opts Options, handler Handler) {
	go func() {
		if err := c.Consume(ctx, opts, handler); err != nil {
			logs.Error(ctx, "redisstream 消费退出", zap.String("stream", opts.Stream), zap.Error(err))
		}
	}()
}

// ConsumeJSON 消费并把 data 字段反序列化为 T 交给 handler，与 Add 配套
func ConsumeJSON[T any](ctx context.Context, client *Client, opts Options, handler func(ctx context.Context, msg *T) error) error {
	if handler == nil {
		return ErrNilHandler
	}

	return client.Consume(ctx, opts, func(ctx context.Context, stream, id string, values map[string]any) error {
		raw, ok := values[FieldData].(string)
		if !ok {
			return fmt.Errorf("缺少 %s 字段", FieldData)
		}
		msg := new(T)
		if err := jsoniter.UnmarshalFromString(raw, msg); err != nil {
			return fmt.Errorf("反序列化失败: %w", err)
		}
		return handler(ctx, msg)
	})
}

// Pending 查看未确认的消息数量，用于监控积压与排障
func (c *Client) Pending(ctx context.Context, stream, group string) (*redis.XPending, error) {
	return c.client.XPending(ctx, stream, group).Result()
}

// Len 查看 stream 当前长度
func (c *Client) Len(ctx context.Context, stream string) (int64, error) {
	return c.client.XLen(ctx, stream).Result()
}

// read 拉取一批消息。带 Block 时 go-redis 会用 Block+10s 覆盖连接的 ReadTimeout，
// 因此不受 db/redis 里 500ms 读超时的影响
func (c *Client) read(ctx context.Context, opts Options) ([]redis.XMessage, error) {
	streams, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    opts.Group,
		Consumer: opts.Consumer,
		Streams:  []string{opts.Stream, ">"},
		Count:    opts.Batch,
		Block:    opts.Block,
	}).Result()
	if err != nil {
		return nil, err
	}

	for _, s := range streams {
		if s.Stream == opts.Stream {
			return s.Messages, nil
		}
	}
	return nil, nil
}

// handle 逐条处理并确认。失败的消息不 ack，留待重新投递
func (c *Client) handle(ctx context.Context, opts Options, handler Handler, msgs []redis.XMessage) {
	for _, msg := range msgs {
		if err := callHandler(ctx, handler, opts.Stream, msg); err != nil {
			logs.Error(ctx, "redisstream 消息处理失败",
				zap.String("stream", opts.Stream), zap.String("id", msg.ID), zap.Error(err))
			continue
		}

		if err := c.client.XAck(ctx, opts.Stream, opts.Group, msg.ID).Err(); err != nil {
			logs.Error(ctx, "redisstream 消息确认失败",
				zap.String("stream", opts.Stream), zap.String("id", msg.ID), zap.Error(err))
		}
	}
}

// autoClaimLoop 定期把空闲超时的 pending 消息转给本消费者重新处理，
// 覆盖消费者崩溃后消息无人接管的场景
func (c *Client) autoClaimLoop(ctx context.Context, opts Options, handler Handler) {
	// 回收间隔取空闲阈值的一半，避免太频繁
	interval := opts.AutoClaim / 2
	if interval < time.Second {
		interval = time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			result, _, err := c.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
				Stream:   opts.Stream,
				Group:    opts.Group,
				Consumer: opts.Consumer,
				MinIdle:  opts.AutoClaim,
				Start:    StartID,
				Count:    opts.Batch,
			}).Result()
			if err != nil && !errors.Is(err, redis.Nil) {
				if ctx.Err() == nil {
					logs.Error(ctx, "redisstream 回收 pending 失败",
						zap.String("stream", opts.Stream), zap.Error(err))
				}
				continue
			}
			c.handle(ctx, opts, handler, result)
		}
	}
}

// ensureGroup 创建消费组，已存在则忽略。用 MkStream 避免必须先有消息才能建组
func (c *Client) ensureGroup(ctx context.Context, opts Options) error {
	err := c.client.XGroupCreateMkStream(ctx, opts.Stream, opts.Group, opts.Start).Err()
	if err != nil && strings.Contains(err.Error(), "BUSYGROUP") {
		return nil
	}
	if err != nil {
		return fmt.Errorf("redisstream: 创建消费组 %s/%s: %w", opts.Stream, opts.Group, err)
	}
	return nil
}

func callHandler(ctx context.Context, handler Handler, stream string, msg redis.XMessage) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return handler(ctx, stream, msg.ID, msg.Values)
}

func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
