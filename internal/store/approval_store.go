package store

import "reimbursement/internal/model"

func (s *MemoryStore) CreateApproval(a *model.Approval) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.approvals[a.ID] = a
	return nil
}

func (s *MemoryStore) GetApproval(id string) (*model.Approval, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.approvals[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *a
	return &copy, nil
}

func (s *MemoryStore) ListApprovals() []*model.Approval {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Approval, 0, len(s.approvals))
	for _, a := range s.approvals {
		copy := *a
		list = append(list, &copy)
	}
	return list
}

func (s *MemoryStore) ListApprovalsByExpense(expenseID string) []*model.Approval {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Approval, 0)
	for _, a := range s.approvals {
		if a.ExpenseID == expenseID {
			copy := *a
			list = append(list, &copy)
		}
	}
	return list
}
