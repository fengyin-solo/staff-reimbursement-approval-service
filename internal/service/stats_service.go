package service

import (
	"fmt"
	"sort"

	"reimbursement/internal/model"
)

type StatusStats struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"`
}

type TypeStats struct {
	TypeID   string `json:"type_id"`
	TypeName string `json:"type_name"`
	Count    int    `json:"count"`
	Amount   int64  `json:"amount"`
}

type MonthStats struct {
	Month  string `json:"month"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"`
}

type StatsResult struct {
	ByStatus []StatusStats `json:"by_status"`
	ByType   []TypeStats   `json:"by_type"`
	ByMonth  []MonthStats  `json:"by_month"`
}

func (s *Service) GetStats() (*StatsResult, error) {
	expenses := s.store.ListExpenses()
	types := s.store.ListExpenseTypes()
	typeMap := make(map[string]string)
	for _, t := range types {
		typeMap[t.ID] = t.Name
	}

	statusMap := make(map[string]*StatusStats)
	typeStatsMap := make(map[string]*TypeStats)
	monthMap := make(map[string]*MonthStats)

	for _, e := range expenses {
		ss := statusMap[e.Status]
		if ss == nil {
			ss = &StatusStats{Status: e.Status}
			statusMap[e.Status] = ss
		}
		ss.Count++
		ss.Amount += e.Amount

		ts := typeStatsMap[e.TypeID]
		if ts == nil {
			ts = &TypeStats{TypeID: e.TypeID, TypeName: typeMap[e.TypeID]}
			typeStatsMap[e.TypeID] = ts
		}
		ts.Count++
		ts.Amount += e.Amount

		month := e.CreatedAt.Format("2006-01")
		ms := monthMap[month]
		if ms == nil {
			ms = &MonthStats{Month: month}
			monthMap[month] = ms
		}
		ms.Count++
		ms.Amount += e.Amount
	}

	res := &StatsResult{
		ByStatus: make([]StatusStats, 0, len(statusMap)),
		ByType:   make([]TypeStats, 0, len(typeStatsMap)),
		ByMonth:  make([]MonthStats, 0, len(monthMap)),
	}
	for _, v := range statusMap {
		res.ByStatus = append(res.ByStatus, *v)
	}
	sort.Slice(res.ByStatus, func(i, j int) bool {
		return res.ByStatus[i].Status < res.ByStatus[j].Status
	})
	for _, v := range typeStatsMap {
		res.ByType = append(res.ByType, *v)
	}
	sort.Slice(res.ByType, func(i, j int) bool {
		return res.ByType[i].TypeName < res.ByType[j].TypeName
	})
	for _, v := range monthMap {
		res.ByMonth = append(res.ByMonth, *v)
	}
	sort.Slice(res.ByMonth, func(i, j int) bool {
		return res.ByMonth[i].Month < res.ByMonth[j].Month
	})
	return res, nil
}

func (s *Service) GetEmployeeStats(employeeID string) (map[string]interface{}, error) {
	if _, err := s.store.GetEmployee(employeeID); err != nil {
		return nil, err
	}
	all := s.store.ListExpenses()
	var count int
	var amount int64
	statusCount := make(map[string]int)
	for _, e := range all {
		if e.EmployeeID == employeeID {
			count++
			amount += e.Amount
			statusCount[e.Status]++
		}
	}
	return map[string]interface{}{
		"employee_id":  employeeID,
		"total_count":  count,
		"total_amount": amount,
		"by_status":    statusCount,
	}, nil
}

func (s *Service) GetMonthlyReport(year int) ([]MonthStats, error) {
	prefix := fmt.Sprintf("%d", year)
	all := s.store.ListExpenses()
	monthMap := make(map[string]*MonthStats)
	for _, e := range all {
		month := e.CreatedAt.Format("2006-01")
		if !startsWith(month, prefix) {
			continue
		}
		ms := monthMap[month]
		if ms == nil {
			ms = &MonthStats{Month: month}
			monthMap[month] = ms
		}
		ms.Count++
		ms.Amount += e.Amount
	}
	res := make([]MonthStats, 0, len(monthMap))
	for _, v := range monthMap {
		res = append(res, *v)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].Month < res[j].Month
	})
	return res, nil
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func (s *Service) GetExpenseTimeline(expenseID string) ([]*model.Approval, error) {
	if _, err := s.store.GetExpense(expenseID); err != nil {
		return nil, err
	}
	list := s.store.ListApprovalsByExpense(expenseID)
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.Before(list[j].CreatedAt)
	})
	return list, nil
}
