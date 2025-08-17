package broker

import (
	"sync"

	"github.com/kenta/llm-gql-grpc/bff/graph/model"
)

type MessageBroker struct {
	streamingSubscribers map[string]chan *model.MessageChunk
	mu                  sync.RWMutex
}

func NewMessageBroker() *MessageBroker {
	return &MessageBroker{
		streamingSubscribers: make(map[string]chan *model.MessageChunk),
	}
}

func (b *MessageBroker) SubscribeStreaming(id string) chan *model.MessageChunk {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan *model.MessageChunk, 10)
	b.streamingSubscribers[id] = ch
	return ch
}

func (b *MessageBroker) UnsubscribeStreaming(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if ch, exists := b.streamingSubscribers[id]; exists {
		close(ch)
		delete(b.streamingSubscribers, id)
	}
}

func (b *MessageBroker) Publish(chunk *model.MessageChunk) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, ch := range b.streamingSubscribers {
		select {
		case ch <- chunk:
		default:
			// チャンネルがブロックされている場合はスキップ
		}
	}
}