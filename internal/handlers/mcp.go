package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"health-balance/internal/models"
	"health-balance/internal/services"
	"health-balance/internal/utils"
)

const mcpInstructions = `Health Balance holds the user's daily health values (collected from Apple Health) and a weekly Biological Reserve Score built from them. It is read-only.

Dates are YYYY-MM-DD in the user's time zone. Weeks run Monday to Sunday and are named by their Sunday (week_end); a week is scored once its Sunday has passed, and its score can still change until every day of it has synced.

The score moves toward a target set by the week's metrics and is pulled down each week by an aging tax. Each metric adds points toward the target: markers (slow-moving health markers, carried forward or faded when not measured) and behaviours (habits, scored on a 4-week average).

Daily metrics and their units:
- vo2_max: VO2 max, ml/kg/min
- rhr: resting heart rate, bpm
- hrv_sdnn: heart rate variability (SDNN), ms
- cardio_recovery: heart rate drop one minute after exercise, bpm
- bp_sys, bp_dia: blood pressure, mmHg
- weight_kg: body weight, kg
- waist_cm: waist circumference, cm
- steps: steps
- exercise_min: exercise minutes
- working_sets: strength training working sets
- mindful_sessions, mindful_min: mindfulness sessions and minutes
- sleep_hours: hours asleep in the night's main sleep, dated by the morning it ended
- sleep_bedtime: when that sleep started, in minutes after 18:00 the evening before
- sleep_awake_min, sleep_awakenings: awake minutes and interruptions inside that sleep
- energy_in_kcal, protein_g, carbs_g, fat_g, fiber_g, water_ml: food and drink logged
- active_kcal, resting_kcal: energy burned

A day without a value for a metric has no row for it: nothing was recorded, which is not the same as zero.`

// maxMCPDays is the longest range get_daily_metrics returns at once.
const maxMCPDays = 366

// mcpHandler serves the read-only Model Context Protocol server.
func (h *Handler) mcpHandler() http.Handler {
	server := h.newMCPServer(time.Now)
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		// The check refuses requests that reach a loopback address under
		// another host name, which is how a tunnel or proxy on the same
		// machine connects. The app is only reachable through Access instead.
		DisableLocalhostProtection: true,
		MaxRequestBodyBytes:        64 << 10,
	})
}

type dailyArgs struct {
	From    string   `json:"from" jsonschema:"first date, YYYY-MM-DD, inclusive"`
	To      string   `json:"to" jsonschema:"last date, YYYY-MM-DD, inclusive; at most 366 days after from"`
	Metrics []string `json:"metrics,omitempty" jsonschema:"metric names to return, e.g. sleep_hours; leave out for all"`
}

type weekArgs struct {
	Date string `json:"date" jsonschema:"any date in the week, YYYY-MM-DD"`
}

type dailyList struct {
	Values []models.DailyMetric `json:"values"`
}

type scoreList struct {
	Weeks []scoreSummary `json:"weeks"`
}

