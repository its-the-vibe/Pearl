package web

import (
	"strings"
	"testing"
	"time"

	bq "github.com/its-the-vibe/pearl/internal/bigquery"
)

func TestBuildHeatmapData_Empty(t *testing.T) {
	data := buildHeatmapData(nil)

	if len(data.Weeks) != 53 {
		t.Errorf("expected 53 weeks, got %d", len(data.Weeks))
	}
	for w, week := range data.Weeks {
		if len(week) != 7 {
			t.Errorf("week %d: expected 7 days, got %d", w, len(week))
		}
	}
	if data.TotalJourneys != 0 {
		t.Errorf("expected 0 total journeys, got %d", data.TotalJourneys)
	}
	if data.ActiveDays != 0 {
		t.Errorf("expected 0 active days, got %d", data.ActiveDays)
	}
	if data.BusiestDay != "–" {
		t.Errorf("expected '–' busiest day, got %q", data.BusiestDay)
	}
}

func TestBuildHeatmapData_WithCounts(t *testing.T) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)

	counts := []bq.DayCount{
		{Date: yesterday, Count: 3},
		{Date: today, Count: 5},
	}

	data := buildHeatmapData(counts)

	if data.TotalJourneys != 8 {
		t.Errorf("expected 8 total journeys, got %d", data.TotalJourneys)
	}
	if data.ActiveDays != 2 {
		t.Errorf("expected 2 active days, got %d", data.ActiveDays)
	}
}

func TestBuildMonthLabels_OffsetAndWidth(t *testing.T) {
	// Use a fixed Sunday that is guaranteed to start in one month and span
	// into the next so we get at least two distinct month labels.
	// 2024-01-07 is a Sunday in January 2024.
	start := time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC)
	const numWeeks = 10
	const cellWidth = 13

	labels := buildMonthLabels(start, numWeeks)
	if len(labels) < 2 {
		t.Fatalf("expected at least 2 month labels, got %d", len(labels))
	}

	// The first label should have a non-negative offset (its absolute position).
	if labels[0].Offset < 0 {
		t.Errorf("first label Offset should be >= 0, got %d", labels[0].Offset)
	}

	// All labels after the first must have Offset == 0 because they sit
	// immediately after the previous label in the flex container.
	for i := 1; i < len(labels); i++ {
		if labels[i].Offset != 0 {
			t.Errorf("label[%d] (%s) Offset = %d, want 0", i, labels[i].Name, labels[i].Offset)
		}
	}

	// The sum of all widths plus the first label's offset should equal the
	// total grid width (numWeeks * cellWidth).
	totalWidth := labels[0].Offset
	for _, l := range labels {
		totalWidth += l.Width
	}
	if totalWidth != numWeeks*cellWidth {
		t.Errorf("total width = %d, want %d", totalWidth, numWeeks*cellWidth)
	}

	// Every individual label width must be positive.
	for i, l := range labels {
		if l.Width <= 0 {
			t.Errorf("label[%d] (%s) Width = %d, want > 0", i, l.Name, l.Width)
		}
	}
}

func TestIntensityLevel(t *testing.T) {
	tests := []struct {
		count, max int
		want       int
	}{
		{0, 10, 0},
		{1, 10, 1},  // ratio 0.1 → level 1
		{2, 10, 1},  // ratio 0.2 → level 1
		{3, 10, 2},  // ratio 0.3 → level 2
		{5, 10, 2},  // ratio 0.5 → level 2
		{6, 10, 3},  // ratio 0.6 → level 3
		{8, 10, 4},  // ratio 0.8 → level 4
		{10, 10, 4}, // ratio 1.0 → level 4
	}
	for _, tt := range tests {
		got := intensityLevel(tt.count, tt.max)
		if got != tt.want {
			t.Errorf("intensityLevel(%d, %d) = %d, want %d", tt.count, tt.max, got, tt.want)
		}
	}
}

// ---- Commute tests ----

