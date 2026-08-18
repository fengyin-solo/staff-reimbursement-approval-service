package handler

import (
	"fmt"
	"net/http"

	"reimbursement/internal/model"
	"reimbursement/pkg/httpx"
)

func (s *Server) registerExpenseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/expenses", s.createExpense)
	mux.HandleFunc("GET /api/expenses", s.listExpenses)
	mux.HandleFunc("GET /api/expenses/{id}", s.getExpense)
	mux.HandleFunc("PUT /api/expenses/{id}", s.updateExpense)
	mux.HandleFunc("DELETE /api/expenses/{id}", s.deleteExpense)
	mux.HandleFunc("POST /api/expenses/{id}/submit", s.submitExpense)
	mux.HandleFunc("POST /api/expenses/{id}/approve", s.approveExpense)
	mux.HandleFunc("POST /api/expenses/{id}/reject", s.rejectExpense)
	mux.HandleFunc("POST /api/expenses/{id}/pay", s.payExpense)
	mux.HandleFunc("POST /api/expenses/batch-submit", s.batchSubmitExpenses)
	mux.HandleFunc("POST /api/expenses/batch-delete", s.batchDeleteExpenses)
}

type createExpenseRequest struct {
	EmployeeID string `json:"employee_id"`
	TypeID     string `json:"type_id"`
	Amount     int64  `json:"amount"`
	Reason     string `json:"reason"`
}

func (s *Server) createExpense(w http.ResponseWriter, r *http.Request) {
	var req createExpenseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exp, err := s.svc.CreateExpense(model.Expense{EmployeeID: req.EmployeeID, TypeID: req.TypeID, Amount: req.Amount, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, exp)
}

func (s *Server) listExpenses(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ExpenseFilter{
		Status:     r.URL.Query().Get("status"),
		EmployeeID: r.URL.Query().Get("employee_id"),
		TypeID:     r.URL.Query().Get("type_id"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListExpenses(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	exp, err := s.svc.GetExpense(id)
	if err != nil {
		writeServiceError(w, fmt.Errorf("read expense %q: %v", id, err))
		return
	}
	httpx.OK(w, exp)
}

type updateExpenseRequest struct {
	EmployeeID string `json:"employee_id"`
	TypeID     string `json:"type_id"`
	Amount     int64  `json:"amount"`
	Reason     string `json:"reason"`
}

func (s *Server) updateExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateExpenseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exp, err := s.svc.UpdateExpense(id, model.Expense{EmployeeID: req.EmployeeID, TypeID: req.TypeID, Amount: req.Amount, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, exp)
}

func (s *Server) deleteExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteExpense(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionRequest struct {
	ApproverID string `json:"approver_id"`
	Comment    string `json:"comment"`
}

func (s *Server) submitExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exp, err := s.svc.SubmitExpense(id, req.ApproverID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, exp)
}

func (s *Server) approveExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exp, err := s.svc.ApproveExpense(id, req.ApproverID, req.Comment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, exp)
}

func (s *Server) rejectExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exp, err := s.svc.RejectExpense(id, req.ApproverID, req.Comment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, exp)
}

func (s *Server) payExpense(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exp, err := s.svc.PayExpense(id, req.ApproverID, req.Comment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, exp)
}

type batchIDsRequest struct {
	IDs        []string `json:"ids"`
	ApproverID string   `json:"approver_id"`
}

func (s *Server) batchSubmitExpenses(w http.ResponseWriter, r *http.Request) {
	var req batchIDsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchSubmitExpense(req.IDs, req.ApproverID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"count": count})
}

func (s *Server) batchDeleteExpenses(w http.ResponseWriter, r *http.Request) {
	var req batchIDsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchDeleteExpense(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"count": count})
}
