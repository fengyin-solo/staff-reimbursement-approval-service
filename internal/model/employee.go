package model

import "strings"

const (
	RoleAdmin   = "admin"
	RoleManager = "manager"
	RoleStaff   = "staff"
)

type Employee struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Dept string `json:"dept"`
	Role string `json:"role"`
}

func (e *Employee) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	e.Dept = strings.TrimSpace(e.Dept)
	e.Role = strings.TrimSpace(e.Role)
	if e.Name == "" {
		return NewValidationError("name", "员工姓名不能为空")
	}
	if e.Dept == "" {
		return NewValidationError("dept", "部门不能为空")
	}
	if e.Role == "" {
		return NewValidationError("role", "角色不能为空")
	}
	if e.Role != RoleAdmin && e.Role != RoleManager && e.Role != RoleStaff {
		return NewValidationError("role", "角色不合法")
	}
	return nil
}

type EmployeeFilter struct {
	Dept    string
	Role    string
	Keyword string
}

func (f EmployeeFilter) Match(e *Employee) bool {
	if f.Dept != "" && e.Dept != f.Dept {
		return false
	}
	if f.Role != "" && e.Role != f.Role {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	return true
}
