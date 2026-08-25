package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "strconv"
    "strings"

    "sistemas-de-logs/models"
    "sistemas-de-logs/repository"
)

type LogHandler struct { repo *repository.LogRepository }

func NewLogHandler(repo *repository.LogRepository) *LogHandler { return &LogHandler{repo: repo} }

func (h *LogHandler) Logs(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        items, err := h.repo.FindAll()
        if err != nil { http.Error(w, "could not fetch logs", 500); return }
        writeJSON(w, 200, items)
    case http.MethodPost:
        var request models.CreateLogRequest
        if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
            http.Error(w, "invalid JSON", 400); return
        }
        if request.Level == "" || request.Service == "" || request.Message == "" {
            http.Error(w, "level, service and message are required", 400); return
        }
        item, err := h.repo.Create(request)
        if err != nil { http.Error(w, "could not create log", 500); return }
        writeJSON(w, 201, item)
    default:
        http.Error(w, "method not allowed", 405)
    }
}

func (h *LogHandler) LogByID(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/logs/"))
    if err != nil || id <= 0 { http.Error(w, "invalid id", 400); return }

    switch r.Method {
    case http.MethodGet:
        item, err := h.repo.FindByID(id)
        if err != nil {
            if err == sql.ErrNoRows { http.Error(w, "log not found", 404); return }
            http.Error(w, "could not fetch log", 500); return
        }
        writeJSON(w, 200, item)
    case http.MethodDelete:
        if err := h.repo.Delete(id); err != nil {
            if err == sql.ErrNoRows { http.Error(w, "log not found", 404); return }
            http.Error(w, "could not delete log", 500); return
        }
        w.WriteHeader(204)
    default:
        http.Error(w, "method not allowed", 405)
    }
}

func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(data)
}
