package service

import (
	"testing"
	"time"

	"reimbursement/internal/config"
	"reimbursement/internal/model"
	"reimbursement/internal/store"
	"reimbursement/pkg/idgen"
	"reimbursement/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100, MaxReceipts: 5}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestCreateExpenseCrossEntityValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateExpense(model.Expense{EmployeeID: "none", TypeID: "none", Amount: 100, Reason: "test"})
	if !model.IsValidationError(err) || err.Error() != "employee_id: 员工不存在" {
		t.Errorf("expected employee not found validation, got: %v", err)
	}

	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	_, err = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: "none", Amount: 100, Reason: "test"})
	if !model.IsValidationError(err) || err.Error() != "type_id: 费用类型不存在" {
		t.Errorf("expected type not found validation, got: %v", err)
	}
}

func TestCreateExpenseAmountExceedsMax(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 5000, Enabled: true})
	_, err := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 6000, Reason: "test"})
	if !model.IsValidationError(err) || err.Error() != "amount: 报销金额超过该费用类型上限" {
		t.Errorf("expected amount exceeds validation, got: %v", err)
	}
}

func TestExpenseStateMachine(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})

	// draft -> submitted
	exp, err := svc.SubmitExpense(exp.ID, emp.ID)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if exp.Status != model.StatusSubmitted {
		t.Errorf("status = %s, want submitted", exp.Status)
	}

	// submitted -> approved
	exp, err = svc.ApproveExpense(exp.ID, emp.ID, "同意")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if exp.Status != model.StatusApproved {
		t.Errorf("status = %s, want approved", exp.Status)
	}

	// approved -> paid
	exp, err = svc.PayExpense(exp.ID, emp.ID, "已打款")
	if err != nil {
		t.Fatalf("pay: %v", err)
	}
	if exp.Status != model.StatusPaid {
		t.Errorf("status = %s, want paid", exp.Status)
	}

	// paid -> submitted illegal
	_, err = svc.SubmitExpense(exp.ID, emp.ID)
	if !model.IsValidationError(err) {
		t.Errorf("paid->submitted should fail, got: %v", err)
	}
}

func TestExpenseRejectAndResubmit(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})
	exp, _ = svc.SubmitExpense(exp.ID, emp.ID)
	exp, err := svc.RejectExpense(exp.ID, emp.ID, "信息不全")
	if err != nil {
		t.Fatalf("reject: %v", err)
	}
	if exp.Status != model.StatusRejected {
		t.Errorf("status = %s, want rejected", exp.Status)
	}

	_, err = svc.SubmitExpense(exp.ID, emp.ID)
	if !model.IsValidationError(err) {
		t.Errorf("rejected->submitted should fail, got: %v", err)
	}

	exp, err = svc.transitionExpense(exp.ID, model.StatusDraft, emp.ID, "")
	if err != nil {
		t.Fatalf("rejected->draft: %v", err)
	}
	if exp.Status != model.StatusDraft {
		t.Errorf("status = %s, want draft", exp.Status)
	}

	exp, err = svc.SubmitExpense(exp.ID, emp.ID)
	if err != nil {
		t.Fatalf("resubmit: %v", err)
	}
	if exp.Status != model.StatusSubmitted {
		t.Errorf("status = %s, want submitted", exp.Status)
	}
}

func TestReceiptAmountExceedsExpense(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})

	_, err := svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "a.jpg", Amount: 6000})
	if !model.IsValidationError(err) || err.Error() != "amount: 票据金额之和超过报销单金额" {
		t.Errorf("expected receipt amount exceeds, got: %v", err)
	}

	_, _ = svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "a.jpg", Amount: 2000})
	_, err = svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "b.jpg", Amount: 3001})
	if !model.IsValidationError(err) || err.Error() != "amount: 票据金额之和超过报销单金额" {
		t.Errorf("expected receipt sum exceeds, got: %v", err)
	}
}

