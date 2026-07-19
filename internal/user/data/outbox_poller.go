package data

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shop/internal/user/biz"
	"shop/internal/user/conf"
)

// NewKafkaProducer creates a kafka.Writer for the configured topic.
func NewKafkaProducer(c *conf.Kafka, d *Data) *kafka.Writer {
	w := &kafka.Writer{
		Addr:      kafka.TCP(c.Brokers...),
		Topic:     c.Topic,
		Balancer:  &kafka.LeastBytes{},
		BatchSize: 1, // send one message per write to ensure ordering
	}
	d.kafkaProducer = w
	return w
}

// pollInterval, pollBatchSize, and maxRetries are defaults for the outbox poller.
const (
	pollInterval  = 5 * time.Second
	pollBatchSize = 100
	maxRetries    = 3
)

// OutboxPoller polls the outbox table and delivers pending entries to Kafka.
type OutboxPoller struct {
	repo     biz.OutboxRepo
	producer *kafka.Writer
	interval time.Duration
	batch    int
	logger   *slog.Logger
}

// NewOutboxPoller creates a background poller.
func NewOutboxPoller(repo biz.OutboxRepo, producer *kafka.Writer, logger *slog.Logger) *OutboxPoller {
	return &OutboxPoller{
		repo:     repo,
		producer: producer,
		interval: pollInterval,
		batch:    pollBatchSize,
		logger:   logger,
	}
}

// Start begins the polling loop in a background goroutine.
func (p *OutboxPoller) Start(ctx context.Context) {
	p.logger.Info(fmt.Sprintf("outbox poller started, interval=%v batch=%d max_retries=%d", p.interval, p.batch, maxRetries))

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("outbox poller stopped")
			return
		case <-ticker.C:
			p.flush(ctx)
		}
	}
}

func (p *OutboxPoller) flush(ctx context.Context) {
	entries, err := p.repo.FetchPending(ctx, p.batch)
	if err != nil {
		p.logger.Error(fmt.Sprintf("outbox fetch error: %v", err))
		return
	}
	if len(entries) == 0 {
		return
	}

	for _, e := range entries {
		// Use outbox id as Kafka message key for ordered delivery.
		msgKey := fmt.Sprintf("%d", e.ID)
		msg := kafka.Message{
			Key:   []byte(msgKey),
			Value: []byte(e.Payload),
		}
		if err := p.producer.WriteMessages(ctx, msg); err != nil {
			p.logger.Error(fmt.Sprintf("outbox produce error id=%d: %v", e.ID, err))
			// If retries exhausted, mark as failed (status=-1) instead of infinite retry.
			if e.Retries+1 >= maxRetries {
				if err := p.repo.MarkFailed(ctx, e.ID); err != nil {
					p.logger.Error(fmt.Sprintf("outbox mark_failed error id=%d: %v", e.ID, err))
				}
			} else {
				if err := p.repo.IncrementRetries(ctx, e.ID); err != nil {
					p.logger.Error(fmt.Sprintf("outbox increment_retries error id=%d: %v", e.ID, err))
				}
			}
			continue
		}
		// Best-effort mark sent. If crash here, consumer must be idempotent
		// (use msg_key / event_id for dedup).
		if err := p.repo.MarkSent(ctx, e.ID); err != nil {
			p.logger.Error(fmt.Sprintf("outbox mark_sent error id=%d: %v", e.ID, err))
		}
	}
}

// Ensure gorm imports used.
var _ = gorm.Expr
var _ = clause.Locking{}
