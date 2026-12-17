package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"health-balance/internal/ingest"
	"health-balance/internal/middleware"
	"health-balance/internal/models"
)

// tunnelTransport sends a public Host, as cloudflared does when it connects
// to the app.
type tunnelTransport struct{}

func (tunnelTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Host = "health.example.com"
	return http.DefaultTransport.RoundTrip(r)
}

// mcpSession connects to h's routes behind the same middleware as the server.
func mcpSession(t *testing.T, h *Handler) *mcp.ClientSession {
	t.Helper()
	mux := http.NewServeMux()
	h.Routes(mux)
	srv := httptest.NewServer(middleware.CrossOrigin(mux))
	t.Cleanup(srv.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   srv.URL + "/mcp",
		HTTPClient: &http.Client{Transport: tunnelTransport{}},
		MaxRetries: -1,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// call runs a tool and decodes its structured result into out. It returns the
// error text when the tool reports an error.
func call(t *testing.T, cs *mcp.ClientSession, name string, args any, out any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		var msgs []string
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				msgs = append(msgs, tc.Text)
			}
		}
		return strings.Join(msgs, " ")
	}
	if out != nil {
		b, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%s: decode %s: %v", name, b, err)
		}
	}
	return ""
}

func TestMCPToolsAreReadOnly(t *testing.T) {
	cs := mcpSession(t, realHandler(t, nil, nil))
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not marked read-only", tool.Name)
		}
	}
	slices.Sort(names)
	want := []string{"get_daily_metrics", "get_dashboard", "get_insight", "get_profile", "get_score_drivers", "get_week", "list_scores"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("tools %v, want %v", names, want)
	}
}

func TestMCPScores(t *testing.T) {
	cs := mcpSession(t, realHandler(t, profile, []models.DailyMetric{{Date: "2024-03-01", Metric: ingest.MetricVO2Max, Value: 50}}))

	var dash dashboardResponse
	if msg := call(t, cs, "get_dashboard", nil, &dash); msg != "" {
		t.Fatal(msg)
	}
	if !dash.ProfileComplete || dash.Score == nil || dash.Score.WeekEnd != dash.Week.End {
		t.Fatalf("dashboard %+v", dash)
	}

	var list scoreList
	if msg := call(t, cs, "list_scores", nil, &list); msg != "" {
		t.Fatal(msg)
	}
	if len(list.Weeks) < 100 || list.Weeks[0].WeekEnd != dash.Week.End {
		t.Errorf("scores: %d weeks, first %+v", len(list.Weeks), list.Weeks[0])
	}

	// Any day of the week finds the week ending on its Sunday.
	var week models.WeeklyScore
	if msg := call(t, cs, "get_week", weekArgs{Date: "2024-02-27"}, &week); msg != "" {
		t.Fatal(msg)
	}
	if week.WeekEnd != "2024-03-03" || len(week.Metrics) != 11 {
		t.Errorf("week %s with %d metrics", week.WeekEnd, len(week.Metrics))
	}
	if msg := call(t, cs, "get_week", weekArgs{Date: "2023-01-04"}, nil); !strings.Contains(msg, "no score for the week ending 2023-01-08") {
		t.Errorf("week before the data: %q", msg)
	}
	if msg := call(t, cs, "get_week", weekArgs{Date: "nope"}, nil); !strings.Contains(msg, "YYYY-MM-DD") {
		t.Errorf("bad date: %q", msg)
	}

	var dr driversResponse
	if msg := call(t, cs, "get_score_drivers", nil, &dr); msg != "" {
		t.Fatal(msg)
	}
	if len(dr.Metrics) != 11 || len(dr.Weeks) != len(list.Weeks) {
		t.Errorf("drivers: %d metrics, %d weeks", len(dr.Metrics), len(dr.Weeks))
	}
}

func TestMCPScoresNeedProfile(t *testing.T) {
	cs := mcpSession(t, realHandler(t, nil, nil))
	for _, tool := range []string{"list_scores", "get_score_drivers"} {
		if msg := call(t, cs, tool, nil, nil); !strings.Contains(msg, msgProfileRequired) {
			t.Errorf("%s: %q", tool, msg)
		}
	}
	var dash dashboardResponse
	if msg := call(t, cs, "get_dashboard", nil, &dash); msg != "" || dash.ProfileComplete {
		t.Errorf("dashboard: %q %+v", msg, dash)
	}
	var p models.UserProfile
	if msg := call(t, cs, "get_profile", nil, &p); msg != "" || p != (models.UserProfile{}) {
		t.Errorf("profile: %q %+v", msg, p)
	}
}

func TestMCPDailyMetrics(t *testing.T) {
	cs := mcpSession(t, realHandler(t, profile, []models.DailyMetric{
		{Date: "2026-11-20", Metric: "rhr", Value: 53},
		{Date: "2026-11-20", Metric: "steps", Value: 9000},
		{Date: "2026-11-21", Metric: "rhr", Value: 51},
	}))

	var got dailyList
	if msg := call(t, cs, "get_daily_metrics", dailyArgs{From: "2026-11-20", To: "2026-11-21", Metrics: []string{"rhr"}}, &got); msg != "" {
		t.Fatal(msg)
	}
	if len(got.Values) != 2 || got.Values[0].Value != 53 || got.Values[1].Value != 51 {
		t.Errorf("values %+v", got.Values)
	}

	if msg := call(t, cs, "get_daily_metrics", dailyArgs{From: "2026-01-01", To: "2026-01-31"}, &got); msg != "" || len(got.Values) != 0 {
		t.Errorf("empty range: %q %+v", msg, got)
	}
	if msg := call(t, cs, "get_daily_metrics", dailyArgs{From: "2026-11-21", To: "2026-11-20"}, nil); !strings.Contains(msg, "from <= to") {
		t.Errorf("reversed range: %q", msg)
	}
	if msg := call(t, cs, "get_daily_metrics", dailyArgs{From: "2025-01-01", To: "2026-11-20"}, nil); !strings.Contains(msg, "at most 366 days") {
		t.Errorf("long range: %q", msg)
	}

	var p models.UserProfile
	if msg := call(t, cs, "get_profile", nil, &p); msg != "" || p.HeightCm != 180 {
		t.Errorf("profile: %q %+v", msg, p)
	}
}

func TestMCPInsight(t *testing.T) {
	h := realHandler(t, nil, nil)
	cs := mcpSession(t, h)
	if msg := call(t, cs, "get_insight", nil, nil); !strings.Contains(msg, "no insight") {
		t.Errorf("before any insight: %q", msg)
	}
	if err := h.db.SaveInsight(models.Insight{WeekEnd: "2026-12-13", Model: "m", Markdown: "**Sleep** improved."}); err != nil {
		t.Fatal(err)
	}
	var in insightOut
	if msg := call(t, cs, "get_insight", nil, &in); msg != "" {
		t.Fatal(msg)
	}
	if in.WeekEnd != "2026-12-13" || in.Markdown != "**Sleep** improved." {
		t.Errorf("insight %+v", in)
	}
}
