package database

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"health-balance/internal/models"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return db
}

func stripUpdated(ms []models.DailyMetric) []models.DailyMetric {
	out := make([]models.DailyMetric, len(ms))
	for i, m := range ms {
		m.UpdatedAt = time.Time{}
		out[i] = m
	}
	return out
}

func TestSaveIngestIsIdempotent(t *testing.T) {
	db := openTestDB(t)
	values := []models.DailyMetric{
		{Date: "2026-11-24", Metric: "rhr", Value: 56, Samples: 1, Source: "watch"},
		{Date: "2026-11-25", Metric: "rhr", Value: 55, Samples: 1, Source: "watch"},
		{Date: "2026-11-25", Metric: "steps", Value: 7400, Samples: 2, Source: "watch"},
	}
	run := models.IngestRun{Kind: models.IngestKindShortcut, Rows: 10, Accepted: 3, FromDate: "2026-11-24", ToDate: "2026-11-25"}

	if _, err := db.SaveIngest(run, values, nil); err != nil {
		t.Fatalf("first save: %v", err)
	}
	first, err := db.GetDailyMetrics("2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SaveIngest(run, values, nil); err != nil {
		t.Fatalf("second save: %v", err)
	}
	second, err := db.GetDailyMetrics("2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stripUpdated(first), stripUpdated(second)) || len(second) != 3 {
		t.Errorf("re-sending changed the rows:\n%v\n%v", first, second)
	}
}

func TestSaveIngestOverwritesOnlyGivenValues(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.SaveIngest(models.IngestRun{Kind: models.IngestKindShortcut}, []models.DailyMetric{
		{Date: "2026-11-25", Metric: "rhr", Value: 58, Samples: 1, Source: "watch"},
		{Date: "2026-11-25", Metric: "vo2_max", Value: 46.1, Samples: 1, Source: "watch"},
	}, nil); err != nil {
		t.Fatal(err)
	}
	// A later run replaces today's provisional RHR and has no VO2 reading.
	if _, err := db.SaveIngest(models.IngestRun{Kind: models.IngestKindShortcut}, []models.DailyMetric{
		{Date: "2026-11-25", Metric: "rhr", Value: 55, Samples: 1, Source: "watch"},
	}, nil); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetDailyMetrics("2026-11-25", "2026-11-25")
	if err != nil {
		t.Fatal(err)
	}
	want := []models.DailyMetric{
		{Date: "2026-11-25", Metric: "rhr", Value: 55, Samples: 1, Source: "watch"},
		{Date: "2026-11-25", Metric: "vo2_max", Value: 46.1, Samples: 1, Source: "watch"},
	}
	if !reflect.DeepEqual(stripUpdated(got), want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGetDailyMetricsFilters(t *testing.T) {
	db := openTestDB(t)
	var values []models.DailyMetric
	for _, d := range []string{"2026-11-20", "2026-11-21", "2026-11-22"} {
		values = append(values,
			models.DailyMetric{Date: d, Metric: "rhr", Value: 55},
			models.DailyMetric{Date: d, Metric: "steps", Value: 9000},
			models.DailyMetric{Date: d, Metric: "hrv_sdnn", Value: 45},
		)
	}
	if _, err := db.SaveIngest(models.IngestRun{Kind: models.IngestKindBackfill}, values, nil); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetDailyMetrics("2026-11-21", "2026-11-22", "rhr", "steps")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, m := range got {
		keys = append(keys, m.Date+" "+m.Metric)
		if m.UpdatedAt.IsZero() {
			t.Errorf("%s %s: updated_at not set", m.Date, m.Metric)
		}
	}
	want := []string{"2026-11-21 rhr", "2026-11-21 steps", "2026-11-22 rhr", "2026-11-22 steps"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("got %v, want %v", keys, want)
	}
}

func TestGetLatestDataDate(t *testing.T) {
	db := openTestDB(t)
	if d, err := db.GetLatestDataDate(); err != nil || d != "" {
		t.Fatalf("empty db: got %q, %v", d, err)
	}
	values := []models.DailyMetric{
		{Date: "2026-11-22", Metric: "steps", Value: 9000},
		{Date: "2026-11-20", Metric: "rhr", Value: 52},
	}
	if _, err := db.SaveIngest(models.IngestRun{Kind: models.IngestKindBackfill}, values, nil); err != nil {
		t.Fatal(err)
	}
	if d, err := db.GetLatestDataDate(); err != nil || d != "2026-11-22" {
		t.Errorf("got %q, %v, want 2026-11-22", d, err)
	}
}

func TestSaveIngestRecordsRun(t *testing.T) {
	db := openTestDB(t)
	t0 := time.Date(2026, 11, 24, 6, 30, 0, 0, time.UTC)
	run := models.IngestRun{Kind: models.IngestKindShortcut, ReceivedAt: t0, Rows: 5, Accepted: 4, Rejected: 1, FromDate: "2026-11-17", ToDate: "2026-11-23"}
	id, err := db.SaveIngest(run, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	var got models.IngestRun
	var receivedAt string
	err = db.QueryRow(`SELECT id, received_at, kind, rows, accepted, rejected, from_date, to_date FROM ingest_runs`).
		Scan(&got.Id, &receivedAt, &got.Kind, &got.Rows, &got.Accepted, &got.Rejected, &got.FromDate, &got.ToDate)
	if err != nil {
		t.Fatal(err)
	}
	if got.ReceivedAt, err = time.Parse(timeLayout, receivedAt); err != nil {
		t.Fatal(err)
	}
	run.Id = id
	if got != run {
		t.Errorf("got %+v, want %+v", got, run)
	}
}

func TestInsights(t *testing.T) {
	db := openTestDB(t)
	if in, err := db.GetLatestInsight(); err != nil || in != nil {
		t.Fatalf("empty db: got %v, %v", in, err)
	}
	for _, in := range []models.Insight{
		{WeekEnd: "2026-11-14", Model: "m", Markdown: "old"},
		{WeekEnd: "2026-11-21", Model: "m", Markdown: "first"},
		{WeekEnd: "2026-11-21", Model: "m2", Markdown: "regenerated"},
	} {
		if err := db.SaveInsight(in); err != nil {
			t.Fatal(err)
		}
	}
	in, err := db.GetLatestInsight()
	if err != nil {
		t.Fatal(err)
	}
	if in.WeekEnd != "2026-11-21" || in.Markdown != "regenerated" || in.Model != "m2" || in.CreatedAt.IsZero() {
		t.Errorf("got %+v", in)
	}
}

func TestGetLastSync(t *testing.T) {
	db := openTestDB(t)
	if last, err := db.GetLastSync(); err != nil || !last.IsZero() {
		t.Fatalf("empty db: got %v, %v", last, err)
	}
	synced := time.Date(2026, 11, 24, 6, 30, 0, 0, time.UTC)
	for _, run := range []models.IngestRun{
		{Kind: models.IngestKindShortcut, ReceivedAt: synced.Add(-24 * time.Hour)},
		{Kind: models.IngestKindShortcut, ReceivedAt: synced},
		{Kind: models.IngestKindBackfill, ReceivedAt: synced.Add(time.Hour)},
	} {
		if _, err := db.SaveIngest(run, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if last, err := db.GetLastSync(); err != nil || !last.Equal(synced) {
		t.Errorf("got %v, %v, want the newest Shortcut run %v", last, err, synced)
	}
}
