package store

import "reimbursement/internal/model"

func (s *MemoryStore) CreateReceipt(r *model.Receipt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.receipts[r.ID] = r
	return nil
}

func (s *MemoryStore) GetReceipt(id string) (*model.Receipt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.receipts[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *r
	return &copy, nil
}

func (s *MemoryStore) ListReceipts() []*model.Receipt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Receipt, 0, len(s.receipts))
	for _, r := range s.receipts {
		copy := *r
		list = append(list, &copy)
	}
	return list
}

func (s *MemoryStore) UpdateReceipt(r *model.Receipt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.receipts[r.ID]; !ok {
		return ErrNotFound
	}
	s.receipts[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteReceipt(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.receipts[id]; !ok {
		return ErrNotFound
	}
	delete(s.receipts, id)
	return nil
}

func (s *MemoryStore) ListReceiptsByExpense(expenseID string) []*model.Receipt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Receipt, 0)
	for _, r := range s.receipts {
		if r.ExpenseID == expenseID {
			copy := *r
			list = append(list, &copy)
		}
	}
	return list
}
