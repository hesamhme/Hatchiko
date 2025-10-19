package server

import (
	"QueraMQ/queue"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTopic(t *testing.T) {
	topic := NewTopic("test_topic")
	
	assert.NotNil(t, topic)
	assert.Equal(t, "test_topic", topic.Name)
	assert.NotNil(t, topic.MQ)
	assert.NotNil(t, topic.Subscribers)
	assert.Empty(t, topic.Subscribers)
}

func TestTopic_GetMessageQueue(t *testing.T) {
	topic := NewTopic("test_topic")
	mq := topic.GetMessageQueue()
	
	assert.NotNil(t, mq)
	assert.Equal(t, 0, mq.Len())
}

func TestTopic_Subscribe(t *testing.T) {
	topic := NewTopic("test_topic")
	
	msgChan := topic.Subscribe("client1")
	
	assert.NotNil(t, msgChan)
	assert.Len(t, topic.Subscribers, 1)
	assert.Equal(t, msgChan, topic.Subscribers["client1"])
}

func TestTopic_Subscribe_MultipleClients(t *testing.T) {
	topic := NewTopic("test_topic")
	
	chan1 := topic.Subscribe("client1")
	chan2 := topic.Subscribe("client2")
	chan3 := topic.Subscribe("client3")
	
	assert.Len(t, topic.Subscribers, 3)
	assert.NotEqual(t, chan1, chan2)
	assert.NotEqual(t, chan2, chan3)
	assert.NotEqual(t, chan1, chan3)
}

func TestTopic_Unsubscribe(t *testing.T) {
	topic := NewTopic("test_topic")
	
	topic.Subscribe("client1")
	topic.Subscribe("client2")
	
	assert.Len(t, topic.Subscribers, 2)
	
	topic.Unsubscribe("client1")
	
	assert.Len(t, topic.Subscribers, 1)
	assert.NotContains(t, topic.Subscribers, "client1")
	assert.Contains(t, topic.Subscribers, "client2")
}

func TestTopic_Unsubscribe_NonexistentClient(t *testing.T) {
	topic := NewTopic("test_topic")
	
	topic.Subscribe("client1")
	
	assert.Len(t, topic.Subscribers, 1)
	
	topic.Unsubscribe("nonexistent")
	
	assert.Len(t, topic.Subscribers, 1)
	assert.Contains(t, topic.Subscribers, "client1")
}

func TestTopic_Publish(t *testing.T) {
	topic := NewTopic("test_topic")
	
	msgChan := topic.Subscribe("client1")
	
	content := "test message"
	priority := 5
	
	done := make(chan bool, 1)
	go func() {
		msg := <-msgChan
		assert.Equal(t, content, msg.Content)
		assert.Equal(t, priority, msg.Priority)
		assert.NotEmpty(t, msg.ID.String())
		done <- true
	}()
	
	topic.Publish(content, priority)
	
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Message not received within timeout")
	}
}

func TestTopic_Publish_MultipleSubscribers(t *testing.T) {
	topic := NewTopic("test_topic")
	
	chan1 := topic.Subscribe("client1")
	chan2 := topic.Subscribe("client2")
	chan3 := topic.Subscribe("client3")
	
	content := "broadcast message"
	priority := 3
	
	receivedCount := 0
	done := make(chan bool, 3)
	
	go func() {
		msg := <-chan1
		assert.Equal(t, content, msg.Content)
		assert.Equal(t, priority, msg.Priority)
		done <- true
	}()
	
	go func() {
		msg := <-chan2
		assert.Equal(t, content, msg.Content)
		assert.Equal(t, priority, msg.Priority)
		done <- true
	}()
	
	go func() {
		msg := <-chan3
		assert.Equal(t, content, msg.Content)
		assert.Equal(t, priority, msg.Priority)
		done <- true
	}()
	
	topic.Publish(content, priority)
	
	for i := 0; i < 3; i++ {
		select {
		case <-done:
			receivedCount++
		case <-time.After(100 * time.Millisecond):
			t.Fatal("Not all subscribers received message within timeout")
		}
	}
	
	assert.Equal(t, 3, receivedCount)
}

func TestTopic_Publish_NoSubscribers(t *testing.T) {
	topic := NewTopic("test_topic")
	
	content := "orphaned message"
	priority := 1
	
	assert.NotPanics(t, func() {
		topic.Publish(content, priority)
	})
	
	mq := topic.GetMessageQueue()
	assert.Equal(t, 1, mq.Len())
}

func TestTopic_Publish_MessageQueue(t *testing.T) {
	topic := NewTopic("test_topic")
	
	content1 := "message1"
	content2 := "message2"
	content3 := "message3"
	
	topic.Publish(content1, 3)
	topic.Publish(content2, 1)
	topic.Publish(content3, 2)
	
	mq := topic.GetMessageQueue()
	assert.Equal(t, 3, mq.Len())
	
	msg1 := mq.Pop().(*queue.Message)
	msg2 := mq.Pop().(*queue.Message)
	msg3 := mq.Pop().(*queue.Message)
	
	assert.Equal(t, content2, msg1.Content)
	assert.Equal(t, content3, msg2.Content)
	assert.Equal(t, content1, msg3.Content)
}

func TestTopic_ConcurrentPublishSubscribe(t *testing.T) {
	topic := NewTopic("test_topic")
	
	msgChan := topic.Subscribe("client1")
	
	done := make(chan bool, 10)
	receivedCount := 0
	var mu sync.Mutex
	
	go func() {
		timeout := time.After(500 * time.Millisecond)
		for receivedCount < 10 {
			select {
			case <-msgChan:
				mu.Lock()
				receivedCount++
				mu.Unlock()
			case <-timeout:
				t.Fatalf("Expected 10 messages, received %d", receivedCount)
				return
			}
		}
	}()
	
	for i := 0; i < 10; i++ {
		go func(content string, priority int) {
			topic.Publish(content, priority)
			done <- true
		}("message"+string(rune(i)), i)
	}
	
	for i := 0; i < 10; i++ {
		<-done
	}
	
	time.Sleep(100 * time.Millisecond)
	
	mu.Lock()
	finalCount := receivedCount
	mu.Unlock()
	
	assert.Equal(t, 10, finalCount)
}

func TestTopic_SubscribeAfterPublish(t *testing.T) {
	topic := NewTopic("test_topic")
	
	content := "early message"
	priority := 1
	
	topic.Publish(content, priority)
	
	msgChan := topic.Subscribe("late_client")
	
	select {
	case <-msgChan:
		t.Fatal("Late subscriber should not receive early message")
	case <-time.After(50 * time.Millisecond):
	}
	
	topic.Publish("new message", 2)
	
	select {
	case msg := <-msgChan:
		assert.Equal(t, "new message", msg.Content)
		assert.Equal(t, 2, msg.Priority)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Late subscriber should receive new message")
	}
}