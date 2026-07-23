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
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (outboxPO) TableName() string { return "outbox" }

func (po *outboxPO) toBiz() *biz.OutboxEntry {
	return &biz.OutboxEntry{
		ID:        po.ID,
		Payload:   po.Payload,
		MessageId: po.MessageID,
		Status:    biz.OutboxStatus(po.Status),
		Retries:   po.Retries,
	}
}

func (r *outboxRepo) toOutboxPO(e *biz.OutboxEntry) *outboxPO {
	return &outboxPO{
		ID:        e.ID,
		MessageID: e.MessageId,
		Topic:     r.topic,
		Payload:   e.Payload,
		Status:    int8(e.Status),
		Retries:   e.Retries,
	}
}

var _ biz.OutboxRepo = (*outboxRepo)(nil)

type outboxRepo struct {
	data  *Data
	topic string
}

// NewOutboxRepo creates an OutboxRepo implementation.
func NewOutboxRepo(data *Data, topic string) biz.OutboxRepo {
	return &outboxRepo{data: data, topic: topic}
}

func (r *outboxRepo) Insert(ctx context.Context, entry *biz.OutboxEntry) error {
	return r.data.DB(ctx).Create(r.toOutboxPO(entry)).Error
}

// ClaimPending atomically claims up to limit pending rows by marking them status=sending
// inside a short-lived transaction. The lock is released on commit; the caller then sends
// to Kafka without holding any DB lock and updates each entry to sent or failed afterwards.
func (r *outboxRepo) ClaimPending(ctx context.Context, limit int) ([]*biz.OutboxEntry, error) {
	var entries []*biz.OutboxEntry
	err := r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var pos []outboxPO
		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ?", int8(biz.OutboxStatusPending)).
			Order("id ASC").
			Limit(limit).
			Find(&pos).Error; err != nil {
			return err
		}
		if len(pos) == 0 {
			return nil
		}
		ids := make([]int64, len(pos))
		for i, po := range pos {
			ids[i] = po.ID
		}
		if err := tx.Model(&outboxPO{}).
			Where("id IN ?", ids).
			Update("status", int8(biz.OutboxStatusSending)).Error; err != nil {
			return err
		}
		entries = make([]*biz.OutboxEntry, len(pos))
		for i, po := range pos {
			e := po.toBiz()
			e.Status = biz.OutboxStatusSending
			entries[i] = e
		}
		return nil
	})
	return entries, err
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
