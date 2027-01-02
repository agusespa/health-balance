// Package handlers is the JSON API under /api, used by the SvelteKit app and
// the n8n relay, and the read-only MCP server at /mcp.
package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"

	"health-balance/internal/database"
	"health-balance/internal/models"
	"health-balance/internal/services"
	"health-balance/internal/utils"
)

type Handler struct {
	db       database.Querier
	insights services.InsightWriter // nil when no insight writer is configured
}

func New(db database.Querier, insights services.InsightWriter) *Handler {
	return &Handler{db: db, insights: insights}
}

// Routes registers every API route on mux.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.HandleAppHealth)
	mux.HandleFunc("GET /api/dashboard", h.HandleDashboard)
	mux.HandleFunc("GET /api/scores", h.HandleScores)
	mux.HandleFunc("GET /api/drivers", h.HandleDrivers)
	mux.HandleFunc("GET /api/weeks/{date}", h.HandleWeek)
	mux.HandleFunc("GET /api/profile", h.HandleGetProfile)
	mux.HandleFunc("PUT /api/profile", h.HandlePutProfile)
	mux.HandleFunc("GET /api/insights", h.HandleInsights)
	mux.HandleFunc("POST /api/insights", h.HandleRegenerateInsight)
	mux.HandleFunc("POST /api/ingest/health", h.HandleIngestHealth)
	mux.Handle("/mcp", h.mcpHandler())
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, apiError{"not found"})
	})
}

// msgProfileRequired answers a request that needs the score before the profile is set.
const msgProfileRequired = "set your birth date, sex and height in Settings first"

type apiError struct {
	Error string `json:"error"`
}

func (h *Handler) HandleAppHealth(w http.ResponseWriter, r *http.Request) {
	if _, err := fmt.Fprint(w, "OK"); err != nil {
		log.Printf("Failed to write health check response: %v", err)
	}
}

type weekInfo struct {
	End string `json:"end"`
	// Pending lists the scored week's days that no sync has reached since they
	// ended, oldest first: until one does, the score may still change.
	Pending []string `json:"pending"`
}

// unsyncedDays lists the days from start to end on or after the date of the
// last sync. Each sync resends the last days whole, so only the days it didn't
// outlast can still gain data.
func unsyncedDays(last time.Time, start, end time.Time) []string {
	since := ""
	if !last.IsZero() {
		since = last.In(time.Local).Format(time.DateOnly)
	}
	days := []string{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if s := d.Format(time.DateOnly); s >= since {
			days = append(days, s)
		}
	}
	return days
}

type dashboardResponse struct {
	ProfileComplete bool                       `json:"profile_complete"`
	Week            weekInfo                   `json:"week"`
	LastSync        string                     `json:"last_sync"`
	Score           *models.WeeklyScore        `json:"score"`
	LatestData      string                     `json:"latest_data"`
	Nutrition       *services.NutritionSummary `json:"nutrition"`
}

// HandleDashboard returns the latest completed week's score with its
// per-metric breakdown and the days of it not yet synced, when data last
// arrived and the newest day it covers, and nutrition over the last full days
// (today is still being logged).
func (h *Handler) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	res, err := h.dashboard(time.Now())
	if err != nil {
		internalError(w, "dashboard", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) dashboard(now time.Time) (dashboardResponse, error) {
	lastStart, lastEnd := utils.LastWeek(now)
	res := dashboardResponse{Week: weekInfo{End: lastEnd.Format(time.DateOnly)}}

	latest, err := h.db.GetLatestDataDate()
	if err != nil {
		return res, fmt.Errorf("latest data: %w", err)
	}
	res.LatestData = latest

	last, err := h.db.GetLastSync()
	if err != nil {
		return res, fmt.Errorf("last sync: %w", err)
	}
	if !last.IsZero() {
		res.LastSync = last.Format(time.RFC3339)
	}
	res.Week.Pending = unsyncedDays(last, lastStart, lastEnd)

	nutrition, err := services.GetNutritionSummary(h.db, now.AddDate(0, 0, -1))
	if err != nil {
		return res, fmt.Errorf("nutrition: %w", err)
	}
	res.Nutrition = nutrition

	scores, err := services.GetWeeklyScores(h.db)
	switch {
	case errors.Is(err, services.ErrProfileRequired):
	case err != nil:
		return res, fmt.Errorf("scores: %w", err)
	default:
		res.ProfileComplete = true
		if len(scores) > 0 {
			res.Score = &scores[len(scores)-1]
		}
	}
	return res, nil
}

type scoreSummary struct {
	WeekEnd  string  `json:"week_end"`
	Score    float64 `json:"score"`
	Change   float64 `json:"change"`
	Target   float64 `json:"target"`
	AgingTax float64 `json:"aging_tax"`
}

// HandleScores lists every week's score, newest first, without the breakdown.
func (h *Handler) HandleScores(w http.ResponseWriter, r *http.Request) {
	scores, ok := h.weeklyScores(w)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, summarise(scores))
}

// summarise lists scores newest first, without the breakdown.
func summarise(scores []models.WeeklyScore) []scoreSummary {
	out := make([]scoreSummary, 0, len(scores))
	for i := len(scores) - 1; i >= 0; i-- {
		s := scores[i]
		out = append(out, scoreSummary{s.WeekEnd, s.Score, s.Change, s.Target, s.AgingTax})
	}
	return out
}

type driverWeek struct {
	WeekEnd string    `json:"week_end"`
	Score   float64   `json:"score"`
	Points  []float64 `json:"points"`
	// Aging is the week's aging tax in target points, to set against Points.
	Aging float64 `json:"aging"`
}

type driversResponse struct {
	Metrics []models.MetricScore `json:"metrics"`
	Weeks   []driverWeek         `json:"weeks"`
}