func TestParseTimeToMinutes(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{"07:00", 7 * 60, false},
		{"7:00", 7 * 60, false},
		{"10:30", 10*60 + 30, false},
		{"09:45", 9*60 + 45, false},
		{"00:00", 0, false},
		{"23:59", 23*60 + 59, false},
		{"invalid", 0, true},
		{"25:00", 0, true},
		{"10:60", 0, true},
	}
	for _, tt := range tests {
		got, err := parseTimeToMinutes(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseTimeToMinutes(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("parseTimeToMinutes(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		minutes int
		want    string
	}{
		{0, "0m"},
		{-5, "0m"},
		{30, "30m"},
		{60, "1h"},
		{90, "1h 30m"},
		{125, "2h 5m"},
	}
	for _, tt := range tests {
		got := formatDuration(tt.minutes)
		if got != tt.want {
			t.Errorf("formatDuration(%d) = %q, want %q", tt.minutes, got, tt.want)
		}
	}
}

func TestBuildCommuteData_Empty(t *testing.T) {
	data := buildCommuteData(nil, nil, 0)

	if data.TotalCommutes != 0 {
		t.Errorf("expected 0 commutes, got %d", data.TotalCommutes)
	}
	if data.AvgDuration != "–" {
		t.Errorf("expected '–' avg duration, got %q", data.AvgDuration)
	}
	if data.ShortestCommute != "–" {
		t.Errorf("expected '–' shortest commute, got %q", data.ShortestCommute)
	}
	if data.LongestCommute != "–" {
		t.Errorf("expected '–' longest commute, got %q", data.LongestCommute)
	}
	if len(data.TimeLabels) == 0 {
		t.Error("expected time labels even with empty input")
	}
}

// findTuesdayWednesdayThursday returns a Tuesday, Wednesday, and Thursday
// relative to a reference week beginning on Monday 2024-01-01.
func commuteWeekDates() (tue, wed, thu time.Time) {
	// 2024-01-01 is a Monday.
	mon := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	return mon.AddDate(0, 0, 1), mon.AddDate(0, 0, 2), mon.AddDate(0, 0, 3)
}

func TestBuildCommuteData_FiltersDaysOfWeek(t *testing.T) {
	tue, wed, thu := commuteWeekDates()
	// 2024-01-01 (Monday) and 2024-01-06 (Saturday) should be excluded.
	mon := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	sat := mon.AddDate(0, 0, 5)

	journeys := []bq.CommuteJourney{
		{Date: mon.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: tue.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: wed.Format("2006-01-02"), StartTime: "08:30", EndTime: "09:30"},
		{Date: thu.Format("2006-01-02"), StartTime: "07:15", EndTime: "08:45"},
		{Date: sat.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
	}

	data := buildCommuteData(journeys, nil, 0)
	if data.TotalCommutes != 3 {
		t.Errorf("expected 3 commutes (Tue/Wed/Thu only), got %d", data.TotalCommutes)
	}
}

func TestBuildCommuteData_FiltersTimeWindow(t *testing.T) {
	_, wed, _ := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		// Too early (before 07:00).
		{Date: wed.Format("2006-01-02"), StartTime: "06:50", EndTime: "07:45"},
		// Exactly on the lower boundary – included.
		{Date: wed.Format("2006-01-02"), StartTime: "07:00", EndTime: "08:00"},
		// Mid-window – included.
		{Date: wed.Format("2006-01-02"), StartTime: "09:00", EndTime: "10:00"},
		// Exactly on the upper boundary – included.
		{Date: wed.Format("2006-01-02"), StartTime: "10:30", EndTime: "11:00"},
		// After window (start after 10:30) – excluded.
		{Date: wed.Format("2006-01-02"), StartTime: "10:31", EndTime: "11:30"},
	}

	data := buildCommuteData(journeys, nil, 0)
	if data.TotalCommutes != 3 {
		t.Errorf("expected 3 commutes within time window, got %d", data.TotalCommutes)
	}
}

func TestBuildCommuteData_ComputesDuration(t *testing.T) {
	_, _, thu := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		// 45-minute commute.
		{Date: thu.Format("2006-01-02"), StartTime: "08:00", EndTime: "08:45"},
		// 90-minute commute.
		{Date: thu.Format("2006-01-02"), StartTime: "07:30", EndTime: "09:00"},
	}

	data := buildCommuteData(journeys, nil, 0)
	if data.TotalCommutes != 2 {
		t.Fatalf("expected 2 commutes, got %d", data.TotalCommutes)
	}

	// Average = (45 + 90) / 2 = 67m → "1h 7m"
	if data.AvgDuration != "1h 7m" {
		t.Errorf("AvgDuration = %q, want %q", data.AvgDuration, "1h 7m")
	}
	if data.ShortestCommute != "45m" {
		t.Errorf("ShortestCommute = %q, want %q", data.ShortestCommute, "45m")
	}
	if data.LongestCommute != "1h 30m" {
		t.Errorf("LongestCommute = %q, want %q", data.LongestCommute, "1h 30m")
	}
}

func TestBuildCommuteData_SVGGeometry(t *testing.T) {
	tue, _, _ := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		{Date: tue.Format("2006-01-02"), StartTime: "07:00", EndTime: "10:30"},
	}

	data := buildCommuteData(journeys, nil, 0)
	if data.TotalCommutes != 1 {
		t.Fatalf("expected 1 commute, got %d", data.TotalCommutes)
	}

	p := data.Commutes[0]

	// BarY must be at the top of the plot area (7:00 → svgPaddingTop).
	if p.BarY != svgPaddingTop {
		t.Errorf("BarY = %d, want %d (svgPaddingTop)", p.BarY, svgPaddingTop)
	}

	// BarBottomY must be at the bottom of the plot area (10:30 → svgPaddingTop + svgPlotHeight).
	wantBottom := svgPaddingTop + svgPlotHeight
	if p.BarBottomY != wantBottom {
		t.Errorf("BarBottomY = %d, want %d", p.BarBottomY, wantBottom)
	}

	// BarHeight = BarBottomY - BarY.
	if p.BarHeight != p.BarBottomY-p.BarY {
		t.Errorf("BarHeight %d != BarBottomY(%d) - BarY(%d)", p.BarHeight, p.BarBottomY, p.BarY)
	}
}

