package chatServer

import (
	"sync"
	"github.com/cloudwego/eino/schema"
)

var SimpleMemoryMap = &sync.Map{}

type SimpleMemory struct {
	mu            sync.Mutex
	ID            string
	Messages      []*schema.Message
	MaxWindowSize int
}

func NewMemory(id string) *SimpleMemory {
	mem := &SimpleMemory{
		ID:            id,
		Messages:      make([]*schema.Message, 0),
		MaxWindowSize: 6, // 默认保留最近 3 轮(6条消息)
	}
	SimpleMemoryMap.Store(id, mem)
	return mem
}
