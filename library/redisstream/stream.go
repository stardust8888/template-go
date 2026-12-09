package redisstream

const (
	StreamTest       = "TestRedisStream"
	StreamUserOutbox = "StreamUserOutbox"
)

// Group 消费组名：同一条消息在同组内只会被一个消费者处理
const (
	GroupTest       = "GroupTest"
	GroupUserOutbox = "GroupUserOutbox"
)