func TestBuildCommuteData_AutoScaleTimeAxis(t *testing.T) {
	tue, wed, _ := commuteWeekDates()
	tests := []struct {
		name        string
		journeys    []bq.CommuteJourney
		first, last string
	}{
		{
			name: "narrow range",
			journeys: []bq.CommuteJourney{
				{Date: tue.Format("2006-01-02"), StartTime: "08:11", EndTime: "08:19"},
				{Date: wed.Format("2006-01-02"), StartTime: "08:14", EndTime: "08:23"},
			},
			first: "08:10", last: "08:24",
		},
		{
			name: "late end and short commute",
			journeys: []bq.CommuteJourney{
				{Date: tue.Format("2006-01-02"), StartTime: "07:00", EndTime: "23:59"},
				{Date: wed.Format("2006-01-02"), StartTime: "08:01", EndTime: "08:02"},
			},
			first: "06:00", last: "24:00",
		},
		{
			name: "single minute",
			journeys: []bq.CommuteJourney{
				{Date: tue.Format("2006-01-02"), StartTime: "08:00", EndTime: "08:01"},
			},
			first: "08:00", last: "08:01",
		},
		{name: "empty fallback", first: "07:00", last: "10:30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := buildCommuteData(tt.journeys, nil, 0)
			if len(data.TimeLabels) < 2 {
				t.Fatalf("expected at least two time labels, got %d", len(data.TimeLabels))
			}
			first, last := data.TimeLabels[0], data.TimeLabels[len(data.TimeLabels)-1]
			if first.Label != tt.first || last.Label != tt.last {
				t.Errorf("time range = %s–%s, want %s–%s", first.Label, last.Label, tt.first, tt.last)
			}
			if first.Y != data.ChartTop || last.Y != data.ChartBottom {
				t.Errorf("axis bounds = %d–%d, want %d–%d", first.Y, last.Y, data.ChartTop, data.ChartBottom)
			}
			for _, point := range data.Commutes {
				if point.BarY < data.ChartTop || point.BarBottomY > data.ChartBottom || point.BarHeight <= 0 {
					t.Errorf("commute outside plot or invisible: %+v", point)
				}
			}
			if tt.name == "narrow range" && data.Commutes[0].BarY == data.Commutes[1].BarY {
				t.Error("different start times should have different positions")
			}
		})
	}
}

