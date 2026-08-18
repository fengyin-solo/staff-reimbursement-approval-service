package store

import "reimbursement/internal/model"

func (s *MemoryStore) CreateExpense(e *model.Expense) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expenses[e.ID] = e
	return nil
}

func (s *MemoryStore) GetExpense(id string) (*model.Expense, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.expenses[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *e
	return &copy, nil
}

func (s *MemoryStore) ListExpenses() []*model.Expense {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Expense, 0, len(s.expenses))
	for _, e := range s.expenses {
		copy := *e
		list = append(list, &copy)
	}
	return list
}

func (s *MemoryStore) UpdateExpense(e *model.Expense) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expenses[e.ID]; !ok {
		return ErrNotFound
	}
	s.expenses[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteExpense(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expenses[id]; !ok {
		return ErrNotFound
	}
	delete(s.expenses, id)
	return nil
}
