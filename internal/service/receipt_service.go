package service

import (
	"sort"
	"time"

	"reimbursement/internal/model"
	"reimbursement/pkg/idgen"
)

func (s *Service) CreateReceipt(input model.Receipt) (*model.Receipt, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	exp, err := s.store.GetExpense(input.ExpenseID)
	if err != nil {
		return nil, model.NewValidationError("expense_id", "报销单不存在")
	}
	receipts := s.store.ListReceiptsByExpense(input.ExpenseID)
	if len(receipts) >= s.cfg.MaxReceipts {
		return nil, model.NewValidationError("receipts", "该报销单票据数量已达上限")
	}
	var sum int64
	for _, r := range receipts {
		sum += r.Amount
	}
	if sum+input.Amount > exp.Amount {
		return nil, model.NewValidationError("amount", "票据金额之和超过报销单金额")
	}
	r := &model.Receipt{
		ID:        idgen.Hex(),
		ExpenseID: input.ExpenseID,
		Filename:  input.Filename,
		Amount:    input.Amount,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateReceipt(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) GetReceipt(id string) (*model.Receipt, error) {
	return s.store.GetReceipt(id)
}

func (s *Service) ListReceipts(filter model.ReceiptFilter, page, size int) ([]*model.Receipt, int, error) {
	all := s.store.ListReceipts()
	matched := make([]*model.Receipt, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Receipt{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateReceipt(id string, input model.Receipt) (*model.Receipt, error) {
	input.ID = id
	if err := input.Validate(); err != nil {
		return nil, err
	}
	r, err := s.store.GetReceipt(id)
	if err != nil {
		return nil, err
	}
	exp, err := s.store.GetExpense(input.ExpenseID)
	if err != nil {
		return nil, model.NewValidationError("expense_id", "报销单不存在")
	}
	receipts := s.store.ListReceiptsByExpense(input.ExpenseID)
	var sum int64
	for _, exist := range receipts {
		if exist.ID != id {
			sum += exist.Amount
		}
	}
	if sum+input.Amount > exp.Amount {
		return nil, model.NewValidationError("amount", "票据金额之和超过报销单金额")
	}
	r.ExpenseID = input.ExpenseID
	r.Filename = input.Filename
	r.Amount = input.Amount
	if err := s.store.UpdateReceipt(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteReceipt(id string) error {
	return s.store.DeleteReceipt(id)
}
