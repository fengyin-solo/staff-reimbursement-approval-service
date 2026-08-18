package model

import (
	"strings"
	"time"
)

const (
	StatusDraft     = "draft"
	StatusSubmitted = "submitted"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusPaid      = "paid"
)

var transitions = map[string]map[string]bool{
	StatusDraft:     {StatusSubmitted: true},
	StatusSubmitted: {StatusApproved: true, StatusRejected: true},
	StatusApproved:  {StatusPaid: true},
	StatusRejected:  {StatusDraft: true},
	StatusPaid:      {},
}

func CanTransition(from, to string) bool {
	if m, ok := transitions[from]; ok {
		return m[to]
	}
	return false
}

type Expense struct {
	ID         string    `json:"id"`
	EmployeeID string    `json:"employee_id"`
	TypeID     string    `json:"type_id"`
	Amount     int64     `json:"amount"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (e *Expense) Validate() error {
	e.Reason = strings.TrimSpace(e.Reason)
	if e.EmployeeID == "" {
		return NewValidationError("employee_id", "员工 ID 不能为空")
	}
	if e.TypeID == "" {
		return NewValidationError("type_id", "费用类型 ID 不能为空")
	}
	if e.Amount <= 0 {
		return NewValidationError("amount", "报销金额必须大于 0")
	}
	if e.Reason == "" {
		return NewValidationError("reason", "报销事由不能为空")
	}
	if e.Status == "" {
		e.Status = StatusDraft
	}
	if e.Status != StatusDraft && e.Status != StatusSubmitted && e.Status != StatusApproved && e.Status != StatusRejected && e.Status != StatusPaid {
		return NewValidationError("status", "报销单状态不合法")
	}
	return nil
}

type ExpenseFilter struct {
	Status     string
	EmployeeID string
	TypeID     string
	Keyword    string
}

func (f ExpenseFilter) Match(e *Expense) bool {
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	if f.EmployeeID != "" && e.EmployeeID != f.EmployeeID {
		return false
	}
	if f.TypeID != "" && e.TypeID != f.TypeID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(e.Reason), k) {
			return false
		}
	}
	return true
}
