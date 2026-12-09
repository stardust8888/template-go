package redispubsub

import (
	"context"
	"fmt"
	"template-go/conf"
	"template-go/db/redis"
	"template-go/logs"
	"testing"
	"time"
)

type testMessage struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

// TestPubSub 需要本地 redis，未启动时跳过
func TestPubSub(t *testing.T) {
	conf.Init()
	logs.InitLogger("test.log")
	redis.Init()
	client := New(redis.GetRedisClient())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	channel := ChannelTest
	received := make(chan *testMessage, 1)

	go func() {
		_ = SubscribeJSON(ctx, client, func(ctx context.Context, msg *testMessage) error {
			received <- msg
			return nil
		}, channel)
	}()

	// 等订阅建立后再发布
	time.Sleep(100 * time.Millisecond)

	if err := client.Publish(ctx, channel, &testMessage{ID: 1, Content: "hello"}); err != nil {
		t.Fatalf("publish: %v", err)
	}

	select {
	case msg := <-received:
		fmt.Println("receive:", msg)
		if msg.ID != 1 || msg.Content != "hello" {
			t.Fatalf("unexpected message: %+v", msg)
		}
	case <-ctx.Done():
		t.Fatal("等待消息超时")
	}
}
