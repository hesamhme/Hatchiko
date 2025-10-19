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

func TestConcurrentPublishSubscribe(t *testing.T) {
	serverAddr := "127.0.0.1:8090"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	messageCount := 100
	subscriberCount := 5
	
	wg.Add(subscriberCount)
	
	for i := 0; i < subscriberCount; i++ {
		go func(subscriberID int) {
			defer wg.Done()
			runConcurrentConsumer(t, serverAddr, "concurrent_topic", subscriberID, messageCount)
		}(i)
	}
	
	time.Sleep(50 * time.Millisecond)
	
	wg.Add(1)
	go func() {
		defer wg.Done()
		runConcurrentProducer(t, serverAddr, "concurrent_topic", messageCount)
	}()
	
	wg.Wait()
	
	topic, exists := srv.GetTopic("concurrent_topic")
	require.True(t, exists)
	assert.Equal(t, messageCount, topic.GetMessageQueue().Len())
}

func TestRaceConditionPublish(t *testing.T) {
	serverAddr := "127.0.0.1:8091"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	publisherCount := 20
	messagePerPublisher := 10
	
	wg.Add(publisherCount)
	
	for i := 0; i < publisherCount; i++ {
		go func(publisherID int) {
			defer wg.Done()
			for j := 0; j < messagePerPublisher; j++ {
				var producerWg sync.WaitGroup
				producerWg.Add(1)
				runProducer(t, serverAddr, "race_topic", 
					"Message from publisher "+string(rune(publisherID))+" #"+string(rune(j)), 
					j%5, &producerWg)
			}
		}(i)
	}
	
	wg.Wait()
	
	topic, exists := srv.GetTopic("race_topic")
	require.True(t, exists)
	expectedCount := publisherCount * messagePerPublisher
	assert.Equal(t, expectedCount, topic.GetMessageQueue().Len())
}

func TestConcurrentTopicCreation(t *testing.T) {
	serverAddr := "127.0.0.1:8092"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	topicCount := 50
	
	wg.Add(topicCount)
	
	for i := 0; i < topicCount; i++ {
		go func(topicID int) {
			defer wg.Done()
			topicName := "topic_" + string(rune(topicID))
			var producerWg sync.WaitGroup
			producerWg.Add(1)
			runProducer(t, serverAddr, topicName, "Message for "+topicName, 1, &producerWg)
		}(i)
	}
	
	wg.Wait()
	
	assert.Equal(t, topicCount, len(srv.Topics))
}

func TestConcurrentSubscribeUnsubscribe(t *testing.T) {
	serverAddr := "127.0.0.1:8093"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	clientCount := 30
	
	wg.Add(clientCount * 2)
	
	for i := 0; i < clientCount; i++ {
		go func(clientID int) {
			defer wg.Done()
			runConcurrentConsumer(t, serverAddr, "subscribe_topic", clientID, 1)
		}(i)
		
		go func(clientID int) {
			defer wg.Done()
			time.Sleep(time.Duration(clientID%10) * time.Millisecond)
			runUnsubscribe(t, serverAddr, "subscribe_topic")
		}(i)
	}
	
	time.Sleep(50 * time.Millisecond)
	
	wg.Add(1)
	go func() {
		defer wg.Done()
		var producerWg sync.WaitGroup
		producerWg.Add(1)
		runProducer(t, serverAddr, "subscribe_topic", "Test message", 1, &producerWg)
	}()
	
	wg.Wait()
}

func TestHighFrequencyPublish(t *testing.T) {
	serverAddr := "127.0.0.1:8094"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	var wg sync.WaitGroup
	messageCount := 1000
	
	wg.Add(1)
	go func() {
		defer wg.Done()
		runHighFrequencyProducer(t, serverAddr, "high_freq_topic", messageCount)
	}()
	
	wg.Wait()
	
	topic, exists := srv.GetTopic("high_freq_topic")
	require.True(t, exists)
	assert.Equal(t, messageCount, topic.GetMessageQueue().Len())
}

