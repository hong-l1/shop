package biz

import "context"

// OutboxStatus represents the delivery status of an outbox entry.
type OutboxStatus int

const (
	OutboxStatusPending OutboxStatus = 0
	OutboxStatusSent    OutboxStatus = 1
	OutboxStatusFailed  OutboxStatus = -1
	OutboxStatusSending OutboxStatus = 2
)

// OutboxEntry is a domain object for an outbox record.
type OutboxEntry struct {
	ID        int64
	Payload   string
	MessageId string
	Status    OutboxStatus
	Retries   int
}

// OutboxRepo persists outbox entries and polls pending messages.
type OutboxRepo interface {
	// Insert inserts a pending entry. Topic and MessageID are handled by the data layer.
	Insert(ctx context.Context, entry *OutboxEntry) error

	// ClaimPending atomically selects pending entries (FOR UPDATE SKIP LOCKED),
	// marks them status=sending, commits, and releases the lock immediately.
	// The returned entries have status=OutboxStatusSending.
	ClaimPending(ctx context.Context, limit int) ([]*OutboxEntry, error)

	// MarkSent marks the given entry as delivered (status=1).
	MarkSent(ctx context.Context, id int64) error

	// MarkFailed marks the given entry as failed after max retries (status=-1).
	MarkFailed(ctx context.Context, id int64) error

	// IncrementRetries increments the retry counter atomically.
	IncrementRetries(ctx context.Context, id int64) error
}
