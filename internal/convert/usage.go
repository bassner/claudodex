package convert

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func CodexUsageToClaude(raw map[string]any) map[string]any {
	out := map[string]any{
		"five_hour":            nil,
		"seven_day":            nil,
		"seven_day_oauth_apps": nil,
		"seven_day_haiku":      nil,
		"seven_day_opus":       nil,
		"seven_day_fable":      nil,
		"seven_day_sonnet":     nil,
		"service_tier":         "standard",
		"extra_usage":          extraUsage(raw),
	}
	if rateLimit, _ := raw["rate_limit"].(map[string]any); rateLimit != nil {
		for _, key := range []string{"primary_window", "secondary_window"} {
			window, _ := rateLimit[key].(map[string]any)
			switch {
			case approxWindow(window, 5*time.Hour):
				out["five_hour"] = claudeRateLimit(window)
			case approxWindow(window, 7*24*time.Hour):
				out["seven_day"] = claudeRateLimit(window)
			}
		}
	}
	if limits, _ := raw["additional_rate_limits"].([]any); len(limits) > 0 {
		for _, item := range limits {
			limit, _ := item.(map[string]any)
			if limit == nil {
				continue
			}
			family := modelFamilyFromLimit(limit)
			if family == "" {
				continue
			}
			rateLimit, _ := limit["rate_limit"].(map[string]any)
			window := sevenDayWindow(rateLimit)
			if window == nil {
				continue
			}
			out["seven_day_"+family] = claudeRateLimit(window)
		}
	}
	return out
}

func sevenDayWindow(rateLimit map[string]any) map[string]any {
	for _, key := range []string{"primary_window", "secondary_window"} {
		window, _ := rateLimit[key].(map[string]any)
		if approxWindow(window, 7*24*time.Hour) {
			return window
		}
	}
	return nil
}

func approxWindow(window map[string]any, target time.Duration) bool {
	if window == nil {
		return false
	}
	seconds := number(window["limit_window_seconds"])
	if seconds <= 0 {
		return false
	}
	targetSeconds := target.Seconds()
	return math.Abs(seconds-targetSeconds) <= targetSeconds*0.05
}

func claudeRateLimit(window map[string]any) map[string]any {
	var resetsAt any
	if reset := int64(number(window["reset_at"])); reset > 0 {
		resetsAt = time.Unix(reset, 0).UTC().Format(time.RFC3339)
	}
	return map[string]any{
		"utilization": numberOrNil(window["used_percent"]),
		"resets_at":   resetsAt,
	}
}

func extraUsage(raw map[string]any) any {
	credits, hasCreditsObj := raw["credits"].(map[string]any)
	spend, hasSpendObj := raw["spend_control"].(map[string]any)
	hasCredits, _ := credits["has_credits"].(bool)
	if !hasCredits && !hasSpendObj && !hasCreditsObj {
		return nil
	}
	out := map[string]any{
		"is_enabled":    hasCredits || hasSpendObj,
		"monthly_limit": nil,
		"used_credits":  nil,
		"utilization":   nil,
	}
	limit := spend["individual_limit"]
	details, nested := limit.(map[string]any)
	if !nested {
		if amount, ok := spendAmount(limit); ok {
			out["monthly_limit"] = amount
		}
		return out
	}
	switch details["unit"] {
	case nil, "credit":
		if amount, ok := spendAmount(details["limit"]); ok {
			out["monthly_limit"] = amount
		}
	case "usd":
		// In Claude's usage response, currency identifies monetary amounts in
		// minor units. The historical JSON key used_credits also carries spend
		// in that currency when it is present.
		out["currency"] = "USD"
		for upstream, downstream := range map[string]string{"limit": "monthly_limit", "used": "used_credits"} {
			if amount, ok := spendAmount(details[upstream]); ok && amount <= math.MaxInt64/100 {
				out[downstream] = math.Round(amount * 100)
			}
		}
		if percent, ok := spendAmount(details["used_percent"]); ok {
			out["utilization"] = percent
		}
	}
	return out
}

func spendAmount(value any) (float64, bool) {
	var amount float64
	switch v := value.(type) {
	case string:
		var err error
		amount, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, false
		}
	case float64:
		amount = v
	case int:
		amount = float64(v)
	case int64:
		amount = float64(v)
	default:
		return 0, false
	}
	return amount, amount >= 0 && !math.IsInf(amount, 0)
}

func modelFamilyFromLimit(limit map[string]any) string {
	value := strings.ToLower(stringFromAny(limit["metered_feature"]) + " " + stringFromAny(limit["limit_name"]))
	tokens := make(map[string]bool)
	for _, token := range strings.FieldsFunc(value, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		tokens[token] = true
	}
	switch {
	case tokens["fable"], tokens["astra"]:
		return "fable"
	case tokens["opus"], tokens["sol"]:
		return "opus"
	case tokens["sonnet"], tokens["terra"]:
		return "sonnet"
	case tokens["haiku"], tokens["luna"], tokens["mini"]:
		return "haiku"
	default:
		return ""
	}
}

func numberOrNil(value any) any {
	n := number(value)
	if n == 0 && value == nil {
		return nil
	}
	return n
}

func number(value any) float64 {
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0
		}
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case jsonNumber:
		f, _ := strconv.ParseFloat(string(v), 64)
		return f
	}
	return 0
}

type jsonNumber string

func stringFromAny(value any) string {
	if s, _ := value.(string); s != "" {
		return s
	}
	return ""
}
