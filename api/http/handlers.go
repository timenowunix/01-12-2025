package http

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
	"wm-01-12/api/dto"
	"wm-01-12/internal/service"
)

type Handlers struct {
	svc *service.Service
	log *zap.SugaredLogger
}

func NewHandlers(svc *service.Service, log *zap.SugaredLogger) *Handlers {
	return &Handlers{svc: svc, log: log}
}

// CreateLinks - создать ссылки
func (h *Handlers) CreateLinks(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateLinksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// создаём task
	taskID, err := h.svc.CreateTask(r.Context(), req.Links)
	if err != nil {
		h.log.Errorw("failed to create task", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// формируем ответ: unknown пока runner не закончит
	links := make(map[string]string, len(req.Links))
	for _, url := range req.Links {
		links[url] = "unknown"
	}

	resp := dto.CreateLinksResponse{
		Links:    links,
		LinksNum: taskID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// LinksReport - получить отчет по ссылкам
func (h *Handlers) LinksReport(w http.ResponseWriter, r *http.Request) {
	var req dto.ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	pdfBytes, err := h.svc.BuildReport(r.Context(), req.LinksList)
	if err != nil {
		h.log.Errorw("failed to build report", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Write(pdfBytes)
}
