package biz

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

// UserRegisteredEvent is the payload published by user service after registration.
type UserRegisteredEvent struct {
	MessageID string `json:"message_id"`
	UserID    int64  `json:"user_id"`
	UserName  string `json:"user_name"`
	Timestamp int64  `json:"timestamp"`
}

// Consumer listens to Kafka user.registered topic and auto-issues new-user coupons.
type Consumer struct {
	reader  *kafka.Reader
	uc      *CouponUsecase
	logger  *slog.Logger
	dedup   map[string]bool // simple in-memory dedup by message_id
}

func NewConsumer(brokers []string, topic, groupID string, uc *CouponUsecase, logger *slog.Logger) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID,
		StartOffset: kafka.LastOffset,
		MinBytes:    1,
		MaxBytes:    1e6,
	})
	return &Consumer{reader: reader, uc: uc, logger: logger, dedup: make(map[string]bool)}
}

// Start begins the consume loop in a background goroutine.
func (c *Consumer) Start(ctx context.Context) {
	c.logger.Info("coupon kafka consumer started")
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			c.logger.Error("kafka read error", "err", err)
			time.Sleep(time.Second)
			continue
		}

		var event UserRegisteredEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.logger.Warn("invalid event payload", "err", err)
			continue
		}

		// Dedup by message_id
		if c.dedup[event.MessageID] {
			continue
		}
		c.dedup[event.MessageID] = true

		if event.UserID == 0 {
			continue
		}

		c.logger.Info("new user registered, auto-issuing coupons", "user_id", event.UserID)
		if err := c.uc.AutoIssueNewUserCoupons(ctx, event.UserID); err != nil {
			c.logger.Error("auto-issue coupons failed", "user_id", event.UserID, "err", err)
		}
	}
}

// Stop closes the Kafka reader.
func (c *Consumer) Stop() error {
	return c.reader.Close()
}
