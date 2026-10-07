package gossip

import (
	"sync"
)

type Gossip struct {
	mu       sync.Mutex
	messages []int
}

func NewGossip() *Gossip {
	return &Gossip{messages: make([]int, 0)}
}

func (g *Gossip) StoreMessage(message int) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.messages = append(g.messages, message)
	return nil
}

func (g *Gossip) GetMessages() ([]int, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	copiedMessages := make([]int, len(g.messages))
	copy(copiedMessages, g.messages)
	return copiedMessages, nil
}
