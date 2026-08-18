package service

import (
	"sort"

	"reimbursement/internal/model"
	"reimbursement/pkg/idgen"
)

func (s *Service) CreateExpenseType(input model.ExpenseType) (*model.ExpenseType, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	et := &model.ExpenseType{
		ID:        idgen.Hex(),
		Name:      input.Name,
		MaxAmount: input.MaxAmount,
		Enabled:   input.Enabled,
	}
	if err := s.store.CreateExpenseType(et); err != nil {
		return nil, err
	}
	return et, nil
}

func (s *Service) GetExpenseType(id string) (*model.ExpenseType, error) {
	return s.store.GetExpenseType(id)
}

func (s *Service) ListExpenseTypes(filter model.ExpenseTypeFilter, page, size int) ([]*model.ExpenseType, int, error) {
	all := s.store.ListExpenseTypes()
	matched := make([]*model.ExpenseType, 0, len(all))
	for _, et := range all {
		if filter.Match(et) {
			matched = append(matched, et)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].ID < matched[j].ID
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ExpenseType{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateExpenseType(id string, input model.ExpenseType) (*model.ExpenseType, error) {
	input.ID = id
	if err := input.Validate(); err != nil {
		return nil, err
	}
	et, err := s.store.GetExpenseType(id)
	if err != nil {
		return nil, err
	}
	et.Name = input.Name
	et.MaxAmount = input.MaxAmount
	et.Enabled = input.Enabled
	if err := s.store.UpdateExpenseType(et); err != nil {
		return nil, err
	}
	return et, nil
}

func (s *Service) DeleteExpenseType(id string) error {
	return s.store.DeleteExpenseType(id)
}
