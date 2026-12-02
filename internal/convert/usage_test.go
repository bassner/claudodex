package convert

import "testing"

func TestUsageLimitFamilyRequiresWholeNameToken(t *testing.T) {
	for _, c := range []struct{ name, want string }{{"gpt-6.1-sol", "opus"}, {"Codex Terra weekly", "sonnet"}, {"gpt-6-luna", "haiku"}, {"astra_weekly", "fable"}, {"console", ""}, {"solaris", ""}, {"terraform", ""}, {"miniature", ""}} {
		if got := modelFamilyFromLimit(map[string]any{"metered_feature": c.name}); got != c.want {
			t.Fatalf("%q mapped to %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCodexUsageToClaudeMapsWindowsAndExtraUsage(t *testing.T) {
	raw := map[string]any{
		"account_id": "must-not-pass-through",
		"email":      "must-not-pass-through",
		"rate_limit": map[string]any{
			"primary_window": map[string]any{
				"used_percent":         float64(12),
				"limit_window_seconds": float64(18000),
				"reset_at":             float64(1770000000),
			},
			"secondary_window": map[string]any{
				"used_percent":         float64(34),
				"limit_window_seconds": float64(604800),
				"reset_at":             float64(1770500000),
			},
		},
		"additional_rate_limits": []any{
			map[string]any{
				"limit_name":      "codex_fable_weekly",
				"metered_feature": "codex_fable",
				"rate_limit": map[string]any{
					"primary_window": map[string]any{
						"used_percent":         float64(40),
						"limit_window_seconds": float64(604800),
						"reset_at":             float64(1770500000),
					},
				},
			},
			map[string]any{
				"limit_name":      "codex_sonnet_weekly",
				"metered_feature": "codex_sonnet",
				"rate_limit": map[string]any{
					"primary_window": map[string]any{
						"used_percent":         float64(50),
						"limit_window_seconds": float64(604800),
						"reset_at":             float64(1770500000),
					},
				},
			},
			map[string]any{
				"limit_name":      "codex_mini_weekly",
				"metered_feature": "codex_haiku",
				"rate_limit": map[string]any{
					"primary_window": map[string]any{
						"used_percent":         float64(25),
						"limit_window_seconds": float64(604800),
						"reset_at":             float64(1770500000),
					},
				},
			},
		},
		"credits": map[string]any{
			"has_credits": true,
			"balance":     "12.34",
		},
		"spend_control": map[string]any{
			"individual_limit": float64(20),
		},
	}
	got := CodexUsageToClaude(raw)
	five := got["five_hour"].(map[string]any)
	if five["utilization"] != float64(12) || five["resets_at"] != "2026-02-02T02:40:00Z" {
		t.Fatalf("five_hour = %#v", five)
	}
	seven := got["seven_day"].(map[string]any)
	if seven["utilization"] != float64(34) {
		t.Fatalf("seven_day = %#v", seven)
	}
	sonnet := got["seven_day_sonnet"].(map[string]any)
	if sonnet["utilization"] != float64(50) {
		t.Fatalf("seven_day_sonnet = %#v", sonnet)
	}
	if fable := got["seven_day_fable"].(map[string]any); fable["utilization"] != float64(40) {
		t.Fatalf("seven_day_fable = %#v", fable)
	}
	haiku := got["seven_day_haiku"].(map[string]any)
	if haiku["utilization"] != float64(25) {
		t.Fatalf("seven_day_haiku = %#v", haiku)
	}
	extra := got["extra_usage"].(map[string]any)
	if extra["is_enabled"] != true || extra["monthly_limit"] != float64(20) || extra["used_credits"] != nil {
		t.Fatalf("extra_usage = %#v", extra)
	}
	if _, ok := got["account_id"]; ok {
		t.Fatalf("personal account field passed through: %#v", got)
	}
}

func TestCodexUsageToClaudeAllowsMissingFiveHourWindow(t *testing.T) {
	for name, raw := range map[string]map[string]any{
		"primary window omitted": {
			"rate_limit": map[string]any{
				"secondary_window": map[string]any{
					"used_percent":         float64(34),
					"limit_window_seconds": float64(604800),
				},
			},
		},
		"rate limit omitted": {},
	} {
		t.Run(name, func(t *testing.T) {
			got := CodexUsageToClaude(raw)
			fiveHour, ok := got["five_hour"]
			if !ok || fiveHour != nil {
				t.Fatalf("five_hour = %#v, present=%v; want present null", fiveHour, ok)
			}
			if name == "primary window omitted" {
				sevenDay, _ := got["seven_day"].(map[string]any)
				if sevenDay == nil || sevenDay["utilization"] != float64(34) {
					t.Fatalf("seven_day = %#v, want mapped secondary window", got["seven_day"])
				}
			}
		})
	}
}
func TestCodexUsageSpendLimitUnits(t *testing.T) {
	tests := []struct {
		name        string
		input       any
		currency    string
		limit, used any
		utilization any
	}{
		{"USD in cents", map[string]any{"unit": "usd", "limit": "20.05", "used": "12.34", "used_percent": 62}, "USD", float64(2005), float64(1234), float64(62)},
		{"credit", map[string]any{"unit": "credit", "limit": "50", "used": "7"}, "", float64(50), nil, nil},
		{"omitted unit", map[string]any{"limit": "8"}, "", float64(8), nil, nil},
		{"null unit", map[string]any{"unit": nil, "limit": "8"}, "", float64(8), nil, nil},
		{"unknown unit", map[string]any{"unit": "tokens", "limit": "8"}, "", nil, nil, nil},
		{"null", nil, "", nil, nil, nil},
		{"legacy scalar", float64(20), "", float64(20), nil, nil},
		{"legacy zero", float64(0), "", float64(0), nil, nil},
		{"USD zero", map[string]any{"unit": "usd", "limit": "0", "used": "0"}, "USD", float64(0), float64(0), nil},
		{"invalid values", map[string]any{"unit": "usd", "limit": "NaN", "used": "Inf", "used_percent": -2}, "USD", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CodexUsageToClaude(map[string]any{
				"spend_control": map[string]any{"individual_limit": tt.input},
			})["extra_usage"].(map[string]any)
			if currency, _ := got["currency"].(string); currency != tt.currency ||
				got["monthly_limit"] != tt.limit || got["used_credits"] != tt.used || got["utilization"] != tt.utilization {
				t.Fatalf("extra_usage = %#v", got)
			}
		})
	}
}
