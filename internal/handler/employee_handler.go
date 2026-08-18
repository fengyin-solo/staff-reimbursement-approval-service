package handler

import (
	"fmt"
	"net/http"

	"reimbursement/internal/model"
	"reimbursement/pkg/httpx"
)

func (s *Server) registerEmployeeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/employees", s.createEmployee)
	mux.HandleFunc("GET /api/employees", s.listEmployees)
	mux.HandleFunc("GET /api/employees/{id}", s.getEmployee)
	mux.HandleFunc("PUT /api/employees/{id}", s.updateEmployee)
	mux.HandleFunc("DELETE /api/employees/{id}", s.deleteEmployee)
}

type createEmployeeRequest struct {
	Name string `json:"name"`
	Dept string `json:"dept"`
	Role string `json:"role"`
}

func (s *Server) createEmployee(w http.ResponseWriter, r *http.Request) {
	var req createEmployeeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateEmployee(model.Employee{Name: req.Name, Dept: req.Dept, Role: req.Role})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listEmployees(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EmployeeFilter{
		Dept:    r.URL.Query().Get("dept"),
		Role:    r.URL.Query().Get("role"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListEmployees(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEmployee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	e, err := s.svc.GetEmployee(id)
	if err != nil {
		writeServiceError(w, fmt.Errorf("read employee %q: %w", id, err))
		return
	}
	httpx.OK(w, e)
}

type updateEmployeeRequest struct {
	Name string `json:"name"`
	Dept string `json:"dept"`
	Role string `json:"role"`
}

func (s *Server) updateEmployee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateEmployeeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateEmployee(id, model.Employee{Name: req.Name, Dept: req.Dept, Role: req.Role})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteEmployee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteEmployee(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
