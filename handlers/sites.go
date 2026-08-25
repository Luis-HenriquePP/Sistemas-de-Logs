package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"sistemas-de-logs/models"
	"sistemas-de-logs/repository"
)

type SiteHandler struct {
	Repository *repository.SiteRepository
}

func NewSiteHandler(repo *repository.SiteRepository) *SiteHandler {
	return &SiteHandler{
		Repository: repo,
	}
}

func (h *SiteHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var site models.Site

	err := json.NewDecoder(r.Body).Decode(&site)

	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	site.Name = strings.TrimSpace(site.Name)
	site.URL = strings.TrimSpace(site.URL)

	if site.Name == "" || site.URL == "" {
		http.Error(w, "Nome e URL são obrigatórios", http.StatusBadRequest)
		return
	}

	err = h.Repository.Create(&site)

	if err != nil {
		http.Error(w, "Erro ao cadastrar site", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(site)
}

func (h *SiteHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	sites, err := h.Repository.FindAll()

	if err != nil {
		http.Error(w, "Erro ao buscar sites", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(sites)
}

func (h *SiteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	err = h.Repository.Delete(id)

	if err != nil {
		http.Error(w, "Erro ao excluir site", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
func (h *SiteHandler) Reset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	err := h.Repository.Reset()

	if err != nil {
		http.Error(w, "Erro ao zerar banco", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
