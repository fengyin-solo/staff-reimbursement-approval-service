package model

import "strings"

type ExpenseType struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MaxAmount int64  `json:"max_amount"`
	Enabled   bool   `json:"enabled"`
}

func (et *ExpenseType) Validate() error {
	et.Name = strings.TrimSpace(et.Name)
	if et.Name == "" {
		return NewValidationError("name", "费用类型名称不能为空")
	}
	if et.MaxAmount < 0 {
		return NewValidationError("max_amount", "报销上限不能为负数")
	}
	return nil
}

type ExpenseTypeFilter struct {
	Enabled bool
	Keyword string
}

func (f ExpenseTypeFilter) Match(et *ExpenseType) bool {
	if !f.Enabled && et.Enabled != f.Enabled {
		// 未设置 Enabled 筛选时跳过
		// 但这里需要区分"只查启用的"和"不限"
		// 改用 EnabledOnly 字段更清晰
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(et.Name), k) {
			return false
		}
	}
	return true
}
