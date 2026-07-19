package biz

import (
	"context"
	"time"
)

// OutboxStatus represents the delivery status of an outbox entry.
type OutboxStatus int

const (
	OutboxStatusPending OutboxStatus = 0
	OutboxStatusSent    OutboxStatus = 1
	OutboxStatusFailed  OutboxStatus = -1
)

// OutboxEntry is a domain object for an outbox record.
type OutboxEntry struct {
	ID        int64
	MessageID string // globally unique, consumer uses for dedup
	Topic     string
	Payload   string
	Status    OutboxStatus
	Retries   int
	CreatedAt time.Time
}

// OutboxRepo persists outbox entries and polls pending messages.
type OutboxRepo interface {
	// Insert inserts an entry. Only called inside a TxManager transaction.
	Insert(ctx context.Context, entry *OutboxEntry) error

	// FetchPending returns up to limit entries with status=pending ordered by id.
	// Uses SKIP LOCKED to avoid contention between multiple poller instances.
	FetchPending(ctx context.Context, limit int) ([]*OutboxEntry, error)

	// MarkSent marks the given entry as delivered (status=1).
	MarkSent(ctx context.Context, id int64) error

	// MarkFailed marks the given entry as failed after max retries (status=-1).
	MarkFailed(ctx context.Context, id int64) error

	// IncrementRetries increments the retry counter atomically.
	IncrementRetries(ctx context.Context, id int64) error
}
