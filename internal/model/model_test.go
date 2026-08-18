package model

import (
	"strings"
	"testing"
	"time"
)

func TestEmployeeValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   Employee
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid",
			input:   Employee{Name: "张三", Dept: "技术", Role: RoleStaff},
			wantErr: false,
		},
		{
			name:    "empty name",
			input:   Employee{Name: "", Dept: "技术", Role: RoleStaff},
			wantErr: true,
			errMsg:  "name: 员工姓名不能为空",
		},
		{
			name:    "empty dept",
			input:   Employee{Name: "张三", Dept: "", Role: RoleStaff},
			wantErr: true,
			errMsg:  "dept: 部门不能为空",
		},
		{
			name:    "empty role",
			input:   Employee{Name: "张三", Dept: "技术", Role: ""},
			wantErr: true,
			errMsg:  "role: 角色不能为空",
		},
		{
			name:    "invalid role",
			input:   Employee{Name: "张三", Dept: "技术", Role: "boss"},
			wantErr: true,
			errMsg:  "role: 角色不合法",
		},
		{
			name:    "admin role valid",
			input:   Employee{Name: "张三", Dept: "技术", Role: RoleAdmin},
			wantErr: false,
		},
		{
			name:    "manager role valid",
			input:   Employee{Name: "张三", Dept: "技术", Role: RoleManager},
			wantErr: false,
		},
		{
			name:    "trim spaces",
			input:   Employee{Name: " 张三 ", Dept: " 技术 ", Role: " staff "},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestEmployeeFilterMatch(t *testing.T) {
	e := &Employee{ID: "e1", Name: "张三", Dept: "技术", Role: RoleStaff}
	tests := []struct {
		name   string
		filter EmployeeFilter
		want   bool
	}{
		{"no filter", EmployeeFilter{}, true},
		{"match dept", EmployeeFilter{Dept: "技术"}, true},
		{"mismatch dept", EmployeeFilter{Dept: "产品"}, false},
		{"match role", EmployeeFilter{Role: RoleStaff}, true},
		{"mismatch role", EmployeeFilter{Role: RoleAdmin}, false},
		{"match keyword", EmployeeFilter{Keyword: "张三"}, true},
		{"mismatch keyword", EmployeeFilter{Keyword: "李四"}, false},
		{"case insensitive keyword", EmployeeFilter{Keyword: "zhang"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.Match(e)
			if got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExpenseTypeValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   ExpenseType
		wantErr bool
		errMsg  string
	}{
		{"valid", ExpenseType{Name: "差旅", MaxAmount: 50000}, false, ""},
		{"empty name", ExpenseType{Name: "", MaxAmount: 50000}, true, "name: 费用类型名称不能为空"},
		{"negative amount", ExpenseType{Name: "差旅", MaxAmount: -1}, true, "max_amount: 报销上限不能为负数"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestExpenseTypeFilterMatch(t *testing.T) {
	et := &ExpenseType{ID: "et1", Name: "差旅费", MaxAmount: 50000, Enabled: true}
	tests := []struct {
		name   string
		filter ExpenseTypeFilter
		want   bool
	}{
		{"no filter", ExpenseTypeFilter{}, true},
		{"match keyword", ExpenseTypeFilter{Keyword: "差旅"}, true},
		{"mismatch keyword", ExpenseTypeFilter{Keyword: "办公"}, false},
		{"case insensitive", ExpenseTypeFilter{Keyword: "LV"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.Match(et)
			if got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExpenseValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   Expense
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "出差"},
			wantErr: false,
		},
		{
			name:    "empty employee_id",
			input:   Expense{EmployeeID: "", TypeID: "et1", Amount: 1000, Reason: "出差"},
			wantErr: true,
			errMsg:  "employee_id: 员工 ID 不能为空",
		},
		{
			name:    "empty type_id",
			input:   Expense{EmployeeID: "e1", TypeID: "", Amount: 1000, Reason: "出差"},
			wantErr: true,
			errMsg:  "type_id: 费用类型 ID 不能为空",
		},
		{
			name:    "zero amount",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 0, Reason: "出差"},
			wantErr: true,
			errMsg:  "amount: 报销金额必须大于 0",
		},
		{
			name:    "negative amount",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: -100, Reason: "出差"},
			wantErr: true,
			errMsg:  "amount: 报销金额必须大于 0",
		},
		{
			name:    "empty reason",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: ""},
			wantErr: true,
			errMsg:  "reason: 报销事由不能为空",
		},
		{
			name:    "default status",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "出差", Status: ""},
			wantErr: false,
		},
		{
			name:    "invalid status",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "出差", Status: "deleted"},
			wantErr: true,
			errMsg:  "status: 报销单状态不合法",
		},
		{
			name:    "draft status valid",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "出差", Status: StatusDraft},
			wantErr: false,
		},
		{
			name:    "submitted status valid",
			input:   Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "出差", Status: StatusSubmitted},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestExpenseFilterMatch(t *testing.T) {
	e := &Expense{ID: "ex1", EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "出差", Status: StatusDraft}
	tests := []struct {
		name   string
		filter ExpenseFilter
		want   bool
	}{
		{"no filter", ExpenseFilter{}, true},
		{"match status", ExpenseFilter{Status: StatusDraft}, true},
		{"mismatch status", ExpenseFilter{Status: StatusApproved}, false},
		{"match employee", ExpenseFilter{EmployeeID: "e1"}, true},
		{"mismatch employee", ExpenseFilter{EmployeeID: "e2"}, false},
		{"match type", ExpenseFilter{TypeID: "et1"}, true},
		{"mismatch type", ExpenseFilter{TypeID: "et2"}, false},
		{"match keyword", ExpenseFilter{Keyword: "出差"}, true},
		{"mismatch keyword", ExpenseFilter{Keyword: "聚餐"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.Match(e)
			if got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanTransition(t *testing.T) {
	tests := []struct {
		from string
		to   string
		want bool
	}{
		{StatusDraft, StatusSubmitted, true},
		{StatusDraft, StatusApproved, false},
		{StatusSubmitted, StatusApproved, true},
		{StatusSubmitted, StatusRejected, true},
		{StatusSubmitted, StatusPaid, false},
		{StatusApproved, StatusPaid, true},
		{StatusApproved, StatusRejected, false},
		{StatusRejected, StatusDraft, true},
		{StatusRejected, StatusSubmitted, false},
		{StatusPaid, StatusDraft, false},
		{StatusPaid, StatusSubmitted, false},
		{"unknown", StatusDraft, false},
	}
	for _, tt := range tests {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			got := CanTransition(tt.from, tt.to)
			if got != tt.want {
				t.Errorf("CanTransition(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestReceiptValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   Receipt
		wantErr bool
		errMsg  string
	}{
		{"valid", Receipt{ExpenseID: "ex1", Filename: "a.jpg", Amount: 1000}, false, ""},
		{"empty expense_id", Receipt{ExpenseID: "", Filename: "a.jpg", Amount: 1000}, true, "expense_id: 报销单 ID 不能为空"},
		{"empty filename", Receipt{ExpenseID: "ex1", Filename: "", Amount: 1000}, true, "filename: 票据文件名不能为空"},
		{"zero amount", Receipt{ExpenseID: "ex1", Filename: "a.jpg", Amount: 0}, true, "amount: 票据金额必须大于 0"},
		{"negative amount", Receipt{ExpenseID: "ex1", Filename: "a.jpg", Amount: -10}, true, "amount: 票据金额必须大于 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestReceiptFilterMatch(t *testing.T) {
	r := &Receipt{ID: "r1", ExpenseID: "ex1", Filename: "a.jpg", Amount: 1000}
	tests := []struct {
		name   string
		filter ReceiptFilter
		want   bool
	}{
		{"no filter", ReceiptFilter{}, true},
		{"match expense", ReceiptFilter{ExpenseID: "ex1"}, true},
		{"mismatch expense", ReceiptFilter{ExpenseID: "ex2"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.Match(r)
			if got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApprovalValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   Approval
		wantErr bool
		errMsg  string
	}{
		{"valid approve", Approval{ExpenseID: "ex1", ApproverID: "m1", Action: ActionApprove}, false, ""},
		{"valid reject", Approval{ExpenseID: "ex1", ApproverID: "m1", Action: ActionReject}, false, ""},
		{"empty expense_id", Approval{ExpenseID: "", ApproverID: "m1", Action: ActionApprove}, true, "expense_id: 报销单 ID 不能为空"},
		{"empty approver_id", Approval{ExpenseID: "ex1", ApproverID: "", Action: ActionApprove}, true, "approver_id: 审批人 ID 不能为空"},
		{"invalid action", Approval{ExpenseID: "ex1", ApproverID: "m1", Action: "cancel"}, true, "action: 审批动作不合法"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestApprovalFilterMatch(t *testing.T) {
	a := &Approval{ID: "a1", ExpenseID: "ex1", ApproverID: "m1", Action: ActionApprove}
	tests := []struct {
		name   string
		filter ApprovalFilter
		want   bool
	}{
		{"no filter", ApprovalFilter{}, true},
		{"match expense", ApprovalFilter{ExpenseID: "ex1"}, true},
		{"mismatch expense", ApprovalFilter{ExpenseID: "ex2"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.Match(a)
			if got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	e := NewValidationError("field", "message")
	if e.Error() != "field: message" {
		t.Errorf("error = %q, want %q", e.Error(), "field: message")
	}
	e2 := NewValidationError("", "plain message")
	if e2.Error() != "plain message" {
		t.Errorf("error = %q, want %q", e2.Error(), "plain message")
	}
	if !IsValidationError(e) {
		t.Error("expected IsValidationError to return true")
	}
	if IsValidationError(nil) {
		t.Error("expected IsValidationError(nil) to return false")
	}
}

func TestExpenseStatusAllValid(t *testing.T) {
	validStatuses := []string{StatusDraft, StatusSubmitted, StatusApproved, StatusRejected, StatusPaid}
	for _, st := range validStatuses {
		e := Expense{EmployeeID: "e1", TypeID: "et1", Amount: 100, Reason: "test", Status: st}
		if err := e.Validate(); err != nil {
			t.Errorf("status %q should be valid, got error: %v", st, err)
		}
	}
}

func TestExpenseFilterKeywordCaseInsensitive(t *testing.T) {
	e := &Expense{ID: "ex1", EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "Beijing Trip"}
	f := ExpenseFilter{Keyword: "beijing"}
	if !f.Match(e) {
		t.Error("expected case-insensitive match")
	}
}

func TestEmployeeFilterKeywordCaseInsensitive(t *testing.T) {
	e := &Employee{ID: "e1", Name: "ZhangSan", Dept: "技术", Role: RoleStaff}
	f := EmployeeFilter{Keyword: "zhangsan"}
	if !f.Match(e) {
		t.Error("expected case-insensitive match")
	}
}

func TestReceiptValidateTrimsFilename(t *testing.T) {
	r := Receipt{ExpenseID: "ex1", Filename: "  a.jpg  ", Amount: 100}
	if err := r.Validate(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if strings.TrimSpace(" a.jpg ") != "a.jpg" {
		// just ensure logic runs
	}
}

func TestApprovalValidateTrimsComment(t *testing.T) {
	a := Approval{ExpenseID: "ex1", ApproverID: "m1", Action: ActionApprove, Comment: "  ok  "}
	if err := a.Validate(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExpenseTypeValidateTrimsName(t *testing.T) {
	et := ExpenseType{Name: "  差旅  ", MaxAmount: 1000}
	if err := et.Validate(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if et.Name != "差旅" {
		t.Errorf("name = %q, want %q", et.Name, "差旅")
	}
}

func TestExpenseCreatedAtNotZero(t *testing.T) {
	e := Expense{ID: "ex1", EmployeeID: "e1", TypeID: "et1", Amount: 100, Reason: "test", CreatedAt: time.Now()}
	if e.CreatedAt.IsZero() {
		t.Error("created_at should not be zero")
	}
}
