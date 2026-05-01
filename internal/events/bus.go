package events

import (
	"sync"
	"time"
)

type Event struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	UserID     string         `json:"user_id"`
	OccurredAt time.Time      `json:"occurred_at"`
	Properties map[string]any `json:"properties"`
}

type Bus struct {
	mu          sync.RWMutex
	subscribers []chan Event
	next        int64
}

func NewBus() *Bus {
	return &Bus{}
}

func (b *Bus) Publish(event Event) {
	b.mu.Lock()
	b.next++
	event.ID = time.Now().UTC().Format("20060102150405") + "-" + stringID(b.next)
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}

	subscribers := append([]chan Event(nil), b.subscribers...)
	b.mu.Unlock()

	for _, subscriber := range subscribers {
		select {
		case subscriber <- event:
		default:
		}
	}
}

func (b *Bus) Subscribe(size int) <-chan Event {
	ch := make(chan Event, size)
	b.mu.Lock()
	b.subscribers = append(b.subscribers, ch)
	b.mu.Unlock()
	return ch
}

func stringID(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
