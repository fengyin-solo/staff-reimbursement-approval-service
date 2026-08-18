package handler

import (
	"net/http"
	"strconv"

	"reimbursement/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats", s.getStats)
	mux.HandleFunc("GET /api/stats/employees/{id}", s.getEmployeeStats)
	mux.HandleFunc("GET /api/stats/monthly", s.getMonthlyReport)
	mux.HandleFunc("GET /api/expenses/{id}/timeline", s.getExpenseTimeline)
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.GetStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) getEmployeeStats(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	stats, err := s.svc.GetEmployeeStats(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) getMonthlyReport(w http.ResponseWriter, r *http.Request) {
	yearStr := r.URL.Query().Get("year")
	if yearStr == "" {
		httpx.BadRequest(w, "year 参数不能为空")
		return
	}
	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 {
		httpx.BadRequest(w, "year 参数不合法")
		return
	}
	report, err := s.svc.GetMonthlyReport(year)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, report)
}

func (s *Server) getExpenseTimeline(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	list, err := s.svc.GetExpenseTimeline(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, list)
}