// HandleDrivers returns every week's score with each metric's points, oldest
// first. Metrics is the latest week's breakdown and fixes the order of each
// week's Points.
func (h *Handler) HandleDrivers(w http.ResponseWriter, r *http.Request) {
	scores, ok := h.weeklyScores(w)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, drivers(scores))
}

// drivers lists each week's metric points, oldest first, in the order of the
// latest week's breakdown.
func drivers(scores []models.WeeklyScore) driversResponse {
	res := driversResponse{Metrics: []models.MetricScore{}, Weeks: make([]driverWeek, 0, len(scores))}
	if len(scores) > 0 {
		res.Metrics = scores[len(scores)-1].Metrics
	}
	for _, s := range scores {
		byMetric := make(map[string]float64, len(s.Metrics))
		for _, m := range s.Metrics {
			byMetric[m.Metric] = m.Points
		}
		points := make([]float64, len(res.Metrics))
		for i, m := range res.Metrics {
			points[i] = byMetric[m.Metric]
		}
		res.Weeks = append(res.Weeks, driverWeek{s.WeekEnd, s.Score, points, services.AgingPoints(s.AgingTax)})
	}
	return res
}

// HandleWeek returns one week's score with its per-metric breakdown.
func (h *Handler) HandleWeek(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	if !validDate(date) {
		writeJSON(w, http.StatusBadRequest, apiError{"date must be YYYY-MM-DD"})
		return
	}
	scores, ok := h.weeklyScores(w)
	if !ok {
		return
	}
	week := findWeek(scores, date)
	if week == nil {
		writeJSON(w, http.StatusNotFound, apiError{"no score for that week"})
		return
	}
	writeJSON(w, http.StatusOK, week)
}

// findWeek returns the score of the week ending on end, or nil.
func findWeek(scores []models.WeeklyScore, end string) *models.WeeklyScore {
	for i := range scores {
		if scores[i].WeekEnd == end {
			return &scores[i]
		}
	}
	return nil
}

func (h *Handler) weeklyScores(w http.ResponseWriter) ([]models.WeeklyScore, bool) {
	scores, err := services.GetWeeklyScores(h.db)
	if errors.Is(err, services.ErrProfileRequired) {
		writeJSON(w, http.StatusConflict, apiError{msgProfileRequired})
		return nil, false
	}
	if err != nil {
		internalError(w, "scores", err)
		return nil, false
	}
	return scores, true
}

func (h *Handler) HandleGetProfile(w http.ResponseWriter, r *http.Request) {
	profile, err := h.db.GetUserProfile()
	if err != nil {
		internalError(w, "profile", err)
		return
	}
	if profile == nil {
		profile = &models.UserProfile{}
	}
	writeJSON(w, http.StatusOK, profile)
}

func (h *Handler) HandlePutProfile(w http.ResponseWriter, r *http.Request) {
	var p models.UserProfile
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{"invalid JSON body"})
		return
	}
	var problems []string
	if birth, err := time.Parse(time.DateOnly, p.BirthDate); err != nil || birth.After(time.Now()) {
		problems = append(problems, "birth date must be a past date (YYYY-MM-DD)")
	}
	if p.Sex != "male" && p.Sex != "female" {
		problems = append(problems, "sex must be male or female")
	}
	if p.HeightCm < 100 || p.HeightCm > 250 {
		problems = append(problems, "height must be between 100 and 250 cm")
	}
	if len(problems) > 0 {
		writeJSON(w, http.StatusBadRequest, apiError{strings.Join(problems, "; ")})
		return
	}
	if err := h.db.SaveUserProfile(p); err != nil {
		internalError(w, "save profile", err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type insightResponse struct {
	WeekEnd   string    `json:"week_end"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	HTML      string    `json:"html"`
}

// HandleInsights returns the latest cached insight as sanitised HTML, or null.
func (h *Handler) HandleInsights(w http.ResponseWriter, r *http.Request) {
	in, err := h.db.GetLatestInsight()
	if err != nil {
		internalError(w, "insight", err)
		return
	}
	if in == nil {
		writeJSON(w, http.StatusOK, nil)
		return
	}
	writeInsight(w, in)
}

// HandleRegenerateInsight writes a fresh insight for the latest completed
// week now. It can take a minute.
func (h *Handler) HandleRegenerateInsight(w http.ResponseWriter, r *http.Request) {
	in, err := services.GenerateInsight(r.Context(), h.db, h.insights)
	switch {
	case errors.Is(err, services.ErrInsightsDisabled):
		writeJSON(w, http.StatusServiceUnavailable, apiError{"insights are off: set CLAUDE_RUN_URL on the server"})
	case errors.Is(err, services.ErrProfileRequired):
		writeJSON(w, http.StatusConflict, apiError{msgProfileRequired})
	case err != nil:
		log.Printf("regenerate insight: %v", err)
		writeJSON(w, http.StatusBadGateway, apiError{"couldn't write insights right now; try again later"})
	default:
		writeInsight(w, in)
	}
}

func writeInsight(w http.ResponseWriter, in *models.Insight) {
	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(in.Markdown), &buf); err != nil {
		internalError(w, "render insight", err)
		return
	}
	writeJSON(w, http.StatusOK, insightResponse{
		WeekEnd:   in.WeekEnd,
		Model:     in.Model,
		CreatedAt: in.CreatedAt,
		HTML:      string(bluemonday.UGCPolicy().SanitizeBytes(buf.Bytes())),
	})
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func internalError(w http.ResponseWriter, what string, err error) {
	log.Printf("%s: %v", what, err)
	writeJSON(w, http.StatusInternalServerError, apiError{"internal error"})
}
