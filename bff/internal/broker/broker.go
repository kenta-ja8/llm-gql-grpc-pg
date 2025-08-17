package broker

import (
	"sync"

	"github.com/kenta/llm-gql-grpc/bff/graph/model"
)

type MessageBroker struct {
	subscribers map[string]chan *model.Message
	mu          sync.RWMutex
}

func NewMessageBroker() *MessageBroker {
	return &MessageBroker{
		subscribers: make(map[string]chan *model.Message),
	}
}

func (b *MessageBroker) Subscribe(id string) chan *model.Message {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan *model.Message, 10)
	b.subscribers[id] = ch
	return ch
}

func (b *MessageBroker) Unsubscribe(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if ch, exists := b.subscribers[id]; exists {
		close(ch)
		delete(b.subscribers, id)
	}
}

func (b *MessageBroker) Publish(message *model.Message) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, ch := range b.subscribers {
		select {
		case ch <- message:
		default:
			// チャンネルがブロックされている場合はスキップ
		}
	}
}