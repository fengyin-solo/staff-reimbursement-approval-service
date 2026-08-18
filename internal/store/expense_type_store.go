package store

import "reimbursement/internal/model"

func (s *MemoryStore) CreateExpenseType(et *model.ExpenseType) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.expenseTypes {
		if exist.Name == et.Name {
			return ErrConflict
		}
	}
	s.expenseTypes[et.ID] = et
	return nil
}

func (s *MemoryStore) GetExpenseType(id string) (*model.ExpenseType, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	et, ok := s.expenseTypes[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *et
	return &copy, nil
}

func (s *MemoryStore) ListExpenseTypes() []*model.ExpenseType {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ExpenseType, 0, len(s.expenseTypes))
	for _, et := range s.expenseTypes {
		copy := *et
		list = append(list, &copy)
	}
	return list
}

func (s *MemoryStore) UpdateExpenseType(et *model.ExpenseType) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expenseTypes[et.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.expenseTypes {
		if exist.ID != et.ID && exist.Name == et.Name {
			return ErrConflict
		}
	}
	s.expenseTypes[et.ID] = et
	return nil
}

func (s *MemoryStore) DeleteExpenseType(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expenseTypes[id]; !ok {
		return ErrNotFound
	}
	delete(s.expenseTypes, id)
	return nil
}