func TestReceiptMaxLimit(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 100000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 100000, Reason: "出差"})
	for i := 0; i < 5; i++ {
		_, err := svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "r.jpg", Amount: 100})
		if err != nil {
			t.Fatalf("create receipt %d: %v", i, err)
		}
	}
	_, err := svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "r.jpg", Amount: 100})
	if !model.IsValidationError(err) || err.Error() != "receipts: 该报销单票据数量已达上限" {
		t.Errorf("expected max receipts exceeded, got: %v", err)
	}
}

func TestStatsAggregation(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et1, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	et2, _ := svc.CreateExpenseType(model.ExpenseType{Name: "办公", MaxAmount: 5000, Enabled: true})

	exp1, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et1.ID, Amount: 3000, Reason: "a"})
	exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et2.ID, Amount: 2000, Reason: "b"})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et1.ID, Amount: 5000, Reason: "c"})

	_, _ = svc.SubmitExpense(exp1.ID, emp.ID)
	_, _ = svc.ApproveExpense(exp1.ID, emp.ID, "ok")
	_, _ = svc.SubmitExpense(exp2.ID, emp.ID)
	_, _ = svc.RejectExpense(exp2.ID, emp.ID, "no")

	stats, err := svc.GetStats()
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}

	var approvedAmount int64
	var draftCount int
	for _, s := range stats.ByStatus {
		if s.Status == model.StatusApproved {
			approvedAmount = s.Amount
		}
		if s.Status == model.StatusDraft {
			draftCount = s.Count
		}
	}
	if approvedAmount != 3000 {
		t.Errorf("approved amount = %d, want 3000", approvedAmount)
	}
	if draftCount != 1 {
		t.Errorf("draft count = %d, want 1", draftCount)
	}

	var travelCount int
	for _, s := range stats.ByType {
		if s.TypeID == et1.ID {
			travelCount = s.Count
		}
	}
	if travelCount != 2 {
		t.Errorf("travel count = %d, want 2", travelCount)
	}
}

func TestBatchSubmitAndDelete(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a"})
	exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b"})
	exp3, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 3000, Reason: "c"})
	_, _ = svc.SubmitExpense(exp3.ID, emp.ID)

	count, _ := svc.BatchSubmitExpense([]string{exp1.ID, exp2.ID, exp3.ID}, emp.ID)
	if count != 2 {
		t.Errorf("batch submit count = %d, want 2", count)
	}

	_, _ = svc.ApproveExpense(exp3.ID, emp.ID, "ok")
	// exp1, exp2 are submitted; exp3 is approved => none deletable
	count, _ = svc.BatchDeleteExpense([]string{exp1.ID, exp2.ID, exp3.ID})
	if count != 0 {
		t.Errorf("batch delete count = %d, want 0", count)
	}

	// Create fresh drafts for delete test
	exp4, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 4000, Reason: "d"})
	exp5, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "e"})
	count, _ = svc.BatchDeleteExpense([]string{exp4.ID, exp5.ID})
	if count != 2 {
		t.Errorf("batch delete draft count = %d, want 2", count)
	}
}

func TestListExpensesPaginationAndFilter(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	for i := 0; i < 5; i++ {
		_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "test"})
	}

	items, total, err := svc.ListExpenses(model.ExpenseFilter{EmployeeID: emp.ID}, 1, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(items) != 2 {
		t.Errorf("len = %d, want 2", len(items))
	}
}

func TestApprovalRecordCreatedOnTransition(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})
	exp, _ = svc.SubmitExpense(exp.ID, emp.ID)
	exp, _ = svc.ApproveExpense(exp.ID, emp.ID, "审批通过")

	list, _, err := svc.ListApprovals(model.ApprovalFilter{ExpenseID: exp.ID}, 1, 100)
	if err != nil {
		t.Fatalf("list approvals: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("approval count = %d, want 2", len(list))
	}
	if list[0].Action != model.ActionApprove && list[1].Action != model.ActionApprove {
		t.Error("expected at least one approve action")
	}
}

