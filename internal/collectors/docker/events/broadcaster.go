package events

import "sync"

const subscriberBuffer = 64

// Broadcaster fans out messages to every subscriber. Slow subscribers lose
// messages instead of blocking the publisher.
type Broadcaster struct {
	mu   sync.Mutex
	subs map[chan Message]struct{}
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{subs: make(map[chan Message]struct{})}
}

// Subscribe returns a channel of messages and a function that cancels the subscription.
func (b *Broadcaster) Subscribe() (<-chan Message, func()) {
	ch := make(chan Message, subscriberBuffer)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()

	return ch, func() {
		b.mu.Lock()
		delete(b.subs, ch)
		b.mu.Unlock()
	}
}

func (b *Broadcaster) Publish(m Message) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- m:
		default:
		}
	}
}
