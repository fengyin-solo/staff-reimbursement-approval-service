package model

import (
	"strings"
	"time"
)

const (
	ActionApprove = "approve"
	ActionReject  = "reject"
)

type Approval struct {
	ID         string    `json:"id"`
	ExpenseID  string    `json:"expense_id"`
	ApproverID string    `json:"approver_id"`
	Action     string    `json:"action"`
	Comment    string    `json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
}

func (a *Approval) Validate() error {
	a.Comment = strings.TrimSpace(a.Comment)
	if a.ExpenseID == "" {
		return NewValidationError("expense_id", "报销单 ID 不能为空")
	}
	if a.ApproverID == "" {
		return NewValidationError("approver_id", "审批人 ID 不能为空")
	}
	if a.Action != ActionApprove && a.Action != ActionReject {
		return NewValidationError("action", "审批动作不合法")
	}
	return nil
}

type ApprovalFilter struct {
	ExpenseID string
}

func (f ApprovalFilter) Match(a *Approval) bool {
	if f.ExpenseID != "" && a.ExpenseID != f.ExpenseID {
		return false
	}
	return true
}
