package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"uptime-monitor/internal/database"
	"uptime-monitor/internal/monitor"
)

type WebsiteHandler struct {
	pool *pgxpool.Pool
}

func NewWebsiteHandler(pool *pgxpool.Pool) *WebsiteHandler {
	return &WebsiteHandler{pool: pool}
}

type createWebsiteRequest struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (h *WebsiteHandler) CreateWebsite(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req createWebsiteRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.URL = strings.TrimSpace(req.URL)

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if len(req.Name) > 100 {
		writeError(w, http.StatusBadRequest, "name must be 100 characters or fewer")
		return
	}
	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}
	if _, err := monitor.ValidateTargetURL(req.URL); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	website, err := database.CreateWebsite(r.Context(), h.pool, req.Name, req.URL)
	if err != nil {
		log.Printf("CreateWebsite error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create website")
		return
	}

	writeJSON(w, http.StatusCreated, website)
}

func (h *WebsiteHandler) GetWebsites(w http.ResponseWriter, r *http.Request) {
	websites, err := database.GetWebsites(r.Context(), h.pool)
	if err != nil {
		log.Printf("GetWebsites error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch websites")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"websites": websites,
		"count":    len(websites),
	})
}

func (h *WebsiteHandler) GetWebsiteByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid website ID")
		return
	}

	website, err := database.GetWebsiteByID(r.Context(), h.pool, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			writeError(w, http.StatusNotFound, "website not found")
			return
		}
		log.Printf("GetWebsiteByID error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch website")
		return
	}

	writeJSON(w, http.StatusOK, website)
}

func (h *WebsiteHandler) DeleteWebsite(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid website ID")
		return
	}

	if err := database.DeleteWebsite(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			writeError(w, http.StatusNotFound, "website not found")
			return
		}
		log.Printf("DeleteWebsite error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to delete website")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "website deleted",
	})
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
