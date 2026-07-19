package data

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shop/internal/user/biz"
)

// outboxPO is the persistent object for the outbox table.
type outboxPO struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	MessageID string    `gorm:"column:message_id;type:varchar(36);uniqueIndex;not null"`
	Topic     string    `gorm:"column:topic;type:varchar(100);not null"`
	Payload   string    `gorm:"column:payload;type:text;not null"`
	Status    int8      `gorm:"column:status;type:tinyint;not null;default:0"`
	Retries   int       `gorm:"column:retries;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (outboxPO) TableName() string { return "outbox" }

func (po *outboxPO) toBiz() *biz.OutboxEntry {
	return &biz.OutboxEntry{
		ID:        po.ID,
		MessageID: po.MessageID,
		Topic:     po.Topic,
		Payload:   po.Payload,
		Status:    biz.OutboxStatus(po.Status),
		Retries:   po.Retries,
		CreatedAt: po.CreatedAt,
	}
}

func toOutboxPO(e *biz.OutboxEntry) *outboxPO {
	return &outboxPO{
		ID:        e.ID,
		MessageID: e.MessageID,
		Topic:     e.Topic,
		Payload:   e.Payload,
		Status:    int8(e.Status),
		Retries:   e.Retries,
	}
}

var _ biz.OutboxRepo = (*outboxRepo)(nil)

type outboxRepo struct {
	data *Data
}

// NewOutboxRepo creates an OutboxRepo implementation.
func NewOutboxRepo(data *Data) biz.OutboxRepo {
	return &outboxRepo{data: data}
}

func (r *outboxRepo) Insert(ctx context.Context, entry *biz.OutboxEntry) error {
	return r.data.DB(ctx).Create(toOutboxPO(entry)).Error
}

// FetchPending uses SELECT ... FOR UPDATE SKIP LOCKED to avoid contention
// when multiple instances poll concurrently.
func (r *outboxRepo) FetchPending(ctx context.Context, limit int) ([]*biz.OutboxEntry, error) {
	var pos []outboxPO
	if err := r.data.DB(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("status = ?", int8(biz.OutboxStatusPending)).
		Order("id ASC").
		Limit(limit).
		Find(&pos).Error; err != nil {
		return nil, err
	}
	entries := make([]*biz.OutboxEntry, 0, len(pos))
	for _, po := range pos {
		entries = append(entries, po.toBiz())
	}
	return entries, nil
}

func (r *outboxRepo) MarkSent(ctx context.Context, id int64) error {
	return r.data.DB(ctx).
		Model(&outboxPO{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status": int8(biz.OutboxStatusSent),
		}).Error
}

func (r *outboxRepo) MarkFailed(ctx context.Context, id int64) error {
	return r.data.DB(ctx).
		Model(&outboxPO{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":  int8(biz.OutboxStatusFailed),
			"retries": gorm.Expr("retries + 1"),
		}).Error
}

func (r *outboxRepo) IncrementRetries(ctx context.Context, id int64) error {
	return r.data.DB(ctx).
		Model(&outboxPO{}).
		Where("id = ?", id).
		Update("retries", gorm.Expr("retries + 1")).Error
}

// Ensure gorm/clause import used.
var _ = clause.Locking{}
