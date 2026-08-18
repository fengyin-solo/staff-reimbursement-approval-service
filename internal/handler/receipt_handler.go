package handler

import (
	"fmt"
	"net/http"

	"reimbursement/internal/model"
	"reimbursement/pkg/httpx"
)

func (s *Server) registerReceiptRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/receipts", s.createReceipt)
	mux.HandleFunc("GET /api/receipts", s.listReceipts)
	mux.HandleFunc("GET /api/receipts/{id}", s.getReceipt)
	mux.HandleFunc("PUT /api/receipts/{id}", s.updateReceipt)
	mux.HandleFunc("DELETE /api/receipts/{id}", s.deleteReceipt)
}

type createReceiptRequest struct {
	ExpenseID string `json:"expense_id"`
	Filename  string `json:"filename"`
	Amount    int64  `json:"amount"`
}

func (s *Server) createReceipt(w http.ResponseWriter, r *http.Request) {
	var req createReceiptRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	receipt, err := s.svc.CreateReceipt(model.Receipt{ExpenseID: req.ExpenseID, Filename: req.Filename, Amount: req.Amount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, receipt)
}

func (s *Server) listReceipts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ReceiptFilter{
		ExpenseID: r.URL.Query().Get("expense_id"),
	}
	items, total, err := s.svc.ListReceipts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getReceipt(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	receipt, err := s.svc.GetReceipt(id)
	if err != nil {
		writeServiceError(w, fmt.Errorf("read receipt %q: %v", id, err))
		return
	}
	httpx.OK(w, receipt)
}

type updateReceiptRequest struct {
	ExpenseID string `json:"expense_id"`
	Filename  string `json:"filename"`
	Amount    int64  `json:"amount"`
}

func (s *Server) updateReceipt(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateReceiptRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	receipt, err := s.svc.UpdateReceipt(id, model.Receipt{ExpenseID: req.ExpenseID, Filename: req.Filename, Amount: req.Amount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, receipt)
}

func (s *Server) deleteReceipt(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteReceipt(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
