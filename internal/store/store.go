// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"reimbursement/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

type Store interface {
	CreateEmployee(e *model.Employee) error
	GetEmployee(id string) (*model.Employee, error)
	ListEmployees() []*model.Employee
	UpdateEmployee(e *model.Employee) error
	DeleteEmployee(id string) error

	CreateExpenseType(et *model.ExpenseType) error
	GetExpenseType(id string) (*model.ExpenseType, error)
	ListExpenseTypes() []*model.ExpenseType
	UpdateExpenseType(et *model.ExpenseType) error
	DeleteExpenseType(id string) error

	CreateExpense(e *model.Expense) error
	GetExpense(id string) (*model.Expense, error)
	ListExpenses() []*model.Expense
	UpdateExpense(e *model.Expense) error
	DeleteExpense(id string) error

	CreateReceipt(r *model.Receipt) error
	GetReceipt(id string) (*model.Receipt, error)
	ListReceipts() []*model.Receipt
	UpdateReceipt(r *model.Receipt) error
	DeleteReceipt(id string) error
	ListReceiptsByExpense(expenseID string) []*model.Receipt

	CreateApproval(a *model.Approval) error
	GetApproval(id string) (*model.Approval, error)
	ListApprovals() []*model.Approval
	ListApprovalsByExpense(expenseID string) []*model.Approval
}
