package redispubsub

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"template-go/logs"
	"template-go/utils/tool/jsoniter"
)

var (
	ErrNoChannel  = errors.New("redispubsub: no channel")
	ErrNilHandler = errors.New("redispubsub: nil handler")
)

// Handler 消息处理函数。返回 error 只记录日志，不影响后续消息的消费。
type Handler func(ctx context.Context, channel string, payload []byte) error

// Client Redis 发布订阅客户端
type Client struct {
	client redis.UniversalClient
}

func New(client redis.UniversalClient) *Client {
	return &Client{client: client}
}

// Publish 发布消息。payload 为 string 或 []byte 时原样发送，其余类型序列化为 JSON。
func (c *Client) Publish(ctx context.Context, channel string, payload any) error {
	data, err := encode(payload)
	if err != nil {
		return err
	}

	if err = c.client.Publish(ctx, channel, data).Err(); err != nil {
		return fmt.Errorf("redispubsub: publish %s: %w", channel, err)
	}
	return nil
}

// Subscribe 订阅频道并阻塞消费，直到 ctx 结束。
// 连接异常由 go-redis 自动重连并重新订阅；handler 在消费协程内串行执行，
// 单个 handler 内不要做长时间阻塞的操作，否则积压的消息会被丢弃。
func (c *Client) Subscribe(ctx context.Context, handler Handler, channels ...string) error {
	if len(channels) == 0 {
		return ErrNoChannel
	}
	if handler == nil {
		return ErrNilHandler
	}

	pubsub := c.client.Subscribe(ctx, channels...)
	defer pubsub.Close()

	// 先等订阅确认：订阅失败时立即返回，避免调用方以为已在正常监听
	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("redispubsub: subscribe %v: %w", channels, err)
	}

	msgCh := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-msgCh:
			if !ok {
				return nil
			}
			dispatch(ctx, handler, msg)
		}
	}
}

// SubscribeAsync 后台订阅，ctx 取消后退出，常用于服务启动时接入
func (c *Client) SubscribeAsync(ctx context.Context, handler Handler, channels ...string) {
	go func() {
		if err := c.Subscribe(ctx, handler, channels...); err != nil {
			logs.Error(ctx, "redispubsub 订阅退出", zap.Strings("channels", channels), zap.Error(err))
		}
	}()
}

// SubscribeJSON 订阅并把消息反序列化为 T 后交给 handler，常用于结构化消息分发
func SubscribeJSON[T any](ctx context.Context, client *Client, handler func(ctx context.Context, msg *T) error, channels ...string) error {
	if handler == nil {
		return ErrNilHandler
	}

	return client.Subscribe(ctx, func(ctx context.Context, channel string, payload []byte) error {
		msg := new(T)
		if err := jsoniter.Unmarshal(payload, msg); err != nil {
			return fmt.Errorf("反序列化失败: %w", err)
		}
		return handler(ctx, msg)
	}, channels...)
}

// dispatch 执行 handler，panic 和 error 都只记录日志，保证订阅循环不中断
func dispatch(ctx context.Context, handler Handler, msg *redis.Message) {
	defer func() {
		if r := recover(); r != nil {
			logs.Error(ctx, "redispubsub 消息处理 panic",
				zap.String("channel", msg.Channel), zap.Any("panic", r))
		}
	}()

	if err := handler(ctx, msg.Channel, []byte(msg.Payload)); err != nil {
		logs.Error(ctx, "redispubsub 消息处理失败",
			zap.String("channel", msg.Channel), zap.Error(err))
	}
}

func encode(payload any) (string, error) {
	switch val := payload.(type) {
	case nil:
		return "", nil
	case string:
		return val, nil
	case []byte:
		return string(val), nil
	default:
		data, err := jsoniter.MarshalToString(payload)
		if err != nil {
			return "", fmt.Errorf("redispubsub: marshal payload: %w", err)
		}
		return data, nil
	}
}
