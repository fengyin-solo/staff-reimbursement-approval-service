package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"reimbursement/internal/config"
	"reimbursement/internal/model"
	"reimbursement/internal/service"
	"reimbursement/internal/store"
	"reimbursement/pkg/logger"
)

func newTestServer() *Server {
	cfg := &config.Config{MaxPageSize: 100, MaxReceipts: 5}
	log := logger.NewLevel(logger.LevelError)
	svc := service.New(store.NewMemoryStore(), log, cfg)
	return NewServer(svc, log, cfg)
}

func TestCreateEmployeeHandler(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"张三","dept":"技术","role":"staff"}`
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["code"].(float64) != 0 {
		t.Errorf("code = %v, want 0", resp["code"])
	}
}

func TestCreateEmployeeValidation(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"","dept":"技术","role":"staff"}`
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestGetEmployeeNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/employees/none", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestUpdateAndDeleteEmployee(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"张三","dept":"技术","role":"staff"}`
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var createResp struct {
		Code int            `json:"code"`
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	id := createResp.Data.ID

	upd := `{"name":"李四","dept":"产品","role":"manager"}`
	req = httptest.NewRequest(http.MethodPut, "/api/employees/"+id, bytes.NewBufferString(upd))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("update status = %d, want 200", w.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/employees/"+id, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("delete status = %d, want 204", w.Code)
	}
}

func TestListEmployeesPagination(t *testing.T) {
	srv := newTestServer()
	for i := 0; i < 3; i++ {
		body := `{"name":"张三","dept":"技术","role":"staff"}`
		req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		srv.Routes().ServeHTTP(w, req)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/employees?page=1&size=2", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Items      []model.Employee `json:"items"`
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Data.Pagination.Total != 3 {
		t.Errorf("total = %d, want 3", resp.Data.Pagination.Total)
	}
	if len(resp.Data.Items) != 2 {
		t.Errorf("items len = %d, want 2", len(resp.Data.Items))
	}
}

func TestCreateExpenseTypeHandler(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"差旅","max_amount":50000,"enabled":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", w.Code)
	}
}

func TestCreateExpenseTypeConflict(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"差旅","max_amount":50000,"enabled":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", w.Code)
	}
}

func TestExpenseLifecycleHandler(t *testing.T) {
	srv := newTestServer()
	// create employee
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	// create expense type
	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	// create expense
	expBody := `{"employee_id":"` + empID + `","type_id":"` + etID + `","amount":50000,"reason":"出差"}`
	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(expBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create expense status = %d, want 201", w.Code)
	}
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	// submit
	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/submit", bytes.NewBufferString(`{"approver_id":"`+empID+`"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("submit status = %d, want 200", w.Code)
	}

	// approve
	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/approve", bytes.NewBufferString(`{"approver_id":"`+empID+`","comment":"同意"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("approve status = %d, want 200", w.Code)
	}

	// pay
	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/pay", bytes.NewBufferString(`{"approver_id":"`+empID+`","comment":"已打款"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("pay status = %d, want 200", w.Code)
	}

	// illegal transition
	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/submit", bytes.NewBufferString(`{"approver_id":"`+empID+`"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("illegal transition status = %d, want 400", w.Code)
	}
}

func TestCreateExpenseValidation(t *testing.T) {
	srv := newTestServer()
	body := `{"employee_id":"","type_id":"","amount":0,"reason":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestCreateExpenseCrossEntity(t *testing.T) {
	srv := newTestServer()
	body := `{"employee_id":"none","type_id":"none","amount":1000,"reason":"test"}`
	req := httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestReceiptHandler(t *testing.T) {
	srv := newTestServer()
	// setup employee and type
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":50000,"reason":"出差"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	// create receipt
	req = httptest.NewRequest(http.MethodPost, "/api/receipts", bytes.NewBufferString(`{"expense_id":"`+expID+`","filename":"a.jpg","amount":20000}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("create receipt status = %d, want 201", w.Code)
	}

	// list receipts
	req = httptest.NewRequest(http.MethodGet, "/api/receipts?expense_id="+expID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("list receipts status = %d, want 200", w.Code)
	}
}

func TestStatsHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestGetExpenseTimelineHandler(t *testing.T) {
	srv := newTestServer()
	// setup
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":50000,"reason":"出差"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/submit", bytes.NewBufferString(`{"approver_id":"`+empID+`"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)

	req = httptest.NewRequest(http.MethodGet, "/api/expenses/"+expID+"/timeline", nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("timeline status = %d, want 200", w.Code)
	}
}

func TestBatchSubmitHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	// create two expenses
	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":1000,"reason":"a"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var exp1Resp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &exp1Resp)

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":2000,"reason":"b"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var exp2Resp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &exp2Resp)

	body := `{"ids":["` + exp1Resp.Data.ID + `","` + exp2Resp.Data.ID + `"],"approver_id":"` + empID + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/expenses/batch-submit", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("batch submit status = %d, want 200", w.Code)
	}
}

func TestEmployeeFilterHandler(t *testing.T) {
	srv := newTestServer()
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		srv.Routes().ServeHTTP(w, req)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/employees?dept=技术", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	var resp struct {
		Data struct {
			Items      []model.Employee `json:"items"`
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
		} `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Data.Pagination.Total != 2 {
		t.Errorf("total = %d, want 2", resp.Data.Pagination.Total)
	}
}

func TestExpenseFilterHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":5000,"reason":"出差"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)

	req = httptest.NewRequest(http.MethodGet, "/api/expenses?status=draft&employee_id="+empID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestBadRequestBody(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{bad json`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestMonthlyReportHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/stats/monthly?year=2026", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestMonthlyReportBadYear(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/stats/monthly?year=abc", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestDeleteExpenseHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":1000,"reason":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodDelete, "/api/expenses/"+expID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", w.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/expenses/"+expID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestRejectExpenseHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":1000,"reason":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/submit", bytes.NewBufferString(`{"approver_id":"`+empID+`"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)

	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/reject", bytes.NewBufferString(`{"approver_id":"`+empID+`","comment":"驳回"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestGetReceiptHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":5000,"reason":"出差"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/receipts", bytes.NewBufferString(`{"expense_id":"`+expID+`","filename":"a.jpg","amount":1000}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var rResp struct {
		Data model.Receipt `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &rResp)
	rID := rResp.Data.ID

	req = httptest.NewRequest(http.MethodGet, "/api/receipts/"+rID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestGetApprovalHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":1000,"reason":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses/"+expID+"/submit", bytes.NewBufferString(`{"approver_id":"`+empID+`"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)

	req = httptest.NewRequest(http.MethodGet, "/api/approvals?expense_id="+expID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestGetEmployeeStatsHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodGet, "/api/stats/employees/"+empID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestGetEmployeeStatsNotFoundHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/stats/employees/none", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestUpdateReceiptHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":5000,"reason":"出差"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/receipts", bytes.NewBufferString(`{"expense_id":"`+expID+`","filename":"a.jpg","amount":1000}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var rResp struct {
		Data model.Receipt `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &rResp)
	rID := rResp.Data.ID

	req = httptest.NewRequest(http.MethodPut, "/api/receipts/"+rID, bytes.NewBufferString(`{"expense_id":"`+expID+`","filename":"b.jpg","amount":2000}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestDeleteReceiptHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":5000,"reason":"出差"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/receipts", bytes.NewBufferString(`{"expense_id":"`+expID+`","filename":"a.jpg","amount":1000}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var rResp struct {
		Data model.Receipt `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &rResp)
	rID := rResp.Data.ID

	req = httptest.NewRequest(http.MethodDelete, "/api/receipts/"+rID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", w.Code)
	}
}

func TestUpdateExpenseTypeHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":50000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPut, "/api/expense-types/"+etID, bytes.NewBufferString(`{"name":"办公","max_amount":20000,"enabled":false}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestDeleteExpenseTypeHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":50000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodDelete, "/api/expense-types/"+etID, nil)
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", w.Code)
	}
}

func TestBatchDeleteHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":1000,"reason":"a"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var exp1Resp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &exp1Resp)

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":2000,"reason":"b"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var exp2Resp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &exp2Resp)

	body := `{"ids":["` + exp1Resp.Data.ID + `","` + exp2Resp.Data.ID + `"]}`
	req = httptest.NewRequest(http.MethodPost, "/api/expenses/batch-delete", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestServerRecoveryMiddleware(t *testing.T) {
	// Recovery middleware is already registered, just verify server works normally
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/employees", nil)
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestUpdateExpenseHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewBufferString(`{"name":"张三","dept":"技术","role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var empResp struct {
		Data model.Employee `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &empResp)
	empID := empResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expense-types", bytes.NewBufferString(`{"name":"差旅","max_amount":100000,"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var etResp struct {
		Data model.ExpenseType `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &etResp)
	etID := etResp.Data.ID

	req = httptest.NewRequest(http.MethodPost, "/api/expenses", bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":1000,"reason":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	var expResp struct {
		Data model.Expense `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &expResp)
	expID := expResp.Data.ID

	req = httptest.NewRequest(http.MethodPut, "/api/expenses/"+expID, bytes.NewBufferString(`{"employee_id":"`+empID+`","type_id":"`+etID+`","amount":2000,"reason":"updated"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}