func TestBuildCommuteData_AutoScaleAfterFiltering(t *testing.T) {
	now := time.Now().UTC().Truncate(24 * time.Hour)
	recent := now.AddDate(0, 0, -(int(now.Weekday())+5)%7)
	old := recent.AddDate(0, 0, -70)
	journeys := []bq.CommuteJourney{
		{Date: recent.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: old.Format("2006-01-02"), StartTime: "07:00", EndTime: "12:00"},
		{Date: recent.AddDate(0, 0, -1).Format("2006-01-02"), StartTime: "07:00", EndTime: "20:00"},
		{Date: recent.Format("2006-01-02"), StartTime: "06:00", EndTime: "23:00"},
	}
	recentData := buildCommuteData(journeys, nil, 30)
	allData := buildCommuteData(journeys, nil, 0)
	if len(recentData.Commutes) != 1 || len(allData.Commutes) != 2 {
		t.Fatalf("commute counts after filtering = %d and %d, want 1 and 2", len(recentData.Commutes), len(allData.Commutes))
	}
	if recentData.TimeLabels[0].Label != "08:00" || recentData.TimeLabels[len(recentData.TimeLabels)-1].Label != "09:00" {
		t.Errorf("recent time labels = %+v, want 08:00–09:00", recentData.TimeLabels)
	}
	if allData.TimeLabels[0].Label != "07:00" || allData.TimeLabels[len(allData.TimeLabels)-1].Label != "12:00" {
		t.Errorf("all time labels = %+v, want 07:00–12:00", allData.TimeLabels)
	}
}

func TestBuildCommuteData_SkipsInvalidEndTime(t *testing.T) {
	_, wed, _ := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		// Valid commute.
		{Date: wed.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		// End time before start time – should be skipped.
		{Date: wed.Format("2006-01-02"), StartTime: "08:30", EndTime: "08:00"},
		// Empty end time – should be skipped.
		{Date: wed.Format("2006-01-02"), StartTime: "09:00", EndTime: ""},
	}

	data := buildCommuteData(journeys, nil, 0)
	if data.TotalCommutes != 1 {
		t.Errorf("expected 1 commute (skipping invalid end times), got %d", data.TotalCommutes)
	}
}

// ---- Rating overlay tests ----

func TestRatingToSVGY(t *testing.T) {
	// Rating 5 maps to the top of the plot area.
	if got := ratingToSVGY(5); got != svgPaddingTop {
		t.Errorf("ratingToSVGY(5) = %d, want %d (svgPaddingTop)", got, svgPaddingTop)
	}
	// Rating 1 maps to the bottom of the plot area.
	if got := ratingToSVGY(1); got != svgPaddingTop+svgPlotHeight {
		t.Errorf("ratingToSVGY(1) = %d, want %d", got, svgPaddingTop+svgPlotHeight)
	}
	// Rating 3 maps to the midpoint.
	want := svgPaddingTop + svgPlotHeight/2
	if got := ratingToSVGY(3); got != want {
		t.Errorf("ratingToSVGY(3) = %d, want %d (midpoint)", got, want)
	}
}

func TestBuildCommuteData_RatingsOverlay(t *testing.T) {
	tue, wed, thu := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		{Date: tue.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: wed.Format("2006-01-02"), StartTime: "08:30", EndTime: "09:30"},
		{Date: thu.Format("2006-01-02"), StartTime: "07:15", EndTime: "08:45"},
	}

	ratings := []bq.DailyRating{
		{Date: tue, Rating: 5},
		{Date: wed, Rating: 3},
		// No rating for Thursday – that commute gets no overlay point.
	}

	data := buildCommuteData(journeys, ratings, 0)

	if data.TotalCommutes != 3 {
		t.Fatalf("expected 3 commutes, got %d", data.TotalCommutes)
	}
	if !data.HasRatings {
		t.Error("HasRatings should be true")
	}
	if len(data.Ratings) != 2 {
		t.Fatalf("expected 2 rating points, got %d", len(data.Ratings))
	}

	// Tuesday rating (5) should map to the top of the plot.
	if data.Ratings[0].Rating != 5 {
		t.Errorf("first rating = %v, want 5", data.Ratings[0].Rating)
	}
	if data.Ratings[0].Y != svgPaddingTop {
		t.Errorf("rating=5 Y = %d, want %d (top of plot)", data.Ratings[0].Y, svgPaddingTop)
	}
	// X must match the Tuesday commute bar.
	if data.Ratings[0].X != data.Commutes[0].X {
		t.Errorf("rating X = %d, want %d (Tuesday commute X)", data.Ratings[0].X, data.Commutes[0].X)
	}

	// Wednesday rating (3) should map to the midpoint of the plot.
	wantMid := svgPaddingTop + svgPlotHeight/2
	if data.Ratings[1].Y != wantMid {
		t.Errorf("rating=3 Y = %d, want %d (midpoint)", data.Ratings[1].Y, wantMid)
	}
}

