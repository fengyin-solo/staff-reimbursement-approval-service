package handler

import (
	"fmt"
	"net/http"

	"reimbursement/internal/model"
	"reimbursement/pkg/httpx"
)

func (s *Server) registerExpenseTypeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/expense-types", s.createExpenseType)
	mux.HandleFunc("GET /api/expense-types", s.listExpenseTypes)
	mux.HandleFunc("GET /api/expense-types/{id}", s.getExpenseType)
	mux.HandleFunc("PUT /api/expense-types/{id}", s.updateExpenseType)
	mux.HandleFunc("DELETE /api/expense-types/{id}", s.deleteExpenseType)
}

type createExpenseTypeRequest struct {
	Name      string `json:"name"`
	MaxAmount int64  `json:"max_amount"`
	Enabled   bool   `json:"enabled"`
}

func (s *Server) createExpenseType(w http.ResponseWriter, r *http.Request) {
	var req createExpenseTypeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	et, err := s.svc.CreateExpenseType(model.ExpenseType{Name: req.Name, MaxAmount: req.MaxAmount, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, et)
}

func (s *Server) listExpenseTypes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ExpenseTypeFilter{
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListExpenseTypes(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getExpenseType(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	et, err := s.svc.GetExpenseType(id)
	if err != nil {
		writeServiceError(w, fmt.Errorf("read expense type %q: %v", id, err))
		return
	}
	httpx.OK(w, et)
}

type updateExpenseTypeRequest struct {
	Name      string `json:"name"`
	MaxAmount int64  `json:"max_amount"`
	Enabled   bool   `json:"enabled"`
}

func (s *Server) updateExpenseType(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateExpenseTypeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	et, err := s.svc.UpdateExpenseType(id, model.ExpenseType{Name: req.Name, MaxAmount: req.MaxAmount, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, et)
}

func (s *Server) deleteExpenseType(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteExpenseType(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
