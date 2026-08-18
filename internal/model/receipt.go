package model

import (
	"strings"
	"time"
)

type Receipt struct {
	ID        string    `json:"id"`
	ExpenseID string    `json:"expense_id"`
	Filename  string    `json:"filename"`
	Amount    int64     `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *Receipt) Validate() error {
	r.Filename = strings.TrimSpace(r.Filename)
	if r.ExpenseID == "" {
		return NewValidationError("expense_id", "报销单 ID 不能为空")
	}
	if r.Filename == "" {
		return NewValidationError("filename", "票据文件名不能为空")
	}
	if r.Amount <= 0 {
		return NewValidationError("amount", "票据金额必须大于 0")
	}
	return nil
}

type ReceiptFilter struct {
	ExpenseID string
}

func (f ReceiptFilter) Match(r *Receipt) bool {
	if f.ExpenseID != "" && r.ExpenseID != f.ExpenseID {
		return false
	}
	return true
}
