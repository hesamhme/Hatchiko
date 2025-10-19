package test

import (
	"QueraMQ/server"
	"encoding/json"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerStartup(t *testing.T) {
	serverAddr := "127.0.0.1:8081"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	conn, err := net.Dial("tcp", serverAddr)
	require.NoError(t, err)
	defer conn.Close()
	
	encoder := json.NewEncoder(conn)
	message := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(message)
}

func TestPublishSubscribeFlow(t *testing.T) {
	serverAddr := "127.0.0.1:8082"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	wg.Add(2)
	
	go func() {
		defer wg.Done()
		var consumerWg sync.WaitGroup
		consumerWg.Add(1)
		runConsumer(t, serverAddr, "test_topic", &consumerWg)
	}()
	
	time.Sleep(50 * time.Millisecond)
	
	go func() {
		defer wg.Done()
		var producerWg sync.WaitGroup
		producerWg.Add(1)
		runProducer(t, serverAddr, "test_topic", "Hello, World!", 1, &producerWg)
	}()
	
	wg.Wait()
	
	_, exists := srv.GetTopic("test_topic")
	assert.True(t, exists, "Topic should exist after publish")
}

func TestMultipleTopics(t *testing.T) {
	serverAddr := "127.0.0.1:8083"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	wg.Add(4)
	
	topics := []string{"topic1", "topic2", "topic3", "topic4"}
	
	for i, topic := range topics {
		go func(topicName string, index int) {
			defer wg.Done()
			var producerWg sync.WaitGroup
			producerWg.Add(1)
			runProducer(t, serverAddr, topicName, "Message for "+topicName, index, &producerWg)
		}(topic, i)
	}
	
	wg.Wait()
	
	for _, topic := range topics {
		_, exists := srv.GetTopic(topic)
		assert.True(t, exists, "Topic %s should exist", topic)
	}
}

func TestMultipleSubscribers(t *testing.T) {
	serverAddr := "127.0.0.1:8084"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	wg.Add(5)
	
	for i := 0; i < 4; i++ {
		go func(index int) {
			defer wg.Done()
			var consumerWg sync.WaitGroup
			consumerWg.Add(1)
			runConsumer(t, serverAddr, "broadcast_topic", &consumerWg)
		}(i)
	}
	
	time.Sleep(50 * time.Millisecond)
	
	go func() {
		defer wg.Done()
		var producerWg sync.WaitGroup
		producerWg.Add(1)
		runProducer(t, serverAddr, "broadcast_topic", "Broadcast message", 1, &producerWg)
	}()
	
	wg.Wait()
}

func TestPriorityOrdering(t *testing.T) {
	serverAddr := "127.0.0.1:8085"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	wg.Add(1)
	
	receivedMessages := make([]string, 0)
	var mu sync.Mutex
	
	go func() {
		defer wg.Done()
		consumerConn, err := net.Dial("tcp", serverAddr)
		require.NoError(t, err)
		defer consumerConn.Close()
		
		consumerEncoder := json.NewEncoder(consumerConn)
		consumerDecoder := json.NewDecoder(consumerConn)
		
		subscribeRequest := map[string]interface{}{
			"action": "subscribe",
			"topic":  "priority_topic",
		}
		err = consumerEncoder.Encode(subscribeRequest)
		require.NoError(t, err)
		
		var subscribeResponse map[string]interface{}
		err = consumerDecoder.Decode(&subscribeResponse)
		require.NoError(t, err)
		assert.Equal(t, "ok", subscribeResponse["status"])
		
		for i := 0; i < 3; i++ {
			var deliverMessage map[string]interface{}
			err = consumerDecoder.Decode(&deliverMessage)
			require.NoError(t, err)
			
			message := deliverMessage["message"].(map[string]interface{})
			content := message["content"].(string)
			
			mu.Lock()
			receivedMessages = append(receivedMessages, content)
			mu.Unlock()
		}
		
		message := map[string]interface{}{"action": "close_connection"}
		consumerEncoder.Encode(message)
	}()
	
	time.Sleep(50 * time.Millisecond)
	
	producerConn, err := net.Dial("tcp", serverAddr)
	require.NoError(t, err)
	defer producerConn.Close()
	
	producerEncoder := json.NewEncoder(producerConn)
	
	messages := []struct {
		content  string
		priority int
	}{
		{"high priority", 1},
		{"low priority", 3},
		{"medium priority", 2},
	}
	
	for _, msg := range messages {
		publishRequest := map[string]interface{}{
			"action": "publish",
			"message": map[string]interface{}{
				"topic":    "priority_topic",
				"content":  msg.content,
				"priority": msg.priority,
			},
		}
		err = producerEncoder.Encode(publishRequest)
		require.NoError(t, err)
	}
	
	wg.Wait()
	
	expectedOrder := []string{"high priority", "medium priority", "low priority"}
	assert.Equal(t, expectedOrder, receivedMessages)
}

func TestConcurrentPublishers(t *testing.T) {
	serverAddr := "127.0.0.1:8086"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	wg.Add(10)
	
	for i := 0; i < 10; i++ {
		go func(index int) {
			defer wg.Done()
			var producerWg sync.WaitGroup
			producerWg.Add(1)
			runProducer(t, serverAddr, "concurrent_topic", "Message "+string(rune(index)), index%3, &producerWg)
		}(i)
	}
	
	wg.Wait()
	
	topic, exists := srv.GetTopic("concurrent_topic")
	require.True(t, exists)
	mq := topic.GetMessageQueue()
	assert.Equal(t, 10, mq.Len())
}

func TestErrorHandling(t *testing.T) {
	serverAddr := "127.0.0.1:8087"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	conn, err := net.Dial("tcp", serverAddr)
	require.NoError(t, err)
	defer conn.Close()
	
	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)
	
	invalidRequests := []map[string]interface{}{
		{"action": "invalid_action"},
		{"action": "publish", "message": "invalid"},
		{"action": "publish", "message": map[string]interface{}{}},
		{"action": "subscribe"},
		{"action": "unsubscribe"},
	}
	
	for _, request := range invalidRequests {
		err = encoder.Encode(request)
		require.NoError(t, err)
		
		var response map[string]string
		err = decoder.Decode(&response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	}
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}
