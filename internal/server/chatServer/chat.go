package chatServer

import (
	"OnCallAgent/internal/server/ai/agent/chat"
	"context"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type ChatServer interface {
	Chat(ctx context.Context, question string, id string) (string, error)
}

type chatServerImpl struct {
	runner compose.Runnable[*chat.UserMessage, *schema.Message]
}

func NewChatServer(runner compose.Runnable[*chat.UserMessage, *schema.Message]) ChatServer {
	return &chatServerImpl{runner: runner}
}

func (c *chatServerImpl) Chat(ctx context.Context, question string, id string) (string, error) {
	val, ok := SimpleMemoryMap.Load(id)
	var memory *SimpleMemory
	if !ok {
		memory = NewMemory(id)
	} else {
		memory = val.(*SimpleMemory)
	}

	memory.mu.Lock()
	historyCopy := make([]*schema.Message, len(memory.Messages))
	copy(historyCopy, memory.Messages)
	memory.mu.Unlock()

	output, err := c.runner.Invoke(ctx, &chat.UserMessage{
		ID:      id,
		Query:   question,
		History: historyCopy,
	})
	if err != nil {
		return "", err
	}

	memory.mu.Lock()
	memory.Messages = append(memory.Messages, schema.UserMessage(question), output)
	if len(memory.Messages) > memory.MaxWindowSize {
		memory.Messages = memory.Messages[len(memory.Messages)-memory.MaxWindowSize:]
	}
	memory.mu.Unlock()

	return output.Content, nil
}
