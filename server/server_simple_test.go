package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewServer(t *testing.T) {
	addr := "127.0.0.1:8080"
	server := NewServer(addr)
	
	assert.NotNil(t, server)
	assert.Equal(t, addr, server.Addr)
	assert.NotNil(t, server.Topics)
	assert.NotNil(t, server.Clients)
	assert.Empty(t, server.Topics)
	assert.Empty(t, server.Clients)
}

func TestServer_GetTopic(t *testing.T) {
	server := NewServer("127.0.0.1:8080")
	
	topic, exists := server.GetTopic("nonexistent")
	assert.Nil(t, topic)
	assert.False(t, exists)
	
	server.Topics["test"] = NewTopic("test")
	topic, exists = server.GetTopic("test")
	assert.NotNil(t, topic)
	assert.True(t, exists)
	assert.Equal(t, "test", topic.Name)
}

func TestServer_GetClientConnections(t *testing.T) {
	server := NewServer("127.0.0.1:8080")
	
	conns := server.GetClientConnections()
	assert.Empty(t, conns)
}

func TestServer_Stop(t *testing.T) {
	server := NewServer("127.0.0.1:8080")
	
	server.Stop()
	
	assert.Len(t, server.Clients, 0)
}