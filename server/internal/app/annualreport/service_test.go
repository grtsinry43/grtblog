package annualreport

import (
	"strings"
	"testing"
)

func TestNormalizePreferences(t *testing.T) {
	tests := []struct {
		name        string
		input       AIPreferences
		wantTone    string
		wantFocuses []string
		wantNoteLen int
	}{
		{
			name:        "empty defaults",
			input:       AIPreferences{},
			wantTone:    ToneWarm,
			wantFocuses: []string{"writing", "interaction", "outlook"},
			wantNoteLen: 0,
		},
		{
			name: "invalid tone and deduplicated focuses",
			input: AIPreferences{
				Tone:      "unknown-style",
				Focuses:   []string{"WRITING", "invalid", "writing", "growth"},
				OwnerNote: "  今年换了新工作  ",
			},
			wantTone:    ToneWarm,
			wantFocuses: []string{"writing", "growth"},
			wantNoteLen: 7,
		},
		{
			name: "valid tone and long note truncated to 300 runes",
			input: AIPreferences{
				ModelRecordID: 42,
				Tone:          "Poetic",
				Focuses:       []string{"audience"},
				OwnerNote:     strings.Repeat("字", 350),
			},
			wantTone:    TonePoetic,
			wantFocuses: []string{"audience"},
			wantNoteLen: 300,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizePreferences(tc.input)
			if got.Tone != tc.wantTone {
				t.Fatalf("tone = %q, want %q", got.Tone, tc.wantTone)
			}
			if len(got.Focuses) != len(tc.wantFocuses) {
				t.Fatalf("focuses = %v, want %v", got.Focuses, tc.wantFocuses)
			}
			for i := range tc.wantFocuses {
				if got.Focuses[i] != tc.wantFocuses[i] {
					t.Fatalf("focuses[%d] = %q, want %q", i, got.Focuses[i], tc.wantFocuses[i])
				}
			}
			if len([]rune(got.OwnerNote)) != tc.wantNoteLen {
				t.Fatalf("note rune len = %d, want %d", len([]rune(got.OwnerNote)), tc.wantNoteLen)
			}
		})
	}
}

func TestComputeYoYDelta(t *testing.T) {
	tests := []struct {
		name        string
		current     int64
		previous    int64
		wantDiff    int64
		wantPercent *float64
	}{
		{
			name:        "previous zero yields nil percent",
			current:     10,
			previous:    0,
			wantDiff:    10,
			wantPercent: nil,
		},
		{
			name:        "positive growth rounded to 1 decimal",
			current:     15,
			previous:    12,
			wantDiff:    3,
			wantPercent: floatPtr(25.0),
		},
		{
			name:        "negative decline rounded to 1 decimal",
			current:     7,
			previous:    9,
			wantDiff:    -2,
			wantPercent: floatPtr(-22.2),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeYoYDelta(tc.current, tc.previous)
			if got.Diff != tc.wantDiff {
				t.Fatalf("diff = %d, want %d", got.Diff, tc.wantDiff)
			}
			if tc.wantPercent == nil {
				if got.Percent != nil {
					t.Fatalf("percent = %v, want nil", *got.Percent)
				}
				return
			}
			if got.Percent == nil || *got.Percent != *tc.wantPercent {
				t.Fatalf("percent = %v, want %v", got.Percent, *tc.wantPercent)
			}
		})
	}
}

func TestParseAIReportResult(t *testing.T) {
	raw := "<think>先分析一下数据</think>\n```json\n" + `{
		"opening": "  2026 年是沉静而扎实的一年。 ",
		"yearKeywords": ["扎实", "独立思考", "", "工程实践", "慢写", "社区", "多余词"],
		"writingNarrative": "全年保持稳定输出。",
		"themeEvolution": "从工具折腾逐步转向深度架构思考。",
		"audienceResonance": "读者在技术细节上互动频繁。",
		"highlights": [
			{"title": "最热文章", "note": "引发了热烈讨论"},
			{"title": "", "note": "应被过滤"},
			{"title": "深夜写作", "note": "23点后仍有不少灵感"}
		],
		"nextYearOutlook": ["继续深耕", "", "多写长文"],
		"closing": "愿来年继续保持热爱。"
	}` + "\n```"

	got, err := ParseAIReportResult(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Opening != "2026 年是沉静而扎实的一年。" {
		t.Fatalf("opening = %q", got.Opening)
	}
	if len(got.YearKeywords) != 5 {
		t.Fatalf("expected 5 keywords (capped & cleaned), got %v", got.YearKeywords)
	}
	if len(got.Highlights) != 2 {
		t.Fatalf("expected 2 valid highlights, got %v", got.Highlights)
	}
	if len(got.NextYearOutlook) != 2 {
		t.Fatalf("expected 2 valid outlook items, got %v", got.NextYearOutlook)
	}

	if _, err := ParseAIReportResult(`{"opening": "   "}`); err == nil {
		t.Fatalf("expected error for empty opening")
	}
	if _, err := ParseAIReportResult(`not-json`); err == nil {
		t.Fatalf("expected error for invalid json")
	}
}

func TestBuildAIContextSnapshot(t *testing.T) {
	data := DeterministicData{
		Year: 2026,
		Overview: OverviewMetrics{
			Articles:        12,
			Moments:         8,
			Thinkings:       20,
			TotalWords:      45000,
			TotalPV:         12000,
			TotalUV:         4800,
			TotalComments:   64,
			ActiveDays:      35,
			PeakPublishHour: 23,
			LateNightPosts:  9,
		},
		MostActiveMonth: 10,
		YoY: YoYComparison{
			HasPreviousYear: true,
			PreviousYear:    2025,
			Articles:        ComputeYoYDelta(12, 10),
		},
		TopTags: []DistributionItem{{Name: "Go", Count: 6}},
	}
	prefs := NormalizePreferences(AIPreferences{
		Tone:      ToneAnalytical,
		OwnerNote: "今年重点折腾了静态博客架构。",
	})

	snapshot := BuildAIContextSnapshot(
		data,
		prefs,
		[]contentSample{{Title: "GrtBlog 架构", Summary: "探讨静态先行", Month: 10, Views: 1500}},
		nil,
		[]string{"保持写作节奏"},
		[]commentSample{{NickName: "Alice", Content: "写得很清楚！"}},
	)

	for _, want := range []string{
		"2026 年度博客运营数据快照",
		"23:00",
		"与 2025 年同比",
		"《GrtBlog 架构》",
		"Alice：写得很清楚！",
		"今年重点折腾了静态博客架构。",
	} {
		if !strings.Contains(snapshot, want) {
			t.Errorf("snapshot missing %q:\n%s", want, snapshot)
		}
	}
}

func floatPtr(v float64) *float64 { return &v }