func TestGetEmployeeStats(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a"})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b"})

	stats, err := svc.GetEmployeeStats(emp.ID)
	if err != nil {
		t.Fatalf("get employee stats: %v", err)
	}
	if stats["total_count"] != 2 {
		t.Errorf("total_count = %v, want 2", stats["total_count"])
	}
	if stats["total_amount"] != int64(3000) {
		t.Errorf("total_amount = %v, want 3000", stats["total_amount"])
	}
}

func TestGetMonthlyReport(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp := &model.Expense{ID: idgen.Hex(), EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a", Status: model.StatusDraft, CreatedAt: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Now()}
	_ = svc.store.CreateExpense(exp)

	report, err := svc.GetMonthlyReport(2026)
	if err != nil {
		t.Fatalf("monthly report: %v", err)
	}
	if len(report) != 1 {
		t.Fatalf("report len = %d, want 1", len(report))
	}
	if report[0].Amount != 1000 {
		t.Errorf("amount = %d, want 1000", report[0].Amount)
	}
}

func TestExpenseTimeline(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})
	exp, _ = svc.SubmitExpense(exp.ID, emp.ID)
	exp, _ = svc.ApproveExpense(exp.ID, emp.ID, "ok")

	list, err := svc.GetExpenseTimeline(exp.ID)
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("timeline len = %d, want 2", len(list))
	}
}

func TestUpdateExpenseOnlyDraft(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a"})
	exp, _ = svc.SubmitExpense(exp.ID, emp.ID)
	_, err := svc.UpdateExpense(exp.ID, model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b"})
	if !model.IsValidationError(err) || err.Error() != "status: 只有草稿状态可编辑" {
		t.Errorf("expected draft-only edit, got: %v", err)
	}
}

func TestDeleteExpenseOnlyDraft(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a"})
	exp, _ = svc.SubmitExpense(exp.ID, emp.ID)
	err := svc.DeleteExpense(exp.ID)
	if !model.IsValidationError(err) || err.Error() != "status: 只有草稿状态可删除" {
		t.Errorf("expected draft-only delete, got: %v", err)
	}
}

func TestEmployeeServiceCRUD(t *testing.T) {
	svc := newTestService()
	e, err := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := svc.GetEmployee(e.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "张三" {
		t.Errorf("name = %s, want 张三", got.Name)
	}
	updated, err := svc.UpdateEmployee(e.ID, model.Employee{Name: "李四", Dept: "产品", Role: model.RoleManager})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "李四" {
		t.Errorf("updated name = %s, want 李四", updated.Name)
	}
	if err := svc.DeleteEmployee(e.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.GetEmployee(e.ID); err == nil {
		t.Error("expected not found after delete")
	}
}

func TestEmployeeListFilter(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	_, _ = svc.CreateEmployee(model.Employee{Name: "李四", Dept: "产品", Role: model.RoleManager})
	_, _ = svc.CreateEmployee(model.Employee{Name: "王五", Dept: "技术", Role: model.RoleStaff})

	items, total, err := svc.ListEmployees(model.EmployeeFilter{Dept: "技术"}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(items) != 2 {
		t.Errorf("len = %d, want 2", len(items))
	}

	items, total, err = svc.ListEmployees(model.EmployeeFilter{Keyword: "张三"}, 1, 10)
	if err != nil {
		t.Fatalf("list keyword: %v", err)
	}
	if total != 1 {
		t.Errorf("keyword total = %d, want 1", total)
	}
}

func TestExpenseTypeServiceConflict(t *testing.T) {
	svc := newTestService()
	et1, err := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 50000, Enabled: true})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, err = svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 30000, Enabled: true})
	if err != store.ErrConflict {
		t.Errorf("expected conflict, got: %v", err)
	}
	updated, err := svc.UpdateExpenseType(et1.ID, model.ExpenseType{Name: "办公", MaxAmount: 10000, Enabled: true})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "办公" {
		t.Errorf("name = %s, want 办公", updated.Name)
	}
}

