package service

import (
	"sort"

	"reimbursement/internal/model"
)

func (s *Service) GetApproval(id string) (*model.Approval, error) {
	return s.store.GetApproval(id)
}

func (s *Service) ListApprovals(filter model.ApprovalFilter, page, size int) ([]*model.Approval, int, error) {
	all := s.store.ListApprovals()
	matched := make([]*model.Approval, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Approval{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
