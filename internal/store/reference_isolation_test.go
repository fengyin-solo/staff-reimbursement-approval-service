package store

import (
	"sync"
	"testing"

	"reimbursement/internal/model"
)

func TestReadMethodsKeepStoredRecordsPrivate(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateEmployee(&model.Employee{ID: "employee", Name: "张三"}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateExpenseType(&model.ExpenseType{ID: "type", Name: "差旅", MaxAmount: 1000}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateExpense(&model.Expense{ID: "expense", Amount: 1000, Reason: "出差"}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateReceipt(&model.Receipt{ID: "receipt", Filename: "a.jpg", Amount: 1000}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateApproval(&model.Approval{ID: "approval", Comment: "同意"}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		change func()
		value  func() string
		want   string
	}{
		{"employee", func() { e, _ := s.GetEmployee("employee"); e.Name = "李四" }, func() string { e, _ := s.GetEmployee("employee"); return e.Name }, "张三"},
		{"expense type", func() { e, _ := s.GetExpenseType("type"); e.Name = "办公" }, func() string { e, _ := s.GetExpenseType("type"); return e.Name }, "差旅"},
		{"expense", func() { e, _ := s.GetExpense("expense"); e.Reason = "住宿" }, func() string { e, _ := s.GetExpense("expense"); return e.Reason }, "出差"},
		{"receipt", func() { r, _ := s.GetReceipt("receipt"); r.Filename = "b.jpg" }, func() string { r, _ := s.GetReceipt("receipt"); return r.Filename }, "a.jpg"},
		{"approval", func() { a, _ := s.GetApproval("approval"); a.Comment = "拒绝" }, func() string { a, _ := s.GetApproval("approval"); return a.Comment }, "同意"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.change()
			if got := tt.value(); got != tt.want {
				t.Fatalf("stored value = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConcurrentReadsDoNotShareStoredPointer(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateEmployee(&model.Employee{ID: "employee", Name: "张三"}); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 10000; i++ {
			e, _ := s.GetEmployee("employee")
			_ = e.Name
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 10000; i++ {
			e, _ := s.GetEmployee("employee")
			e.Name = "李四"
		}
	}()
	close(start)
	wg.Wait()
}

func TestListMethodsKeepStoredRecordsPrivate(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateEmployee(&model.Employee{ID: "employee", Name: "张三"})
	_ = s.CreateExpenseType(&model.ExpenseType{ID: "type", Name: "差旅"})
	_ = s.CreateExpense(&model.Expense{ID: "expense", Reason: "出差"})
	_ = s.CreateReceipt(&model.Receipt{ID: "receipt", Filename: "a.jpg"})
	_ = s.CreateApproval(&model.Approval{ID: "approval", Comment: "同意"})

	s.ListEmployees()[0].Name = "李四"
	s.ListExpenseTypes()[0].Name = "办公"
	s.ListExpenses()[0].Reason = "住宿"
	s.ListReceipts()[0].Filename = "b.jpg"
	s.ListApprovals()[0].Comment = "拒绝"

	if got, _ := s.GetEmployee("employee"); got.Name != "张三" {
		t.Fatalf("employee list changed stored value: %q", got.Name)
	}
	if got, _ := s.GetExpenseType("type"); got.Name != "差旅" {
		t.Fatalf("expense type list changed stored value: %q", got.Name)
	}
	if got, _ := s.GetExpense("expense"); got.Reason != "出差" {
		t.Fatalf("expense list changed stored value: %q", got.Reason)
	}
	if got, _ := s.GetReceipt("receipt"); got.Filename != "a.jpg" {
		t.Fatalf("receipt list changed stored value: %q", got.Filename)
	}
	if got, _ := s.GetApproval("approval"); got.Comment != "同意" {
		t.Fatalf("approval list changed stored value: %q", got.Comment)
	}
}
