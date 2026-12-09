package redisstream

import (
	"fmt"
	"os"
	"time"

	"template-go/utils/tool/jsoniter"
)

// FieldData Add/ConsumeJSON 存放序列化内容的字段名
const FieldData = "data"

// 默认值
const (
	defaultBatch = 10
	defaultBlock = 300 * time.Millisecond
	defaultStart = StartTail
)

// withDefault 填充未设置的配置项
func (o Options) withDefault() Options {
	if o.Group == "" {
		o.Group = DefaultGroup(o.Stream)
	}
	if o.Consumer == "" {
		o.Consumer = DefaultConsumer()
	}
	if o.Start != StartID && o.Start != StartTail {
		o.Start = defaultStart
	}
	if o.Batch <= 0 {
		o.Batch = defaultBatch
	}
	// 负值表示不阻塞，0 用默认阻塞时长
	if o.Block == 0 {
		o.Block = defaultBlock
	}
	return o
}

// DefaultGroup 未指定消费组时的默认组名
func DefaultGroup(stream string) string {
	return stream + "_group"
}

// DefaultConsumer 默认消费者名，保证同组内各进程不重名
func DefaultConsumer() string {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}
	return fmt.Sprintf("%s-%d", host, os.Getpid())
}

// encode 把 payload 转成 stream 的字段键值对。
// map 直接展开，其余类型统一序列化到 data 字段，保持写入可读性。
func encode(payload any) (map[string]any, error) {
	switch val := payload.(type) {
	case nil:
		return map[string]any{FieldData: ""}, nil
	case map[string]any:
		return val, nil
	case map[string]string:
		values := make(map[string]any, len(val))
		for k, v := range val {
			values[k] = v
		}
		return values, nil
	case string:
		return map[string]any{FieldData: val}, nil
	case []byte:
		return map[string]any{FieldData: string(val)}, nil
	default:
		raw, err := jsoniter.MarshalToString(payload)
		if err != nil {
			return nil, fmt.Errorf("redisstream: marshal payload: %w", err)
		}
		return map[string]any{FieldData: raw}, nil
	}
}
