package model

import (
	"time"

	"bookkeeping-cli/pkg/money"
)

type Entry struct {
	ID        string       `json:"id"`
	Amount    money.Amount `json:"amount"`
	Category  string       `json:"category"`
	Date      string       `json:"date"`
	Note      string       `json:"note,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
}

type Summary struct {
	Month   string       `json:"month"`
	Income  money.Amount `json:"income"`
	Expense money.Amount `json:"expense"`
	Balance money.Amount `json:"balance"`
}

type CategoryStat struct {
	Category string       `json:"category"`
	Income   money.Amount `json:"income"`
	Expense  money.Amount `json:"expense"`
	Net      money.Amount `json:"net"`
}

func (s CategoryStat) Total() money.Amount {
	return s.Income - s.Expense
}
