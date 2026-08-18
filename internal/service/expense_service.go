package service

import (
	"sort"
	"time"

	"reimbursement/internal/model"
	"reimbursement/pkg/idgen"
)

func (s *Service) CreateExpense(input model.Expense) (*model.Expense, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetEmployee(input.EmployeeID); err != nil {
		return nil, model.NewValidationError("employee_id", "员工不存在")
	}
	et, err := s.store.GetExpenseType(input.TypeID)
	if err != nil {
		return nil, model.NewValidationError("type_id", "费用类型不存在")
	}
	if input.Amount > et.MaxAmount {
		return nil, model.NewValidationError("amount", "报销金额超过该费用类型上限")
	}
	e := &model.Expense{
		ID:         idgen.Hex(),
		EmployeeID: input.EmployeeID,
		TypeID:     input.TypeID,
		Amount:     input.Amount,
		Reason:     input.Reason,
		Status:     model.StatusDraft,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.store.CreateExpense(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) GetExpense(id string) (*model.Expense, error) {
	return s.store.GetExpense(id)
}

func (s *Service) ListExpenses(filter model.ExpenseFilter, page, size int) ([]*model.Expense, int, error) {
	all := s.store.ListExpenses()
	matched := make([]*model.Expense, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Expense{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateExpense(id string, input model.Expense) (*model.Expense, error) {
	input.ID = id
	if err := input.Validate(); err != nil {
		return nil, err
	}
	e, err := s.store.GetExpense(id)
	if err != nil {
		return nil, err
	}
	if e.Status != model.StatusDraft {
		return nil, model.NewValidationError("status", "只有草稿状态可编辑")
	}
	if _, err := s.store.GetEmployee(input.EmployeeID); err != nil {
		return nil, model.NewValidationError("employee_id", "员工不存在")
	}
	et, err := s.store.GetExpenseType(input.TypeID)
	if err != nil {
		return nil, model.NewValidationError("type_id", "费用类型不存在")
	}
	if input.Amount > et.MaxAmount {
		return nil, model.NewValidationError("amount", "报销金额超过该费用类型上限")
	}
	e.EmployeeID = input.EmployeeID
	e.TypeID = input.TypeID
	e.Amount = input.Amount
	e.Reason = input.Reason
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateExpense(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) DeleteExpense(id string) error {
	e, err := s.store.GetExpense(id)
	if err != nil {
		return err
	}
	if e.Status != model.StatusDraft {
		return model.NewValidationError("status", "只有草稿状态可删除")
	}
	return s.store.DeleteExpense(id)
}

func (s *Service) SubmitExpense(id string, approverID string) (*model.Expense, error) {
	return s.transitionExpense(id, model.StatusSubmitted, approverID, "")
}

func (s *Service) ApproveExpense(id string, approverID, comment string) (*model.Expense, error) {
	return s.transitionExpense(id, model.StatusApproved, approverID, comment)
}

func (s *Service) RejectExpense(id string, approverID, comment string) (*model.Expense, error) {
	return s.transitionExpense(id, model.StatusRejected, approverID, comment)
}

func (s *Service) PayExpense(id string, approverID, comment string) (*model.Expense, error) {
	return s.transitionExpense(id, model.StatusPaid, approverID, comment)
}

func (s *Service) transitionExpense(id, toStatus, approverID, comment string) (*model.Expense, error) {
	e, err := s.store.GetExpense(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(e.Status, toStatus) {
		return nil, model.NewValidationError("status", "状态流转非法: "+e.Status+" -> "+toStatus)
	}
	if approverID == "" {
		return nil, model.NewValidationError("approver_id", "审批人 ID 不能为空")
	}
	e.Status = toStatus
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateExpense(e); err != nil {
		return nil, err
	}
	action := model.ActionApprove
	if toStatus == model.StatusRejected {
		action = model.ActionReject
	}
	ap := &model.Approval{
		ID:         idgen.Hex(),
		ExpenseID:  id,
		ApproverID: approverID,
		Action:     action,
		Comment:    comment,
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateApproval(ap); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) BatchSubmitExpense(ids []string, approverID string) (int, error) {
	count := 0
	for _, id := range ids {
		if _, err := s.SubmitExpense(id, approverID); err != nil {
			s.log.Warnf("batch submit skip %s: %v", id, err)
			continue
		}
		count++
	}
	return count, nil
}

func (s *Service) BatchDeleteExpense(ids []string) (int, error) {
	count := 0
	for _, id := range ids {
		if err := s.DeleteExpense(id); err != nil {
			s.log.Warnf("batch delete skip %s: %v", id, err)
			continue
		}
		count++
	}
	return count, nil
}
