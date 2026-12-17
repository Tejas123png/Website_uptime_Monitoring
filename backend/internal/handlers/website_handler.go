package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"uptime-monitor/internal/database"
	"uptime-monitor/internal/monitor"
)

type WebsiteHandler struct {
	pool       *pgxpool.Pool
	httpClient *http.Client
}

func NewWebsiteHandler(pool *pgxpool.Pool, httpClient *http.Client) *WebsiteHandler {
	return &WebsiteHandler{
		pool:       pool,
		httpClient: httpClient,
	}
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
		slog.Error("CreateWebsite database error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create website")
		return
	}

	writeJSON(w, http.StatusCreated, website)
}

func (h *WebsiteHandler) GetWebsites(w http.ResponseWriter, r *http.Request) {
	websites, err := database.GetWebsitesWithLatestStatus(r.Context(), h.pool)
	if err != nil {
		slog.Error("GetWebsites database error", "error", err)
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
		slog.Error("GetWebsiteByID database error", "website_id", id, "error", err)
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
		slog.Error("DeleteWebsite database error", "website_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete website")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "website deleted",
	})
}

func (h *WebsiteHandler) RunMonitor(w http.ResponseWriter, r *http.Request) {
	results, err := monitor.CheckAllWebsites(r.Context(), h.pool, h.httpClient, 5)
	if err != nil {
		slog.Error("RunMonitor error", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to run monitoring checks")
		return
	}

	upCount := 0
	downCount := 0
	for _, res := range results {
		if res.Status == monitor.StatusUP {
			upCount++
		} else {
			downCount++
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total":   len(results),
		"up":      upCount,
		"down":    downCount,
		"results": results,
	})
}

func (h *WebsiteHandler) GetWebsiteResults(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid website ID")
		return
	}

	hours, err := parseHoursQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid hours query parameter")
		return
	}

	if _, err := database.GetWebsiteByID(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			writeError(w, http.StatusNotFound, "website not found")
			return
		}
		slog.Error("GetWebsiteResults lookup error", "website_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch website")
		return
	}

	results, err := database.GetMonitoringResultsByWebsiteIDFiltered(r.Context(), h.pool, id, hours)
	if err != nil {
		slog.Error("GetWebsiteResults database error", "website_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch monitoring results")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"website_id": id,
		"count":      len(results),
		"results":    results,
	})
}

func (h *WebsiteHandler) GetWebsiteStats(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid website ID")
		return
	}

	hours, err := parseHoursQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid hours query parameter")
		return
	}

	if _, err := database.GetWebsiteByID(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			writeError(w, http.StatusNotFound, "website not found")
			return
		}
		slog.Error("GetWebsiteStats lookup error", "website_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch website")
		return
	}

	stats, err := database.GetWebsiteStats(r.Context(), h.pool, id, hours)
	if err != nil {
		slog.Error("GetWebsiteStats database error", "website_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch website statistics")
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

func parseHoursQuery(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("hours"))
	if raw == "" {
		return 0, nil
	}
	hours, err := strconv.Atoi(raw)
	if err != nil || hours < 0 {
		return 0, errors.New("invalid hours")
	}
	return hours, nil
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
		slog.Error("failed to encode JSON response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