func TestMemoryLeakPrevention(t *testing.T) {
	serverAddr := "127.0.0.1:8095"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	initialTopicCount := len(srv.Topics)
	
	for i := 0; i < 100; i++ {
		topicName := "temp_topic_" + string(rune(i))
		var producerWg sync.WaitGroup
		producerWg.Add(1)
		runProducer(t, serverAddr, topicName, "temp message", 1, &producerWg)
		time.Sleep(1 * time.Millisecond)
	}
	
	time.Sleep(100 * time.Millisecond)
	
	finalTopicCount := len(srv.Topics)
	assert.Greater(t, finalTopicCount, initialTopicCount)
	assert.Equal(t, 100, finalTopicCount-initialTopicCount)
}

func runConcurrentConsumer(t *testing.T, address, topic string, subscriberID, expectedMessages int) {
	consumerConn, err := net.Dial("tcp", address)
	require.NoError(t, err)
	defer consumerConn.Close()
	
	consumerEncoder := json.NewEncoder(consumerConn)
	consumerDecoder := json.NewDecoder(consumerConn)
	
	subscribeRequest := map[string]interface{}{
		"action": "subscribe",
		"topic":  topic,
	}
	err = consumerEncoder.Encode(subscribeRequest)
	require.NoError(t, err)
	
	var subscribeResponse map[string]interface{}
	err = consumerDecoder.Decode(&subscribeResponse)
	require.NoError(t, err)
	assert.Equal(t, "ok", subscribeResponse["status"])
	
	receivedCount := 0
	timeout := time.After(2 * time.Second)
	
	for receivedCount < expectedMessages {
		select {
		case <-timeout:
			t.Logf("Subscriber %d received %d messages, expected %d", subscriberID, receivedCount, expectedMessages)
			break
		default:
			var deliverMessage map[string]interface{}
			err = consumerDecoder.Decode(&deliverMessage)
			if err != nil {
				break
			}
			receivedCount++
		}
	}
	
	message := map[string]interface{}{"action": "close_connection"}
	consumerEncoder.Encode(message)
}

func runConcurrentProducer(t *testing.T, address, topic string, messageCount int) {
	producerConn, err := net.Dial("tcp", address)
	require.NoError(t, err)
	defer producerConn.Close()
	
	producerEncoder := json.NewEncoder(producerConn)
	producerDecoder := json.NewDecoder(producerConn)
	
	for i := 0; i < messageCount; i++ {
		publishRequest := map[string]interface{}{
			"action": "publish",
			"message": map[string]interface{}{
				"topic":    topic,
				"content":  "Concurrent message " + string(rune(i)),
				"priority": i % 5,
			},
		}
		err = producerEncoder.Encode(publishRequest)
		require.NoError(t, err)
		
		var publishResponse map[string]interface{}
		err = producerDecoder.Decode(&publishResponse)
		require.NoError(t, err)
		assert.Equal(t, "ok", publishResponse["status"])
	}
	
	message := map[string]interface{}{"action": "close_connection"}
	producerEncoder.Encode(message)
}

func runHighFrequencyProducer(t *testing.T, address, topic string, messageCount int) {
	producerConn, err := net.Dial("tcp", address)
	require.NoError(t, err)
	defer producerConn.Close()
	
	producerEncoder := json.NewEncoder(producerConn)
	producerDecoder := json.NewDecoder(producerConn)
	
	for i := 0; i < messageCount; i++ {
		publishRequest := map[string]interface{}{
			"action": "publish",
			"message": map[string]interface{}{
				"topic":    topic,
				"content":  "High freq message " + string(rune(i)),
				"priority": 1,
			},
		}
		err = producerEncoder.Encode(publishRequest)
		require.NoError(t, err)
		
		var publishResponse map[string]interface{}
		err = producerDecoder.Decode(&publishResponse)
		require.NoError(t, err)
		assert.Equal(t, "ok", publishResponse["status"])
	}
	
	message := map[string]interface{}{"action": "close_connection"}
	producerEncoder.Encode(message)
}

func runUnsubscribe(t *testing.T, address, topic string) {
	conn, err := net.Dial("tcp", address)
	require.NoError(t, err)
	defer conn.Close()
	
	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)
	
	unsubscribeRequest := map[string]interface{}{
		"action": "unsubscribe",
		"topic":  topic,
	}
	err = encoder.Encode(unsubscribeRequest)
	require.NoError(t, err)
	
	var response map[string]interface{}
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	
	message := map[string]interface{}{"action": "close_connection"}
	encoder.Encode(message)
}