func TestBuildCommuteData_RatingComments(t *testing.T) {
	tue, wed, _ := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		{Date: tue.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: wed.Format("2006-01-02"), StartTime: "08:30", EndTime: "09:30"},
	}

	ratings := []bq.DailyRating{
		{Date: tue, Rating: 5, Comment: "Great day!"},
		{Date: wed, Rating: 2, Comment: ""},
	}

	data := buildCommuteData(journeys, ratings, 0)

	if len(data.Ratings) != 2 {
		t.Fatalf("expected 2 rating points, got %d", len(data.Ratings))
	}

	// Tuesday rating has a non-empty comment.
	if data.Ratings[0].Comment != "Great day!" {
		t.Errorf("Ratings[0].Comment = %q, want %q", data.Ratings[0].Comment, "Great day!")
	}

	// Wednesday rating has an empty comment.
	if data.Ratings[1].Comment != "" {
		t.Errorf("Ratings[1].Comment = %q, want empty string", data.Ratings[1].Comment)
	}
}

func TestBuildCommuteData_ShortestCommute(t *testing.T) {
	_, _, thu := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		{Date: thu.Format("2006-01-02"), StartTime: "08:00", EndTime: "08:30"}, // 30m
		{Date: thu.Format("2006-01-02"), StartTime: "07:30", EndTime: "09:00"}, // 90m
		{Date: thu.Format("2006-01-02"), StartTime: "09:00", EndTime: "10:00"}, // 60m
	}

	data := buildCommuteData(journeys, nil, 0)

	if data.ShortestCommute != "30m" {
		t.Errorf("ShortestCommute = %q, want %q", data.ShortestCommute, "30m")
	}
	if data.LongestCommute != "1h 30m" {
		t.Errorf("LongestCommute = %q, want %q", data.LongestCommute, "1h 30m")
	}
}

func TestBuildCommuteData_NoRatingsWhenNil(t *testing.T) {
	_, wed, _ := commuteWeekDates()

	journeys := []bq.CommuteJourney{
		{Date: wed.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
	}

	data := buildCommuteData(journeys, nil, 0)

	if data.HasRatings {
		t.Error("HasRatings should be false when no ratings provided")
	}
	if len(data.Ratings) != 0 {
		t.Errorf("expected 0 rating points, got %d", len(data.Ratings))
	}
	// RatingLabels should still be populated for template rendering.
	if len(data.RatingLabels) != 5 {
		t.Errorf("expected 5 rating labels, got %d", len(data.RatingLabels))
	}
}

func TestBuildCommuteData_RatingExpandsXAxis(t *testing.T) {
	tue, wed, _ := commuteWeekDates()
	// Friday is not a Tue/Wed/Thu commute day – it has no journey but will have a rating.
	fri := time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)

	journeys := []bq.CommuteJourney{
		{Date: tue.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: wed.Format("2006-01-02"), StartTime: "08:30", EndTime: "09:30"},
	}

	ratings := []bq.DailyRating{
		{Date: tue, Rating: 5},
		// Rating for a date with no corresponding journey – should expand x-axis.
		{Date: fri, Rating: 3},
	}

	data := buildCommuteData(journeys, ratings, 0)

	// Two journeys should be recorded.
	if data.TotalCommutes != 2 {
		t.Fatalf("expected 2 commutes, got %d", data.TotalCommutes)
	}

	// There should be two rating points: one for Tuesday (has journey) and one for Friday (no journey).
	if len(data.Ratings) != 2 {
		t.Fatalf("expected 2 rating points, got %d", len(data.Ratings))
	}

	// Tuesday rating has a corresponding journey bar.
	if !data.Ratings[0].HasJourney {
		t.Error("Tuesday rating should have HasJourney = true")
	}

	// Friday rating has no corresponding journey bar.
	if data.Ratings[1].HasJourney {
		t.Error("Friday rating should have HasJourney = false")
	}

	// The SVG width must accommodate three dates (Tue, Wed, Fri) – wider than just 2 journey bars.
	expectedMinWidth := svgPaddingLeft + 3*svgBarStep + svgPaddingRight
	if data.SVGWidth < expectedMinWidth {
		t.Errorf("SVGWidth = %d, want at least %d to include rating-only date", data.SVGWidth, expectedMinWidth)
	}

	// The Friday rating x-coordinate must be to the right of the Wednesday journey bar.
	wedX := data.Commutes[1].X
	friX := data.Ratings[1].X
	if friX <= wedX {
		t.Errorf("Friday rating X (%d) should be to the right of Wednesday journey X (%d)", friX, wedX)
	}

	// The Tuesday rating must share its X with the Tuesday journey bar.
	tueJourneyX := data.Commutes[0].X
	tueRatingX := data.Ratings[0].X
	if tueRatingX != tueJourneyX {
		t.Errorf("Tuesday rating X (%d) should match Tuesday journey X (%d)", tueRatingX, tueJourneyX)
	}
}

