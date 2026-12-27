package metrics

import (
	"sync"
	"sync/atomic"
)

const DefaultMetricEventBufferCapacity = 5000

const maxPayloadBytes = 64 << 20

type MetricEventBuffer struct {
	lock        sync.Mutex
	events      []*MetricEvent
	maxCapacity int
	payloads    int
	dropped     atomic.Int64
}

func NewMetricEventBuffer(maxCapacity int) *MetricEventBuffer {
	if maxCapacity <= 0 {
		maxCapacity = DefaultMetricEventBufferCapacity
	}
	return &MetricEventBuffer{
		events:      make([]*MetricEvent, 0, maxCapacity),
		maxCapacity: maxCapacity,
	}
}

// Append returns the buffer length after the append, or ok=false when full.
func (b *MetricEventBuffer) Append(e *MetricEvent) (n int, ok bool) {
	size := 0
	if p := e.Payload; p != nil {
		size = len(p.ClientRequest) + len(p.ClientResponse)
	}
	b.lock.Lock()
	if len(b.events) >= b.maxCapacity {
		b.lock.Unlock()
		b.dropped.Add(1)
		return 0, false
	}
	if size > 0 && b.payloads+size > maxPayloadBytes {
		e.Payload, e.PayloadState, size = nil, PayloadDropped, 0
	}
	b.payloads += size
	b.events = append(b.events, e)
	n = len(b.events)
	b.lock.Unlock()
	return n, true
}

func (b *MetricEventBuffer) Drain() []*MetricEvent {
	b.lock.Lock()
	out := b.events
	b.events = make([]*MetricEvent, 0, cap(out))
	b.payloads = 0
	b.lock.Unlock()
	return out
}

func (b *MetricEventBuffer) Len() int {
	b.lock.Lock()
	defer b.lock.Unlock()
	return len(b.events)
}

func (b *MetricEventBuffer) DroppedCount() int64 {
	return b.dropped.Load()
}
