package handler

import (
	"fmt"
	"net/http"

	"reimbursement/internal/model"
	"reimbursement/pkg/httpx"
)

func (s *Server) registerApprovalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/approvals", s.listApprovals)
	mux.HandleFunc("GET /api/approvals/{id}", s.getApproval)
}

func (s *Server) listApprovals(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ApprovalFilter{
		ExpenseID: r.URL.Query().Get("expense_id"),
	}
	items, total, err := s.svc.ListApprovals(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getApproval(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetApproval(id)
	if err != nil {
		writeServiceError(w, fmt.Errorf("read approval %q: %v", id, err))
		return
	}
	httpx.OK(w, a)
}