func TestBuildCommuteData_RatingLabels(t *testing.T) {
	data := buildCommuteData(nil, nil, 0)

	if len(data.RatingLabels) != 5 {
		t.Fatalf("expected 5 rating labels, got %d", len(data.RatingLabels))
	}
	// Labels should be ordered 5 → 1 (top to bottom).
	for i, want := range []int{5, 4, 3, 2, 1} {
		if data.RatingLabels[i].Value != want {
			t.Errorf("RatingLabels[%d].Value = %d, want %d", i, data.RatingLabels[i].Value, want)
		}
	}
	// Labels are ordered 5 → 1 (top to bottom), so Y coordinates must be
	// strictly increasing: rating 5 sits at the top (smallest Y) and
	// rating 1 sits at the bottom (largest Y).
	for i := 1; i < len(data.RatingLabels); i++ {
		if data.RatingLabels[i].Y <= data.RatingLabels[i-1].Y {
			t.Errorf("RatingLabels[%d].Y (%d) should be greater than RatingLabels[%d].Y (%d)",
				i, data.RatingLabels[i].Y, i-1, data.RatingLabels[i-1].Y)
		}
	}
}

// ---- Smooth rating path tests ----

func TestSmoothRatingPath_Empty(t *testing.T) {
	if got := smoothRatingPath(nil); got != "" {
		t.Errorf("smoothRatingPath(nil) = %q, want empty string", got)
	}
	if got := smoothRatingPath([]RatingPoint{{X: 85, Y: 20}}); got != "" {
		t.Errorf("smoothRatingPath(single point) = %q, want empty string", got)
	}
}

func TestSmoothRatingPath_TwoPoints(t *testing.T) {
	pts := []RatingPoint{
		{X: 85, Y: 20},
		{X: 135, Y: 145},
	}
	path := smoothRatingPath(pts)
	if path == "" {
		t.Fatal("smoothRatingPath returned empty string for 2 points")
	}
	// Must start with a Move command anchored at the first point.
	wantPrefix := "M 85,20"
	if len(path) < len(wantPrefix) || path[:len(wantPrefix)] != wantPrefix {
		t.Errorf("path = %q, want prefix %q", path, wantPrefix)
	}
	// Must contain a cubic bezier command.
	if !strings.Contains(path, " C ") {
		t.Errorf("path = %q, expected a cubic bezier 'C' command", path)
	}
}

func TestSmoothRatingPath_MultiplePoints(t *testing.T) {
	pts := []RatingPoint{
		{X: 85, Y: 20},
		{X: 135, Y: 145},
		{X: 185, Y: 83},
		{X: 235, Y: 208},
	}
	path := smoothRatingPath(pts)
	if path == "" {
		t.Fatal("smoothRatingPath returned empty string for 4 points")
	}
	// Should contain exactly 3 cubic bezier segments (one per inter-point gap).
	count := strings.Count(path, " C ")
	if count != 3 {
		t.Errorf("expected 3 cubic bezier segments, got %d in path %q", count, path)
	}
}

