package test

import (
	"QueraMQ/server"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvalidJSON(t *testing.T) {
	serverAddr := "127.0.0.1:8100"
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
	
	_, err = conn.Write([]byte("invalid json\n"))
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	
	conn.Close()
}

func TestMalformedRequests(t *testing.T) {
	serverAddr := "127.0.0.1:8101"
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
	
	malformedRequests := []map[string]interface{}{
		{"action": 123},
		{"action": "publish"},
		{"action": "publish", "message": "not_a_map"},
		{"action": "publish", "message": map[string]interface{}{"topic": 123}},
		{"action": "publish", "message": map[string]interface{}{"topic": "", "content": "test", "priority": 1}},
		{"action": "publish", "message": map[string]interface{}{"topic": "test", "content": 123, "priority": 1}},
		{"action": "publish", "message": map[string]interface{}{"topic": "test", "content": "", "priority": 1}},
		{"action": "publish", "message": map[string]interface{}{"topic": "test", "content": "test", "priority": "not_a_number"}},
		{"action": "subscribe", "topic": 123},
		{"action": "subscribe", "topic": ""},
		{"action": "unsubscribe", "topic": 123},
		{"action": "unsubscribe", "topic": ""},
	}
	
	for i, request := range malformedRequests {
		err = encoder.Encode(request)
		require.NoError(t, err, "Failed to encode request %d", i)
		
		var response map[string]interface{}
		err = decoder.Decode(&response)
		require.NoError(t, err, "Failed to decode response for request %d", i)
		
		if _, hasError := response["error"]; !hasError {
			t.Errorf("Request %d should have returned an error: %v", i, request)
		}
	}
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestEmptyTopicName(t *testing.T) {
	serverAddr := "127.0.0.1:8102"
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
	
	request := map[string]interface{}{
		"action": "publish",
		"message": map[string]interface{}{
			"topic":    "",
			"content":  "test message",
			"priority": 1,
		},
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "topic is required", response["error"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestEmptyContent(t *testing.T) {
	serverAddr := "127.0.0.1:8103"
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
	
	request := map[string]interface{}{
		"action": "publish",
		"message": map[string]interface{}{
			"topic":    "test_topic",
			"content":  "",
			"priority": 1,
		},
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "message content is required", response["error"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestInvalidPriority(t *testing.T) {
	serverAddr := "127.0.0.1:8104"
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
	
	request := map[string]interface{}{
		"action": "publish",
		"message": map[string]interface{}{
			"topic":    "test_topic",
			"content":  "test message",
			"priority": "not_a_number",
		},
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "priority is required", response["error"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestUnknownAction(t *testing.T) {
	serverAddr := "127.0.0.1:8105"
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
	
	request := map[string]interface{}{
		"action": "unknown_action",
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "unknown action", response["error"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestConnectionDrops(t *testing.T) {
	serverAddr := "127.0.0.1:8106"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	conn, err := net.Dial("tcp", serverAddr)
	require.NoError(t, err)
	
	encoder := json.NewEncoder(conn)
	
	subscribeRequest := map[string]interface{}{
		"action": "subscribe",
		"topic":  "test_topic",
	}
	err = encoder.Encode(subscribeRequest)
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	
	conn.Close()
	
	time.Sleep(100 * time.Millisecond)
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	conn2, err := net.Dial("tcp", serverAddr)
	require.NoError(t, err)
	defer conn2.Close()
	
	encoder2 := json.NewEncoder(conn2)
	encoder2.Encode(shutdown)
}

func TestLargeMessage(t *testing.T) {
	serverAddr := "127.0.0.1:8107"
	srv := server.NewServer(serverAddr)
	
	go func() {
		if err := srv.Run(); err != nil {
			t.Errorf("Server failed to run: %v", err)
		}
	}()
	
	time.Sleep(100 * time.Millisecond)
	
	largeContent := make([]byte, 10000)
	for i := range largeContent {
		largeContent[i] = 'A'
	}
	
	conn, err := net.Dial("tcp", serverAddr)
	require.NoError(t, err)
	defer conn.Close()
	
	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)
	
	request := map[string]interface{}{
		"action": "publish",
		"message": map[string]interface{}{
			"topic":    "large_topic",
			"content":  string(largeContent),
			"priority": 1,
		},
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestNegativePriority(t *testing.T) {
	serverAddr := "127.0.0.1:8108"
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
	
	request := map[string]interface{}{
		"action": "publish",
		"message": map[string]interface{}{
			"topic":    "negative_priority_topic",
			"content":  "test message",
			"priority": -5,
		},
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}

func TestVeryHighPriority(t *testing.T) {
	serverAddr := "127.0.0.1:8109"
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
	
	request := map[string]interface{}{
		"action": "publish",
		"message": map[string]interface{}{
			"topic":    "high_priority_topic",
			"content":  "test message",
			"priority": 999999,
		},
	}
	
	err = encoder.Encode(request)
	require.NoError(t, err)
	
	var response map[string]string
	err = decoder.Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	
	shutdown := map[string]interface{}{"action": "shutdown"}
	encoder.Encode(shutdown)
}