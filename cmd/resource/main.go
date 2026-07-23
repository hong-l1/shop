package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ========== config ==========

type Config struct {
	Server struct {
		HTTP struct {
			Addr string `yaml:"addr"`
		} `yaml:"http"`
	} `yaml:"server"`
	Data struct {
		Database struct {
			Driver string `yaml:"driver"`
			Source string `yaml:"source"`
		} `yaml:"database"`
	} `yaml:"data"`
	Qiniu struct {
		AccessKey string `yaml:"accessKey"`
		SecretKey string `yaml:"secretKey"`
		Bucket    string `yaml:"bucket"`
		Domain    string `yaml:"domain"`
	} `yaml:"qiniu"`
}

// ========== db ==========

type FileInfo struct {
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	Name         string `gorm:"column:name;type:varchar(255);not null"`
	URL          string `gorm:"column:url;type:varchar(500);not null"`
	UploaderID   int64  `gorm:"column:uploader_id;not null"`
	UploaderType int32  `gorm:"column:uploader_type;default:1"`
	FileType     int32  `gorm:"column:file_type;default:1"`
	CreatedAt    int64  `gorm:"column:created_at;autoCreateTime:milli"`
}

func (FileInfo) TableName() string { return "file_info" }

// ========== main ==========

var (
	Name    = "shop.resource"
	Version = "v1.0.0"
	id, _   = os.Hostname()
)

func main() {
	cfg, err := loadConfig(findConfig())
	if err != nil {
		fmt.Fprintln(os.Stderr, "load config:", err)
		os.Exit(1)
	}

	f, err := os.OpenFile("logs/shop_resource.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	logger := slog.New(slog.NewJSONHandler(f, &slog.HandlerOptions{AddSource: true, Level: slog.LevelInfo})).
		With("service.id", id, "service.name", Name, "service.version", Version)
	logger.Info("starting service", "http_addr", cfg.Server.HTTP.Addr)

	db, err := gorm.Open(mysql.Open(cfg.Data.Database.Source), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	mac := qbox.NewMac(cfg.Qiniu.AccessKey, cfg.Qiniu.SecretKey)
	qiniuCfg := storage.Config{Zone: &storage.ZoneHuanan, UseHTTPS: true, UseCdnDomains: true}
	uploader := storage.NewFormUploader(&qiniuCfg)

	h := &Handler{
		db:       db,
		uploader: uploader,
		mac:      mac,
		bucket:   cfg.Qiniu.Bucket,
		domain:   cfg.Qiniu.Domain,
		logger:   logger,
	}

	addr := cfg.Server.HTTP.Addr
	if addr == "" {
		addr = ":8004"
	}

	logger.Info("listening", "addr", addr)
	if err := http.ListenAndServe(addr, h.routes()); err != nil {
		panic(err)
	}
}

// ========== config loader ==========

func findConfig() string {
	candidates := []string{
		"../../configs/resource.yaml",
		"configs/resource.yaml",
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "../../configs/resource.yaml"))
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "configs/resource.yaml"
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

// ========== handler ==========

type Handler struct {
	db       *gorm.DB
	uploader *storage.FormUploader
	mac      *qbox.Mac
	bucket   string
	domain   string
	logger   *slog.Logger
}

func (h *Handler) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/resource/upload", h.UploadFile)
	return mux
}

// ========== api helpers ==========

type apiResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(apiResponse{Code: code, Msg: msg, Data: data})
}

// ========== upload ==========

func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, 400, "parse multipart failed: "+err.Error(), nil)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, 400, "missing file field", nil)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		writeJSON(w, 500, "read file failed", nil)
		return
	}

	filename := r.FormValue("name")
	if filename == "" {
		filename = header.Filename
	}

	// upload to qiniu
	key := generateKey(filename)
	putPolicy := storage.PutPolicy{Scope: h.bucket}
	upToken := putPolicy.UploadToken(h.mac)

	ret := storage.PutRet{}
	if err := h.uploader.Put(r.Context(), &ret, upToken, key, strings.NewReader(string(data)), int64(len(data)), nil); err != nil {
		h.logger.Error("qiniu upload failed", "err", err)
		writeJSON(w, 500, "upload to qiniu failed", nil)
		return
	}

	url := h.domain + "/" + key

	// save to db
	record := &FileInfo{
		Name:         filename,
		URL:          url,
		UploaderID:   parseInt64(r.FormValue("uploader_id")),
		UploaderType: parseInt32(r.FormValue("uploader_type")),
		FileType:     parseInt32(r.FormValue("file_type")),
	}

	if err := h.db.Create(record).Error; err != nil {
		h.logger.Error("db insert failed", "err", err)
	}

	h.logger.Info("file uploaded", "key", key, "name", filename)
	writeJSON(w, 200, "success", map[string]interface{}{
		"file_id": record.ID,
		"key":     key,
		"url":     url,
	})
}

// ========== util ==========

func generateKey(originalName string) string {
	ext := filepath.Ext(originalName)
	if ext == "" {
		ext = ".jpg"
	}
	return fmt.Sprintf("%s%s", randomString(16), ext)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(1)
	}
	return string(b)
}

func parseInt64(s string) int64 {
	var v int64
	fmt.Sscanf(s, "%d", &v)
	return v
}

func parseInt32(s string) int32 {
	return int32(parseInt64(s))
}