func TestExpenseTypeList(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 50000, Enabled: true})
	_, _ = svc.CreateExpenseType(model.ExpenseType{Name: "办公", MaxAmount: 20000, Enabled: false})
	items, total, err := svc.ListExpenseTypes(model.ExpenseTypeFilter{Keyword: "差旅"}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}

func TestReceiptUpdateAmountSumValidation(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})
	r1, _ := svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "a.jpg", Amount: 2000})
	r2, _ := svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "b.jpg", Amount: 2000})

	_, err := svc.UpdateReceipt(r2.ID, model.Receipt{ExpenseID: exp.ID, Filename: "b.jpg", Amount: 3001})
	if !model.IsValidationError(err) || err.Error() != "amount: 票据金额之和超过报销单金额" {
		t.Errorf("expected amount exceeds, got: %v", err)
	}

	updated, err := svc.UpdateReceipt(r2.ID, model.Receipt{ExpenseID: exp.ID, Filename: "b.jpg", Amount: 3000})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Amount != 3000 {
		t.Errorf("amount = %d, want 3000", updated.Amount)
	}

	_ = svc.DeleteReceipt(r1.ID)
	updated, err = svc.UpdateReceipt(r2.ID, model.Receipt{ExpenseID: exp.ID, Filename: "b.jpg", Amount: 5000})
	if err != nil {
		t.Fatalf("update after delete: %v", err)
	}
	if updated.Amount != 5000 {
		t.Errorf("amount = %d, want 5000", updated.Amount)
	}
}

func TestStatsEmpty(t *testing.T) {
	svc := newTestService()
	stats, err := svc.GetStats()
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	if len(stats.ByStatus) != 0 {
		t.Errorf("by_status len = %d, want 0", len(stats.ByStatus))
	}
	if len(stats.ByType) != 0 {
		t.Errorf("by_type len = %d, want 0", len(stats.ByType))
	}
	if len(stats.ByMonth) != 0 {
		t.Errorf("by_month len = %d, want 0", len(stats.ByMonth))
	}
}

func TestGetEmployeeStatsNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.GetEmployeeStats("none")
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestGetExpenseTimelineNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.GetExpenseTimeline("none")
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestBatchSubmitEmptyIDs(t *testing.T) {
	svc := newTestService()
	count, err := svc.BatchSubmitExpense([]string{}, "approver")
	if err != nil {
		t.Fatalf("batch submit empty: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestBatchDeleteEmptyIDs(t *testing.T) {
	svc := newTestService()
	count, err := svc.BatchDeleteExpense([]string{})
	if err != nil {
		t.Fatalf("batch delete empty: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestPaginationEdgeCases(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	for i := 0; i < 5; i++ {
		_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "test"})
	}

	items, total, err := svc.ListExpenses(model.ExpenseFilter{}, 2, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(items) != 2 {
		t.Errorf("page 2 len = %d, want 2", len(items))
	}

	items, total, err = svc.ListExpenses(model.ExpenseFilter{}, 10, 10)
	if err != nil {
		t.Fatalf("list page 10: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("page 10 len = %d, want 0", len(items))
	}
}

func TestListExpenseWithKeyword(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "北京出差"})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "上海会议"})

	items, total, err := svc.ListExpenses(model.ExpenseFilter{Keyword: "北京"}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}

func TestListReceiptsByExpenseFilter(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "a"})
	exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "b"})
	_, _ = svc.CreateReceipt(model.Receipt{ExpenseID: exp1.ID, Filename: "a.jpg", Amount: 1000})
	_, _ = svc.CreateReceipt(model.Receipt{ExpenseID: exp2.ID, Filename: "b.jpg", Amount: 2000})

	items, total, err := svc.ListReceipts(model.ReceiptFilter{ExpenseID: exp1.ID}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}