// ---- Date range selector tests ----

func TestParseDaysParam(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"7", 7},
		{"30", 30},
		{"60", 60},
		{"90", 90},
		{"0", 0},
		{"", 30},    // empty → default 30
		{"15", 30},  // unknown value → default 30
		{"abc", 30}, // non-numeric → default 30
	}
	for _, tt := range tests {
		got := parseDaysParam(tt.input)
		if got != tt.want {
			t.Errorf("parseDaysParam(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestBuildDateRangeOptions(t *testing.T) {
	// Default selection (30 days) should mark only the "Last 30 days" option.
	opts := buildDateRangeOptions(30)
	if len(opts) != 5 {
		t.Fatalf("expected 5 options, got %d", len(opts))
	}
	wantDays := []int{7, 30, 60, 90, 0}
	for i, opt := range opts {
		if opt.Days != wantDays[i] {
			t.Errorf("opts[%d].Days = %d, want %d", i, opt.Days, wantDays[i])
		}
		wantSelected := opt.Days == 30
		if opt.Selected != wantSelected {
			t.Errorf("opts[%d] (%d days) Selected = %v, want %v", i, opt.Days, opt.Selected, wantSelected)
		}
	}

	// "All available" selection should mark only the Days==0 option.
	allOpts := buildDateRangeOptions(0)
	for _, opt := range allOpts {
		wantSelected := opt.Days == 0
		if opt.Selected != wantSelected {
			t.Errorf("all-available: opt (%d days) Selected = %v, want %v", opt.Days, opt.Selected, wantSelected)
		}
	}
}

func TestBuildCommuteData_DateRangeOptions_PresentInOutput(t *testing.T) {
	data := buildCommuteData(nil, nil, 30)

	if len(data.DateRangeOptions) != 5 {
		t.Fatalf("expected 5 DateRangeOptions, got %d", len(data.DateRangeOptions))
	}
	// Exactly one option should be selected.
	selectedCount := 0
	for _, opt := range data.DateRangeOptions {
		if opt.Selected {
			selectedCount++
			if opt.Days != 30 {
				t.Errorf("selected option has Days = %d, want 30", opt.Days)
			}
		}
	}
	if selectedCount != 1 {
		t.Errorf("expected exactly 1 selected option, got %d", selectedCount)
	}
}

func TestBuildCommuteData_FiltersByDateRange(t *testing.T) {
	now := time.Now().UTC().Truncate(24 * time.Hour)

	// Find the most recent Tuesday on or before today.
	var recentTue time.Time
	for d := 0; d < 7; d++ {
		candidate := now.AddDate(0, 0, -d)
		if candidate.Weekday() == time.Tuesday {
			recentTue = candidate
			break
		}
	}
	if recentTue.IsZero() {
		t.Fatal("could not find a recent Tuesday within the last 7 days")
	}

	// oldTue is 10 weeks before recentTue (outside 30-day window, inside 90-day window).
	oldTue := recentTue.AddDate(0, 0, -70)

	journeys := []bq.CommuteJourney{
		{Date: recentTue.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
		{Date: oldTue.Format("2006-01-02"), StartTime: "08:00", EndTime: "09:00"},
	}

	// With 30-day range: only the recent commute should be visible.
	data30 := buildCommuteData(journeys, nil, 30)
	if data30.TotalCommutes != 1 {
		t.Errorf("days=30: expected 1 commute, got %d", data30.TotalCommutes)
	}

	// With 90-day range: both commutes should be visible.
	data90 := buildCommuteData(journeys, nil, 90)
	if data90.TotalCommutes != 2 {
		t.Errorf("days=90: expected 2 commutes, got %d", data90.TotalCommutes)
	}

	// With all available (0): both commutes should be visible.
	dataAll := buildCommuteData(journeys, nil, 0)
	if dataAll.TotalCommutes != 2 {
		t.Errorf("days=0: expected 2 commutes, got %d", dataAll.TotalCommutes)
	}
}
