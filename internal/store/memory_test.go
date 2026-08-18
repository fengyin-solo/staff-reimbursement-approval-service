package store

import (
	"testing"

	"reimbursement/internal/model"
)

func TestMemoryStoreEmployeeCRUD(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Employee{ID: "e1", Name: "张三", Dept: "技术部", Role: model.RoleStaff}
	if err := s.CreateEmployee(e); err != nil {
		t.Fatalf("create employee: %v", err)
	}
	got, err := s.GetEmployee("e1")
	if err != nil {
		t.Fatalf("get employee: %v", err)
	}
	if got.Name != "张三" {
		t.Errorf("name = %s, want 张三", got.Name)
	}
	list := s.ListEmployees()
	if len(list) != 1 {
		t.Errorf("list len = %d, want 1", len(list))
	}
	e.Name = "李四"
	if err := s.UpdateEmployee(e); err != nil {
		t.Fatalf("update employee: %v", err)
	}
	got, _ = s.GetEmployee("e1")
	if got.Name != "李四" {
		t.Errorf("after update name = %s, want 李四", got.Name)
	}
	if err := s.DeleteEmployee("e1"); err != nil {
		t.Fatalf("delete employee: %v", err)
	}
	if _, err := s.GetEmployee("e1"); err != ErrNotFound {
		t.Errorf("after delete got err = %v, want ErrNotFound", err)
	}
	if err := s.DeleteEmployee("e1"); err != ErrNotFound {
		t.Errorf("delete again got err = %v, want ErrNotFound", err)
	}
	if err := s.UpdateEmployee(e); err != ErrNotFound {
		t.Errorf("update deleted got err = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreExpenseTypeConflict(t *testing.T) {
	s := NewMemoryStore()
	et1 := &model.ExpenseType{ID: "et1", Name: "差旅", MaxAmount: 50000, Enabled: true}
	et2 := &model.ExpenseType{ID: "et2", Name: "差旅", MaxAmount: 30000, Enabled: true}
	if err := s.CreateExpenseType(et1); err != nil {
		t.Fatalf("create first: %v", err)
	}
	if err := s.CreateExpenseType(et2); err != ErrConflict {
		t.Errorf("create duplicate name got err = %v, want ErrConflict", err)
	}
	et1.Name = "办公"
	if err := s.UpdateExpenseType(et1); err != nil {
		t.Fatalf("update: %v", err)
	}
	et3 := &model.ExpenseType{ID: "et3", Name: "办公", MaxAmount: 10000, Enabled: true}
	if err := s.CreateExpenseType(et3); err != ErrConflict {
		t.Errorf("create conflict after update got err = %v, want ErrConflict", err)
	}
}

func TestMemoryStoreExpenseTypeNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetExpenseType("none"); err != ErrNotFound {
		t.Errorf("got err = %v, want ErrNotFound", err)
	}
	if err := s.UpdateExpenseType(&model.ExpenseType{ID: "none"}); err != ErrNotFound {
		t.Errorf("update got err = %v, want ErrNotFound", err)
	}
	if err := s.DeleteExpenseType("none"); err != ErrNotFound {
		t.Errorf("delete got err = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreExpenseCRUD(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Expense{ID: "ex1", EmployeeID: "e1", TypeID: "et1", Amount: 10000, Reason: "出差", Status: model.StatusDraft}
	if err := s.CreateExpense(e); err != nil {
		t.Fatalf("create expense: %v", err)
	}
	got, err := s.GetExpense("ex1")
	if err != nil {
		t.Fatalf("get expense: %v", err)
	}
	if got.Amount != 10000 {
		t.Errorf("amount = %d, want 10000", got.Amount)
	}
	list := s.ListExpenses()
	if len(list) != 1 {
		t.Errorf("list len = %d, want 1", len(list))
	}
	e.Amount = 20000
	if err := s.UpdateExpense(e); err != nil {
		t.Fatalf("update expense: %v", err)
	}
	got, _ = s.GetExpense("ex1")
	if got.Amount != 20000 {
		t.Errorf("after update amount = %d, want 20000", got.Amount)
	}
	if err := s.DeleteExpense("ex1"); err != nil {
		t.Fatalf("delete expense: %v", err)
	}
	if _, err := s.GetExpense("ex1"); err != ErrNotFound {
		t.Errorf("after delete got err = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreReceiptCRUD(t *testing.T) {
	s := NewMemoryStore()
	r := &model.Receipt{ID: "r1", ExpenseID: "ex1", Filename: "a.jpg", Amount: 5000}
	if err := s.CreateReceipt(r); err != nil {
		t.Fatalf("create receipt: %v", err)
	}
	got, err := s.GetReceipt("r1")
	if err != nil {
		t.Fatalf("get receipt: %v", err)
	}
	if got.Amount != 5000 {
		t.Errorf("amount = %d, want 5000", got.Amount)
	}
	r.Amount = 6000
	if err := s.UpdateReceipt(r); err != nil {
		t.Fatalf("update receipt: %v", err)
	}
	got, _ = s.GetReceipt("r1")
	if got.Amount != 6000 {
		t.Errorf("after update amount = %d, want 6000", got.Amount)
	}
	if err := s.DeleteReceipt("r1"); err != nil {
		t.Fatalf("delete receipt: %v", err)
	}
	if _, err := s.GetReceipt("r1"); err != ErrNotFound {
		t.Errorf("after delete got err = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreReceiptByExpense(t *testing.T) {
	s := NewMemoryStore()
	r1 := &model.Receipt{ID: "r1", ExpenseID: "ex1", Filename: "a.jpg", Amount: 5000}
	r2 := &model.Receipt{ID: "r2", ExpenseID: "ex1", Filename: "b.jpg", Amount: 3000}
	r3 := &model.Receipt{ID: "r3", ExpenseID: "ex2", Filename: "c.jpg", Amount: 2000}
	s.CreateReceipt(r1)
	s.CreateReceipt(r2)
	s.CreateReceipt(r3)
	list := s.ListReceiptsByExpense("ex1")
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
	var total int64
	for _, rc := range list {
		total += rc.Amount
	}
	if total != 8000 {
		t.Errorf("total amount = %d, want 8000", total)
	}
}

func TestMemoryStoreApprovalCRUD(t *testing.T) {
	s := NewMemoryStore()
	a1 := &model.Approval{ID: "a1", ExpenseID: "ex1", ApproverID: "m1", Action: model.ActionApprove}
	a2 := &model.Approval{ID: "a2", ExpenseID: "ex1", ApproverID: "m2", Action: model.ActionReject}
	s.CreateApproval(a1)
	s.CreateApproval(a2)
	list := s.ListApprovalsByExpense("ex1")
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
	all := s.ListApprovals()
	if len(all) != 2 {
		t.Errorf("all len = %d, want 2", len(all))
	}
	got, err := s.GetApproval("a1")
	if err != nil {
		t.Fatalf("get approval: %v", err)
	}
	if got.Action != model.ActionApprove {
		t.Errorf("action = %s, want approve", got.Action)
	}
}

func TestMemoryStoreListEmpty(t *testing.T) {
	s := NewMemoryStore()
	if len(s.ListEmployees()) != 0 {
		t.Error("employees should be empty")
	}
	if len(s.ListExpenseTypes()) != 0 {
		t.Error("expense types should be empty")
	}
	if len(s.ListExpenses()) != 0 {
		t.Error("expenses should be empty")
	}
	if len(s.ListReceipts()) != 0 {
		t.Error("receipts should be empty")
	}
	if len(s.ListApprovals()) != 0 {
		t.Error("approvals should be empty")
	}
}
