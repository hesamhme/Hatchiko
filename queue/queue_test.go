package queue

import (
	"container/heap"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMessageQueue(t *testing.T) {
	mq := NewMessageQueue()
	assert.NotNil(t, mq)
	assert.Equal(t, 0, mq.Len())
}

func TestMessageQueue_Len(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	assert.Equal(t, 0, mq.Len())
	
	mq.Push(&Message{Content: "test1"})
	assert.Equal(t, 1, mq.Len())
	
	mq.Push(&Message{Content: "test2"})
	assert.Equal(t, 2, mq.Len())
}

func TestMessageQueue_Less(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	msg1 := &Message{Priority: 1, Index: 0}
	msg2 := &Message{Priority: 2, Index: 1}
	*mq = append(*mq, msg1, msg2)
	
	assert.True(t, mq.Less(0, 1))
	
	msg1.Priority = 3
	assert.False(t, mq.Less(0, 1))
}

func TestMessageQueue_Swap(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	msg1 := &Message{Content: "test1", Index: 0}
	msg2 := &Message{Content: "test2", Index: 1}
	*mq = append(*mq, msg1, msg2)
	
	mq.Swap(0, 1)
	
	assert.Equal(t, 1, msg1.Index)
	assert.Equal(t, 0, msg2.Index)
	assert.Equal(t, msg2, (*mq)[0])
	assert.Equal(t, msg1, (*mq)[1])
}

func TestMessageQueue_Push(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	msg := &Message{Content: "test", Priority: 1}
	mq.Push(msg)
	
	assert.Equal(t, 1, mq.Len())
	assert.Equal(t, 0, msg.Index)
	assert.Equal(t, msg, (*mq)[0])
}

func TestMessageQueue_Pop(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	msg1 := &Message{Content: "test1", Priority: 1}
	msg2 := &Message{Content: "test2", Priority: 2}
	
	mq.Push(msg1)
	mq.Push(msg2)
	
	popped := mq.Pop().(*Message)
	
	assert.Equal(t, 1, mq.Len())
	assert.Equal(t, -1, popped.Index)
	assert.Equal(t, msg2, popped)
	assert.Equal(t, msg1, (*mq)[0])
}

func TestMessageQueue_HeapProperty(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	messages := []*Message{
		{Content: "high", Priority: 3},
		{Content: "low", Priority: 1},
		{Content: "medium", Priority: 2},
	}
	
	for _, msg := range messages {
		mq.Push(msg)
	}
	
	heap.Init(mq)
	
	popped1 := heap.Pop(mq).(*Message)
	popped2 := heap.Pop(mq).(*Message)
	popped3 := heap.Pop(mq).(*Message)
	
	assert.Equal(t, "low", popped1.Content)
	assert.Equal(t, "medium", popped2.Content)
	assert.Equal(t, "high", popped3.Content)
}

func TestMessageQueue_ConcurrentAccess(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	done := make(chan bool, 10)
	
	for i := 0; i < 10; i++ {
		go func(priority int) {
			msg := &Message{Content: "test", Priority: priority}
			mq.Push(msg)
			done <- true
		}(i)
	}
	
	for i := 0; i < 10; i++ {
		<-done
	}
	
	assert.GreaterOrEqual(t, mq.Len(), 1)
	assert.LessOrEqual(t, mq.Len(), 10)
}

func TestMessage_Fields(t *testing.T) {
	msg := &Message{
		Content:  "test content",
		Priority: 5,
		Index:    0,
	}
	
	assert.Equal(t, "test content", msg.Content)
	assert.Equal(t, 5, msg.Priority)
	assert.Equal(t, 0, msg.Index)
	assert.NotEqual(t, "", msg.ID.String())
}

func TestMessageQueue_EmptyPop(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	assert.Panics(t, func() {
		mq.Pop()
	})
}

func TestMessageQueue_SingleElement(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	msg := &Message{Content: "single", Priority: 1}
	mq.Push(msg)
	
	assert.Equal(t, 1, mq.Len())
	
	popped := mq.Pop().(*Message)
	assert.Equal(t, msg, popped)
	assert.Equal(t, 0, mq.Len())
}

func TestMessageQueue_PriorityOrder(t *testing.T) {
	mq := NewMessageQueue().(*MessageQueue)
	
	priorities := []int{5, 1, 3, 2, 4}
	expectedOrder := []int{1, 2, 3, 4, 5}
	
	for _, p := range priorities {
		msg := &Message{Content: "test", Priority: p}
		mq.Push(msg)
	}
	
	heap.Init(mq)
	
	var actualOrder []int
	for mq.Len() > 0 {
		msg := heap.Pop(mq).(*Message)
		actualOrder = append(actualOrder, msg.Priority)
	}
	
	assert.Equal(t, expectedOrder, actualOrder)
}