package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"bookkeeping-cli/internal/model"
	"bookkeeping-cli/internal/validator"
)

const currentVersion = 1

var ErrVersionUnsupported = errors.New("数据文件版本不受支持")

type Store interface {
	Load() ([]model.Entry, error)
	Save(entries []model.Entry) error
	Path() string
}

type ledgerFile struct {
	Version int           `json:"version"`
	Entries []model.Entry `json:"entries"`
}

type JSONStore struct {
	path string
	mu   sync.Mutex
}

func New(path string) *JSONStore {
	return &JSONStore{path: path}
}

func (s *JSONStore) Path() string {
	return s.path
}

func (s *JSONStore) Load() ([]model.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return []model.Entry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取数据文件失败: %w", err)
	}
	if len(data) == 0 {
		return []model.Entry{}, nil
	}

	var file ledgerFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("解析数据文件失败: %w", err)
	}
	if file.Version != currentVersion {
		return nil, fmt.Errorf("%w: %d", ErrVersionUnsupported, file.Version)
	}

	for i, entry := range file.Entries {
		if entry.ID == "" {
			return nil, fmt.Errorf("第 %d 条账目缺少 id", i+1)
		}
		if entry.Amount == 0 {
			return nil, fmt.Errorf("第 %d 条账目金额非法", i+1)
		}
		if _, err := validator.ValidateCategory(entry.Category); err != nil {
			return nil, fmt.Errorf("第 %d 条账目分类非法: %w", i+1, err)
		}
		if _, err := validator.ValidateDate(entry.Date); err != nil {
			return nil, fmt.Errorf("第 %d 条账目日期非法: %w", i+1, err)
		}
	}

	return file.Entries, nil
}

func (s *JSONStore) Save(entries []model.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entries == nil {
		entries = []model.Entry{}
	}
	file := ledgerFile{
		Version: currentVersion,
		Entries: entries,
	}
	payload, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化账目失败: %w", err)
	}
	payload = append(payload, '\n')

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建数据目录失败: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".ledger-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时数据文件失败: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return fmt.Errorf("设置临时数据文件权限失败: %w", err)
	}
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return fmt.Errorf("写入临时数据文件失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("同步临时数据文件失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭临时数据文件失败: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("替换数据文件失败: %w", err)
	}
	return nil
}

var _ Store = (*JSONStore)(nil)
