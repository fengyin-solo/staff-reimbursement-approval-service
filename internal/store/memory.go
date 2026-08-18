package store

import (
	"sync"

	"reimbursement/internal/model"
)

type MemoryStore struct {
	mu            sync.RWMutex
	employees     map[string]*model.Employee
	expenseTypes  map[string]*model.ExpenseType
	expenses      map[string]*model.Expense
	receipts      map[string]*model.Receipt
	approvals     map[string]*model.Approval
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		employees:    make(map[string]*model.Employee),
		expenseTypes: make(map[string]*model.ExpenseType),
		expenses:     make(map[string]*model.Expense),
		receipts:     make(map[string]*model.Receipt),
		approvals:    make(map[string]*model.Approval),
	}
}

var _ Store = (*MemoryStore)(nil)
