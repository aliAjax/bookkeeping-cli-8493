package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"bookkeeping-cli/internal/model"
	"bookkeeping-cli/internal/store"
	"bookkeeping-cli/internal/validator"
	"bookkeeping-cli/pkg/money"
)

var (
	ErrEntryNotFound = errors.New("未找到指定账目")
	ErrEmptyID       = errors.New("删除账目时必须提供 id")
)

type LedgerService struct {
	store store.Store
	mu    sync.Mutex
	metrics metrics
}

func New(dataStore store.Store) *LedgerService {
	return &LedgerService{store: dataStore, metrics: newMetrics()}
}

func (s *LedgerService) Add(amountText, category, date, note string) (model.Entry, error) {
	s.metrics.recordAdd()
	s.mu.Lock()
	defer s.mu.Unlock()

	amount, err := money.Parse(amountText)
	if err != nil {
		return model.Entry{}, err
	}
	category, err = validator.ValidateCategory(category)
	if err != nil {
		return model.Entry{}, err
	}
	date, err = validator.ValidateDate(date)
	if err != nil {
		return model.Entry{}, err
	}
	note, err = validator.ValidateNote(note)
	if err != nil {
		return model.Entry{}, err
	}

	now := time.Now()
	entry := model.Entry{
		ID:        newID(now),
		Amount:    amount,
		Category:  category,
		Date:      date,
		Note:      note,
		CreatedAt: now,
	}

	entries, err := s.store.Load()
	if err != nil {
		return model.Entry{}, err
	}
	s.metrics.recordLoad()
	entries = append(entries, entry)
	if err := s.store.Save(entries); err != nil {
		return model.Entry{}, err
	}
	s.metrics.recordSave()
	return entry, nil
}

type ListOptions struct {
	Month    string
	Category string
}

func (s *LedgerService) List(opts ListOptions) ([]model.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metrics.recordList()

	entries, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	if opts.Month != "" {
		opts.Month, err = validator.ValidateMonth(opts.Month)
		if err != nil {
			return nil, err
		}
	}
	if opts.Category != "" {
		opts.Category, err = validator.ValidateCategory(opts.Category)
		if err != nil {
			return nil, err
		}
	}

	filtered := make([]model.Entry, 0, len(entries))
	for _, entry := range entries {
		if opts.Month != "" && !strings.HasPrefix(entry.Date, opts.Month+"-") {
			continue
		}
		if opts.Category != "" && entry.Category != opts.Category {
			continue
		}
		filtered = append(filtered, entry)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Date != filtered[j].Date {
			return filtered[i].Date > filtered[j].Date
		}
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	return filtered, nil
}

func (s *LedgerService) Summary(month string) (model.Summary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if month == "" {
		month = time.Now().Format("2006-01")
	}
	month, err := validator.ValidateMonth(month)
	if err != nil {
		return model.Summary{}, err
	}

	entries, err := s.store.Load()
	if err != nil {
		return model.Summary{}, err
	}

	var income, expense int64
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Date, month+"-") {
			continue
		}
		if entry.Amount > 0 {
			income += entry.Amount.Cents()
		} else {
			expense += -entry.Amount.Cents()
		}
	}
	return model.Summary{
		Month:   month,
		Income:  money.Amount(income),
		Expense: money.Amount(expense),
		Balance: money.Amount(income - expense),
	}, nil
}

func (s *LedgerService) CategoryStats(month string) ([]model.CategoryStat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if month != "" {
		validatedMonth, err := validator.ValidateMonth(month)
		if err != nil {
			return nil, err
		}
		month = validatedMonth
	}

	entries, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	stats := map[string]*model.CategoryStat{}
	for _, entry := range entries {
		if month != "" && !strings.HasPrefix(entry.Date, month+"-") {
			continue
		}
		stat, ok := stats[entry.Category]
		if !ok {
			stat = &model.CategoryStat{Category: entry.Category}
			stats[entry.Category] = stat
		}
		if entry.Amount > 0 {
			stat.Income += entry.Amount
		} else {
			stat.Expense += -entry.Amount
		}
	}

	result := make([]model.CategoryStat, 0, len(stats))
	for _, stat := range stats {
		stat.Net = stat.Income - stat.Expense
		result = append(result, *stat)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Net != result[j].Net {
			return result[i].Net > result[j].Net
		}
		return result[i].Category < result[j].Category
	})
	return result, nil
}

func (s *LedgerService) Delete(id string) (model.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metrics.recordDelete()

	id = strings.TrimSpace(id)
	if id == "" {
		return model.Entry{}, ErrEmptyID
	}
	entries, err := s.store.Load()
	if err != nil {
		return model.Entry{}, err
	}
	s.metrics.recordLoad()

	index := -1
	for i, entry := range entries {
		if entry.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return model.Entry{}, fmt.Errorf("%w: %s", ErrEntryNotFound, id)
	}

	deleted := entries[index]
	entries = append(entries[:index], entries[index+1:]...)
	if err := s.store.Save(entries); err != nil {
		return model.Entry{}, err
	}
	return deleted, nil
}

func newID(now time.Time) string {
	var random [4]byte
	if _, err := rand.Read(random[:]); err != nil {
		return fmt.Sprintf("e-%d", now.UnixNano())
	}
	return fmt.Sprintf("e-%s-%s", now.Format("20060102150405"), hex.EncodeToString(random[:]))
}
