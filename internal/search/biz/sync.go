package biz

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/go-mysql-org/go-mysql/replication"
	"shop/internal/search/conf"
)

// BinlogSyncer listens to MySQL binlog and syncs goods changes to ES.
type BinlogSyncer struct {
	cfg      *conf.Binlog
	usecase  *SearchUsecase
	syncer   *replication.BinlogSyncer
	logger   *slog.Logger
}

// NewBinlogSyncer creates a BinlogSyncer.
func NewBinlogSyncer(cfg *conf.Binlog, usecase *SearchUsecase, logger *slog.Logger) *BinlogSyncer {
	return &BinlogSyncer{cfg: cfg, usecase: usecase, logger: logger}
}

// Start begins the binlog sync in a background goroutine.
func (s *BinlogSyncer) Start(ctx context.Context) {
	cfg := replication.BinlogSyncerConfig{
		ServerID: uint32(s.cfg.GetServerId()),
		Flavor:   "mysql",
		Host:     s.cfg.GetHost(),
		Port:     uint16(s.cfg.GetPort()),
		User:     s.cfg.GetUsername(),
		Password: s.cfg.GetPassword(),
	}

	syncer := replication.NewBinlogSyncer(cfg)
	s.syncer = syncer

	pos, err := s.loadPosition()
	if err != nil {
		s.logger.Warn("failed to load binlog position, starting from current", "err", err)
		pos = mysql.Position{}
	}

	streamer, err := syncer.StartSync(pos)
	if err != nil {
		s.logger.Error("start binlog sync failed", "err", err)
		return
	}

	database := s.cfg.GetDatabase()
	table := s.cfg.GetTable()
	s.logger.Info("binlog syncer started", "database", database, "table", table, "pos", pos)

	for {
		ev, err := streamer.GetEvent(ctx)
		if err != nil {
			s.logger.Error("get binlog event error", "err", err)
			time.Sleep(time.Second)
			continue
		}

		// Save position after each event
		s.savePosition(ev.Header.LogPos)

		switch e := ev.Event.(type) {
		case *replication.RowsEvent:
			if string(e.Table.Schema) != database || string(e.Table.Table) != table {
				continue
			}
			s.handleRowsEvent(ctx, ev.Header.EventType, e.Rows)
		}
	}
}

// Stop gracefully stops the binlog syncer.
func (s *BinlogSyncer) Stop() {
	if s.syncer != nil {
		s.syncer.Close()
	}
}

func (s *BinlogSyncer) handleRowsEvent(ctx context.Context, eventType replication.EventType, rows [][]interface{}) {
	fields := []string{
		"id", "name", "price", "category_id", "brand",
		"stock", "sale", "tags", "detail_info", "cover_image",
		"created_at", "updated_at",
	}

	switch eventType {
	case replication.WRITE_ROWS_EVENTv1, replication.WRITE_ROWS_EVENTv2:
		for _, row := range rows {
			doc := parseRow(row, fields)
			if doc != nil && doc.ID > 0 {
				if err := s.usecase.IndexGoods(ctx, doc); err != nil {
					s.logger.Error("index goods failed", "id", doc.ID, "err", err)
				}
			}
		}

	case replication.UPDATE_ROWS_EVENTv1, replication.UPDATE_ROWS_EVENTv2:
		// Rows come in pairs: [old, new, old, new, ...]
		for i := 0; i+1 < len(rows); i += 2 {
			doc := parseRow(rows[i+1], fields) // use new data
			if doc != nil && doc.ID > 0 {
				if err := s.usecase.IndexGoods(ctx, doc); err != nil {
					s.logger.Error("update index goods failed", "id", doc.ID, "err", err)
				}
			}
		}

	case replication.DELETE_ROWS_EVENTv1, replication.DELETE_ROWS_EVENTv2:
		for _, row := range rows {
			doc := parseRow(row, fields)
			if doc != nil && doc.ID > 0 {
				if err := s.usecase.DeleteGoods(ctx, doc.ID); err != nil {
					s.logger.Error("delete goods from ES failed", "id", doc.ID, "err", err)
				}
			}
		}
	}
}

func parseRow(row []interface{}, fields []string) *GoodsDoc {
	m := make(map[string]interface{})
	for i, val := range row {
		if i < len(fields) {
			m[fields[i]] = val
		}
	}

	id := toInt64(m["id"])
	if id == 0 {
		return nil
	}

	return &GoodsDoc{
		ID:         id,
		Name:       toString(m["name"]),
		Price:      toInt64(m["price"]),
		CategoryID: toInt64(m["category_id"]),
		Brand:      toString(m["brand"]),
		Stock:      int32(toInt64(m["stock"])),
		Sale:       int32(toInt64(m["sale"])),
		Tags:       toString(m["tags"]),
		CoverImage: toString(m["cover_image"]),
		CreatedAt:  toInt64(m["created_at"]),
		UpdatedAt:  toInt64(m["updated_at"]),
	}
}

func (s *BinlogSyncer) loadPosition() (mysql.Position, error) {
	// In production, persist position to a file/redis.
	// For now, start from current binlog position.
	return mysql.Position{}, nil
}

func (s *BinlogSyncer) savePosition(pos uint32) {
	// In production, persist position for crash recovery.
}

// ========== row conversion helpers ==========

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case int64:
		return val
	case int32:
		return int64(val)
	case int:
		return int64(val)
	case uint32:
		return int64(val)
	case uint64:
		return int64(val)
	case float64:
		return int64(val)
	case float32:
		return int64(val)
	case string:
		var n int64
		fmt.Sscanf(val, "%d", &n)
		return n
	}
	return 0
}

func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	default:
		return fmt.Sprintf("%v", v)
	}
}