func TestListApprovalsByExpenseFilter(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "a"})
	exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "b"})
	_, _ = svc.SubmitExpense(exp1.ID, emp.ID)
	_, _ = svc.SubmitExpense(exp2.ID, emp.ID)

	items, total, err := svc.ListApprovals(model.ApprovalFilter{ExpenseID: exp1.ID}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}

func TestReceiptDeleteAndGetNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteReceipt("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
	if _, err := svc.GetReceipt("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestApprovalGetNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetApproval("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestCreateEmployeeValidationError(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateEmployee(model.Employee{Name: "", Dept: "技术", Role: model.RoleStaff})
	if !model.IsValidationError(err) {
		t.Errorf("expected validation error, got: %v", err)
	}
}

func TestUpdateEmployeeNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdateEmployee("none", model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestUpdateExpenseTypeNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdateExpenseType("none", model.ExpenseType{Name: "差旅", MaxAmount: 50000, Enabled: true})
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestDeleteExpenseTypeNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteExpenseType("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestDeleteEmployeeNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteEmployee("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestGetMonthlyReportEmpty(t *testing.T) {
	svc := newTestService()
	report, err := svc.GetMonthlyReport(2026)
	if err != nil {
		t.Fatalf("monthly report: %v", err)
	}
	if len(report) != 0 {
		t.Errorf("report len = %d, want 0", len(report))
	}
}

func TestGetMonthlyReportMultipleMonths(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1 := &model.Expense{ID: idgen.Hex(), EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a", Status: model.StatusDraft, CreatedAt: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Now()}
	exp2 := &model.Expense{ID: idgen.Hex(), EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b", Status: model.StatusDraft, CreatedAt: time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Now()}
	exp3 := &model.Expense{ID: idgen.Hex(), EmployeeID: emp.ID, TypeID: et.ID, Amount: 3000, Reason: "c", Status: model.StatusDraft, CreatedAt: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Now()}
	_ = svc.store.CreateExpense(exp1)
	_ = svc.store.CreateExpense(exp2)
	_ = svc.store.CreateExpense(exp3)

	report, err := svc.GetMonthlyReport(2026)
	if err != nil {
		t.Fatalf("monthly report: %v", err)
	}
	if len(report) != 2 {
		t.Errorf("report len = %d, want 2", len(report))
	}
	var total int64
	for _, r := range report {
		total += r.Amount
	}
	if total != 3000 {
		t.Errorf("total amount = %d, want 3000", total)
	}
}

func TestExpenseStateMachineAllIllegalTransitions(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "test"})

	illegal := []struct {
		from, to string
	}{
		{model.StatusDraft, model.StatusApproved},
		{model.StatusDraft, model.StatusRejected},
		{model.StatusDraft, model.StatusPaid},
		{model.StatusSubmitted, model.StatusDraft},
		{model.StatusSubmitted, model.StatusPaid},
		{model.StatusApproved, model.StatusDraft},
		{model.StatusApproved, model.StatusSubmitted},
		{model.StatusApproved, model.StatusRejected},
		{model.StatusRejected, model.StatusSubmitted},
		{model.StatusRejected, model.StatusApproved},
		{model.StatusRejected, model.StatusPaid},
		{model.StatusPaid, model.StatusDraft},
		{model.StatusPaid, model.StatusSubmitted},
		{model.StatusPaid, model.StatusApproved},
		{model.StatusPaid, model.StatusRejected},
	}

	for _, tr := range illegal {
		exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "test"})
		if tr.from == model.StatusSubmitted {
			_, _ = svc.SubmitExpense(exp2.ID, emp.ID)
		}
		if tr.from == model.StatusApproved {
			_, _ = svc.SubmitExpense(exp2.ID, emp.ID)
			_, _ = svc.ApproveExpense(exp2.ID, emp.ID, "")
		}
		if tr.from == model.StatusRejected {
			_, _ = svc.SubmitExpense(exp2.ID, emp.ID)
			_, _ = svc.RejectExpense(exp2.ID, emp.ID, "")
		}
		if tr.from == model.StatusPaid {
			_, _ = svc.SubmitExpense(exp2.ID, emp.ID)
			_, _ = svc.ApproveExpense(exp2.ID, emp.ID, "")
			_, _ = svc.PayExpense(exp2.ID, emp.ID, "")
		}
		_, err := svc.transitionExpense(exp2.ID, tr.to, emp.ID, "")
		if !model.IsValidationError(err) {
			t.Errorf("transition %s->%s should fail, got: %v", tr.from, tr.to, err)
		}
	}
}

func TestCreateExpenseTypeValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateExpenseType(model.ExpenseType{Name: "", MaxAmount: 1000, Enabled: true})
	if !model.IsValidationError(err) {
		t.Errorf("expected validation error, got: %v", err)
	}
	_, err = svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: -1, Enabled: true})
	if !model.IsValidationError(err) {
		t.Errorf("expected validation error for negative amount, got: %v", err)
	}
}

func TestUpdateReceiptNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdateReceipt("none", model.Receipt{ExpenseID: "ex1", Filename: "a.jpg", Amount: 100})
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestListApprovalsEmpty(t *testing.T) {
	svc := newTestService()
	items, total, err := svc.ListApprovals(model.ApprovalFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 0 {
		t.Errorf("total = %d, want 0", total)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestEmployeeListPaginationOutOfRange(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	items, total, err := svc.ListEmployees(model.EmployeeFilter{}, 100, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestExpenseTypeListPaginationOutOfRange(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 50000, Enabled: true})
	items, total, err := svc.ListExpenseTypes(model.ExpenseTypeFilter{}, 100, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestReceiptListPaginationOutOfRange(t *testing.T) {
	svc := newTestService()
	items, total, err := svc.ListReceipts(model.ReceiptFilter{}, 100, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 0 {
		t.Errorf("total = %d, want 0", total)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestCreateReceiptValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateReceipt(model.Receipt{ExpenseID: "", Filename: "", Amount: 0})
	if !model.IsValidationError(err) {
		t.Errorf("expected validation error, got: %v", err)
	}
}

func TestUpdateReceiptValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdateReceipt("none", model.Receipt{ExpenseID: "", Filename: "", Amount: 0})
	if !model.IsValidationError(err) {
		t.Errorf("expected validation error, got: %v", err)
	}
}

func TestGetExpenseTypeNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetExpenseType("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestCreateEmployeeDuplicateID(t *testing.T) {
	svc := newTestService()
	e1, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	got, _ := svc.GetEmployee(e1.ID)
	if got.ID != e1.ID {
		t.Errorf("id mismatch")
	}
}

func TestExpenseAmountExactlyMax(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 5000, Enabled: true})
	exp, err := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "刚好"})
	if err != nil {
		t.Fatalf("create at max amount: %v", err)
	}
	if exp.Amount != 5000 {
		t.Errorf("amount = %d, want 5000", exp.Amount)
	}
}

func TestReceiptAmountExactlyExpenseAmount(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})
	r, err := svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "a.jpg", Amount: 5000})
	if err != nil {
		t.Fatalf("create receipt at exact amount: %v", err)
	}
	if r.Amount != 5000 {
		t.Errorf("amount = %d, want 5000", r.Amount)
	}
}