type insightOut struct {
	WeekEnd   string    `json:"week_end"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	Markdown  string    `json:"markdown"`
}

func (h *Handler) newMCPServer(now func() time.Time) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "health-balance", Version: "1"}, &mcp.ServerOptions{
		Instructions: mcpInstructions,
	})
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}

	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_dashboard",
		Title: "Get dashboard",
		Description: "The latest completed week's score with its per-metric breakdown, the days of that week no sync has reached yet (its score may still change), " +
			"when data last arrived and the newest day it covers, and average daily nutrition over the last full days.",
		Annotations: readOnly,
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, dashboardResponse, error) {
		res, err := h.dashboard(now())
		return nil, res, mcpError("dashboard", err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_scores",
		Title:       "List weekly scores",
		Description: "Every scored week, newest first: its score, the change from the week before, the target it moves toward and the aging tax.",
		Annotations: readOnly,
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, scoreList, error) {
		scores, err := h.scores()
		if err != nil {
			return nil, scoreList{}, err
		}
		return nil, scoreList{Weeks: summarise(scores)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_week",
		Title: "Get week",
		Description: "One week's score with each metric's value, reference, status and points. " +
			"Give any date in the week; the current week has no score until its Sunday has passed.",
		Annotations: readOnly,
	}, func(_ context.Context, _ *mcp.CallToolRequest, in weekArgs) (*mcp.CallToolResult, models.WeeklyScore, error) {
		day, err := time.ParseInLocation(time.DateOnly, in.Date, time.Local)
		if err != nil {
			return nil, models.WeeklyScore{}, errors.New("date must be YYYY-MM-DD")
		}
		_, sunday := utils.CurrentWeek(day)
		end := sunday.Format(time.DateOnly)
		scores, err := h.scores()
		if err != nil {
			return nil, models.WeeklyScore{}, err
		}
		for _, s := range scores {
			if s.WeekEnd == end {
				return nil, s, nil
			}
		}
		return nil, models.WeeklyScore{}, fmt.Errorf("no score for the week ending %s", end)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_score_drivers",
		Title: "Get score drivers",
		Description: "Every week's score with the points each metric added, oldest first, to see which metrics moved the score over time. " +
			"metrics is the latest week's breakdown and gives the order of each week's points; aging is that week's aging tax in the same points.",
		Annotations: readOnly,
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, driversResponse, error) {
		scores, err := h.scores()
		if err != nil {
			return nil, driversResponse{}, err
		}
		return nil, drivers(scores), nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_daily_metrics",
		Title: "Get daily metrics",
		Description: "Daily values dated in a range, oldest first, optionally only for some metrics (see the server instructions for names and units). " +
			"Each value has the number of samples it was built from and its source.",
		Annotations: readOnly,
	}, func(_ context.Context, _ *mcp.CallToolRequest, in dailyArgs) (*mcp.CallToolResult, dailyList, error) {
		from, errF := time.Parse(time.DateOnly, in.From)
		to, errT := time.Parse(time.DateOnly, in.To)
		if errF != nil || errT != nil || to.Before(from) {
			return nil, dailyList{}, errors.New("from and to must be YYYY-MM-DD, from <= to")
		}
		if to.Sub(from) > maxMCPDays*24*time.Hour {
			return nil, dailyList{}, fmt.Errorf("the range can be at most %d days; split it into several calls", maxMCPDays)
		}
		rows, err := h.db.GetDailyMetrics(in.From, in.To, in.Metrics...)
		if err != nil {
			return nil, dailyList{}, mcpError("daily metrics", err)
		}
		if rows == nil {
			rows = []models.DailyMetric{}
		}
		return nil, dailyList{Values: rows}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_insight",
		Title:       "Get insight",
		Description: "The latest written summary of a completed week (Markdown), with the week it covers and the model that wrote it.",
		Annotations: readOnly,
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, insightOut, error) {
		in, err := h.db.GetLatestInsight()
		if err != nil {
			return nil, insightOut{}, mcpError("insight", err)
		}
		if in == nil {
			return nil, insightOut{}, errors.New("no insight has been written yet")
		}
		return nil, insightOut{in.WeekEnd, in.Model, in.CreatedAt, in.Markdown}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_profile",
		Title:       "Get profile",
		Description: "The user's birth date, sex and height in cm, which the score's references depend on. Empty until set in Settings.",
		Annotations: readOnly,
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, models.UserProfile, error) {
		p, err := h.db.GetUserProfile()
		if err != nil || p == nil {
			return nil, models.UserProfile{}, mcpError("profile", err)
		}
		return nil, *p, nil
	})
	return server
}

// scores is every week's score, oldest first, with errors ready for the model.
func (h *Handler) scores() ([]models.WeeklyScore, error) {
	scores, err := services.GetWeeklyScores(h.db)
	if errors.Is(err, services.ErrProfileRequired) {
		return nil, errors.New("there is no score yet: the user must " + msgProfileRequired)
	}
	return scores, mcpError("scores", err)
}

// mcpError logs an internal error and hides its details from the model.
func mcpError(what string, err error) error {
	if err == nil {
		return nil
	}
	log.Printf("mcp %s: %v", what, err)
	return errors.New("internal error")
}
