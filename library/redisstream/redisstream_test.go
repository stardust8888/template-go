package redisstream

import (
	"context"
	"fmt"
	"template-go/conf"
	"template-go/db/redis"
	"template-go/logs"
	"template-go/utils"
	"testing"
	"time"
)

type testMessage struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

// resetStream 清理上次测试残留的 stream 与消费组
func resetStream(t *testing.T, c *Client, stream string) {
	t.Helper()
	ctx := context.Background()
	_ = c.client.Del(ctx, stream).Err()
}

// TestAddAndConsume 验证写入后被消费组消费并自动 ack
func TestAddAndConsume(t *testing.T) {
	conf.Init()
	logs.InitLogger("test.log")
	redis.Init()
	c := New(redis.GetRedisClient())
	stream := StreamTest
	resetStream(t, c, stream)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	received := make(chan *testMessage, 1)
	go func() {
		_ = ConsumeJSON(ctx, c, Options{
			Stream: stream,
			Group:  GroupTest,
			Start:  StartID,
		}, func(ctx context.Context, msg *testMessage) error {
			select {
			case received <- msg:
				fmt.Println("received", utils.ToJson(msg))
			default:
			}
			return nil
		})
	}()

	// 等消费组建立后再写入
	time.Sleep(300 * time.Millisecond)

	id, err := c.Add(ctx, stream, &testMessage{ID: 7, Content: "hello"}, 0)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if id == "" {
		t.Fatal("add 返回空 id")
	}

	select {
	case msg := <-received:
		fmt.Println(utils.ToJson(msg))
		if msg.ID != 7 || msg.Content != "hello" {
			t.Fatalf("unexpected message: %+v", msg)
		}
	case <-ctx.Done():
		t.Fatal("等待消息超时")
	}

	// 消费成功后应被 ack，pending 归零
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pending, err := c.Pending(context.Background(), stream, GroupTest)
		if err == nil && pending.Count == 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("消息未被确认，pending: %+v", mustPending(t, c, stream))
}

func mustPending(t *testing.T, c *Client, stream string) any {
	t.Helper()
	pending, err := c.Pending(context.Background(), stream, GroupTest)
	if err != nil {
		return err
	}
	return pending
}