func TestGetStatsByMonthOrdering(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1 := &model.Expense{ID: idgen.Hex(), EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a", Status: model.StatusDraft, CreatedAt: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Now()}
	exp2 := &model.Expense{ID: idgen.Hex(), EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b", Status: model.StatusDraft, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Now()}
	_ = svc.store.CreateExpense(exp1)
	_ = svc.store.CreateExpense(exp2)

	stats, err := svc.GetStats()
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	if len(stats.ByMonth) != 2 {
		t.Fatalf("by_month len = %d, want 2", len(stats.ByMonth))
	}
	if stats.ByMonth[0].Month != "2026-01" {
		t.Errorf("first month = %s, want 2026-01", stats.ByMonth[0].Month)
	}
	if stats.ByMonth[1].Month != "2026-03" {
		t.Errorf("second month = %s, want 2026-03", stats.ByMonth[1].Month)
	}
}

func TestEmployeeStatsByStatus(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a"})
	exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b"})
	_, _ = svc.SubmitExpense(exp1.ID, emp.ID)
	_, _ = svc.ApproveExpense(exp1.ID, emp.ID, "")
	_, _ = svc.SubmitExpense(exp2.ID, emp.ID)
	_, _ = svc.RejectExpense(exp2.ID, emp.ID, "")

	stats, err := svc.GetEmployeeStats(emp.ID)
	if err != nil {
		t.Fatalf("get employee stats: %v", err)
	}
	byStatus := stats["by_status"].(map[string]int)
	if byStatus[model.StatusApproved] != 1 {
		t.Errorf("approved count = %d, want 1", byStatus[model.StatusApproved])
	}
	if byStatus[model.StatusRejected] != 1 {
		t.Errorf("rejected count = %d, want 1", byStatus[model.StatusRejected])
	}
}

func TestTransitionExpenseNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.transitionExpense("none", model.StatusSubmitted, "approver", "")
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestCreateExpenseWithExplicitDraftStatus(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, err := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "test", Status: model.StatusDraft})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if exp.Status != model.StatusDraft {
		t.Errorf("status = %s, want draft", exp.Status)
	}
}

func TestUpdateExpenseNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdateExpense("none", model.Expense{EmployeeID: "e1", TypeID: "et1", Amount: 1000, Reason: "test"})
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestCreateEmployeeInvalidRole(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: "superadmin"})
	if !model.IsValidationError(err) {
		t.Errorf("expected validation error, got: %v", err)
	}
}

func TestExpenseTypeDeleteNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteExpenseType("none"); err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestReceiptListAll(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 5000, Reason: "出差"})
	_, _ = svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "a.jpg", Amount: 1000})
	_, _ = svc.CreateReceipt(model.Receipt{ExpenseID: exp.ID, Filename: "b.jpg", Amount: 2000})

	items, total, err := svc.ListReceipts(model.ReceiptFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(items) != 2 {
		t.Errorf("len = %d, want 2", len(items))
	}
}

func TestStatsByStatusOrdering(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	exp1, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "a"})
	exp2, _ := svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 2000, Reason: "b"})
	_, _ = svc.SubmitExpense(exp1.ID, emp.ID)
	_, _ = svc.ApproveExpense(exp1.ID, emp.ID, "")
	_, _ = svc.SubmitExpense(exp2.ID, emp.ID)

	stats, err := svc.GetStats()
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	if len(stats.ByStatus) != 2 {
		t.Errorf("by_status len = %d, want 2", len(stats.ByStatus))
	}
	if stats.ByStatus[0].Status >= stats.ByStatus[1].Status {
		t.Error("expected by_status to be sorted by status")
	}
}

func TestCanTransitionWithInvalidFrom(t *testing.T) {
	if model.CanTransition("invalid", model.StatusDraft) {
		t.Error("expected false for invalid from status")
	}
}

func TestExpenseFilterEmptyMatchAll(t *testing.T) {
	svc := newTestService()
	emp, _ := svc.CreateEmployee(model.Employee{Name: "张三", Dept: "技术", Role: model.RoleStaff})
	et, _ := svc.CreateExpenseType(model.ExpenseType{Name: "差旅", MaxAmount: 10000, Enabled: true})
	_, _ = svc.CreateExpense(model.Expense{EmployeeID: emp.ID, TypeID: et.ID, Amount: 1000, Reason: "test"})
	items, total, err := svc.ListExpenses(model.ExpenseFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}
