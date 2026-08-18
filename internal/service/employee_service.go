package service

import (
	"sort"

	"reimbursement/internal/model"
	"reimbursement/pkg/idgen"
)

func (s *Service) CreateEmployee(input model.Employee) (*model.Employee, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	e := &model.Employee{
		ID:   idgen.Hex(),
		Name: input.Name,
		Dept: input.Dept,
		Role: input.Role,
	}
	if err := s.store.CreateEmployee(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) GetEmployee(id string) (*model.Employee, error) {
	return s.store.GetEmployee(id)
}

func (s *Service) ListEmployees(filter model.EmployeeFilter, page, size int) ([]*model.Employee, int, error) {
	all := s.store.ListEmployees()
	matched := make([]*model.Employee, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].ID < matched[j].ID
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Employee{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateEmployee(id string, input model.Employee) (*model.Employee, error) {
	input.ID = id
	if err := input.Validate(); err != nil {
		return nil, err
	}
	e, err := s.store.GetEmployee(id)
	if err != nil {
		return nil, err
	}
	e.Name = input.Name
	e.Dept = input.Dept
	e.Role = input.Role
	if err := s.store.UpdateEmployee(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) DeleteEmployee(id string) error {
	return s.store.DeleteEmployee(id)
}
