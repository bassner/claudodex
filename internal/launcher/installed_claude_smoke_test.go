package launcher

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bassner/claudodex/internal/auth"
	"github.com/bassner/claudodex/internal/convert"
	"github.com/bassner/claudodex/internal/modelcatalog"
	"github.com/bassner/claudodex/internal/modelconfig"
	"github.com/gorilla/websocket"
)

func TestInstalledClaudeLiveCodexModelEfforts(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	file, err := auth.EnsureLoggedIn(ctx, "", false)
	if err != nil {
		t.Fatalf("load fresh Claudodex auth: %v", err)
	}
	snapshot, err := ResolveCodexModels(ctx, Config{Version: "dev", Models: modelconfig.Default()}, file)
	if err != nil {
		t.Fatalf("fetch live Codex model metadata: %v", err)
	}
	if snapshot.FromCache {
		t.Fatal("installed model smoke requires a fresh authenticated model catalog")
	}
	if len(snapshot.Config.RequiredModels()) != 4 {
		t.Fatal("live catalog did not resolve four distinct model targets")
	}
	windows, _ := modelcatalog.AutoCompactWindows(snapshot.Models, snapshot.Config)
	wantEfforts := []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultracode", "auto"}
	for _, role := range []modelconfig.Family{modelconfig.FamilyHaiku, modelconfig.FamilySonnet, modelconfig.FamilyOpus, modelconfig.FamilyFable} {
		slug := snapshot.Config.Target(role)
		model, ok := catalogModel(snapshot.Models, slug)
		if !ok {
			t.Fatalf("live Codex model metadata missing %s", slug)
		}
		advertised := make([]string, 0, len(model.SupportedReasoningLevels))
		for _, entry := range model.SupportedReasoningLevels {
			advertised = append(advertised, entry.Effort)
		}
		t.Logf("role=%s target=%s context=%d max_context=%d auto_compact=%d effective_compact=%d effective_long_compact=%d summaries=%t default=%s efforts=%v",
			role, slug, model.ContextWindow, model.MaxContextWindow, model.AutoCompactTokenLimit, windows[slug], windows[modelconfig.WithLongContext(slug)], model.SupportsReasoningSummaries, model.DefaultReasoningLevel, advertised)
		levels := modelcatalog.OrdinaryReasoningLevels(model)
		for _, effort := range wantEfforts {
			mapped, err := convert.MapReasoningEffortForModel(model, effort, 0)
			if err != nil || !slices.Contains(levels, string(mapped)) {
				t.Fatalf("Claude effort %s maps to unadvertised %s level %s: %v", effort, slug, mapped, err)
			}
		}
		if mapped, err := convert.MapReasoningEffortForModel(model, "ultracode", 0); err != nil || string(mapped) != levels[len(levels)-1] {
			t.Fatalf("Claude ultracode maps to %s for %s, want highest advertised ordinary effort: %v", mapped, slug, err)
		}
	}
}

func TestInstalledClaudePrintSmokeWithFakeCodexUpstream(t *testing.T) {
	for _, route := range []struct{ requested, expected string }{
		{"claude-opus-5", "gpt-6.1-sol"}, {"sonnet", "gpt-6.1-terra"},
		{"haiku", "gpt-6-luna"}, {"fable", "gpt-6-astra"},
		{"inherited-provider", "gpt-6.1-sol"},
	} {
		t.Run(route.requested, func(t *testing.T) { installedClaudePrintSmokeWithFakeCodexUpstream(t, route.requested, route.expected) })
	}
}

func TestInstalledClaudeWebSocketSizeFallback(t *testing.T) {
	t.Setenv("CLAUDODEX_FORCE_CODEX_WEBSOCKET", "1")
	installedClaudePrintSmokeWithFakeCodexUpstream(t, "websocket-size-fallback", "gpt-6.1-sol")
}

func installedClaudePrintSmokeWithFakeCodexUpstream(t *testing.T, requested, expected string) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	if _, err := exec.LookPath("claude"); err != nil {
		t.Skipf("claude binary not available: %v", err)
	}

	home := t.TempDir()
	saveLauncherAuth(t, home)
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	settingsPath := filepath.Join(userHome, ".claude", "settings.json")
	if requested == "inherited-provider" {
		if err := os.MkdirAll(filepath.Dir(settingsPath), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(settingsPath, []byte(`{"model":"claude-Qwen/Qwen3.8-27B"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	debugPath := filepath.Join(t.TempDir(), "claude-debug.log")

	var upstreamRequests atomic.Int32
	var websocketRequests atomic.Int32
	var captured map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/codex/models" {
			_, _ = io.WriteString(w, `{"models":[{"slug":"gpt-6.1-sol","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true},{"slug":"gpt-6-astra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true},{"slug":"gpt-6.1-terra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true},{"slug":"gpt-6-luna","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true}]}`)
			return
		}
		if r.URL.Path != "/codex/responses" {
			t.Fatalf("unexpected upstream path %s", r.URL.Path)
		}
		upstreamRequests.Add(1)
		if requested == "websocket-size-fallback" && websocket.IsWebSocketUpgrade(r) {
			conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			if _, _, err := conn.ReadMessage(); err != nil {
				t.Error(err)
				return
			}
			websocketRequests.Add(1)
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseMessageTooBig, "message too big"), time.Now().Add(time.Second))
			return
		}
		if got := r.Header.Get("authorization"); got != "Bearer access-1" {
			t.Fatalf("authorization = %q", got)
		}
		if got := r.Header.Get("chatgpt-account-id"); got != "acc_123" {
			t.Fatalf("chatgpt-account-id = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("content-type", "text/event-stream")
		_, _ = w.Write([]byte(strings.Join([]string{
			`event: response.created`,
			`data: {"type":"response.created","response":{"id":"resp_smoke"}}`,
			``,
			`event: response.reasoning_summary_part.added`,
			`data: {"type":"response.reasoning_summary_part.added","item_id":"reasoning_smoke","output_index":0,"summary_index":0,"part":{"type":"summary_text","text":""}}`,
			``,
			`event: response.reasoning_summary_text.delta`,
			`data: {"type":"response.reasoning_summary_text.delta","item_id":"reasoning_smoke","output_index":0,"summary_index":0,"delta":"OpenAI summary smoke"}`,
			``,
			`event: response.reasoning_summary_part.added`,
			`data: {"type":"response.reasoning_summary_part.added","item_id":"reasoning_smoke","output_index":0,"summary_index":1,"part":{"type":"summary_text","text":""}}`,
			``,
			`event: response.reasoning_summary_text.delta`,
			`data: {"type":"response.reasoning_summary_text.delta","item_id":"reasoning_smoke","output_index":0,"summary_index":1,"delta":"**Second summary section****Third summary section**"}`,
			``,
			`event: response.output_item.added`,
			`data: {"type":"response.output_item.added","item":{"type":"message","id":"item_smoke"}}`,
			``,
			`event: response.output_text.delta`,
			`data: {"type":"response.output_text.delta","delta":"ok"}`,
			``,
			`event: response.output_item.done`,
			`data: {"type":"response.output_item.done","item":{"type":"message","id":"item_smoke","content":[{"type":"output_text","text":"ok"}]}}`,
			``,
			`event: response.completed`,
			`data: {"type":"response.completed","response":{"stop_reason":"stop","usage":{"input_tokens":2,"output_tokens":1}}}`,
			``,
			``,
		}, "\n")))
	}))
	defer upstream.Close()
	t.Setenv("CLAUDODEX_CODEX_BASE_URL", upstream.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	launchArgs := []string{
		"-p", "say ok",
		"--debug-file", debugPath,
		"--effort", "max",
		"--dangerously-skip-permissions",
		"--max-turns", "1",
		"--output-format", "stream-json",
		"--verbose",
		"--include-partial-messages",
	}
	if requested != "inherited-provider" {
		model := requested
		if requested == "websocket-size-fallback" {
			model = "opus"
		}
		launchArgs = append(launchArgs, "--model", model)
	}
	err := (ProcessLauncher{}).Launch(ctx, launchArgs, Config{
		Version:      "smoke",
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       &stderr,
		Home:         home,
		CodexBaseURL: upstream.URL,
	})
	if err != nil {
		t.Fatalf("launch failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	if upstreamRequests.Load() == 0 {
		t.Fatalf("fake Codex upstream was not called\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if requested == "websocket-size-fallback" && (websocketRequests.Load() != 1 || upstreamRequests.Load() != 2) {
		t.Fatalf("expected one rejected WebSocket generation then one HTTP generation; WS=%d total=%d", websocketRequests.Load(), upstreamRequests.Load())
	}
	if !strings.Contains(stdout.String(), "ok") {
		t.Fatalf("stdout did not include model output\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if strings.Count(stdout.String(), `"type":"thinking"`) < 3 || !strings.Contains(stdout.String(), `OpenAI summary smoke`) || !strings.Contains(stdout.String(), `**Second summary section**`) || !strings.Contains(stdout.String(), `**Third summary section**`) {
		t.Fatalf("installed Claude did not accept and expose separate native thinking blocks\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if strings.Contains(stderr.String(), "no verified UI patch") || strings.Contains(stderr.String(), "unpatched Claude Code UI") {
		t.Fatalf("installed Claude launched without its verified UI patch\nstderr:\n%s", stderr.String())
	}
	debugLog, _ := os.ReadFile(debugPath)
	if bytes.Contains(debugLog, []byte("Remote settings: Fetch attempt failed")) || bytes.Contains(debugLog, []byte("Remote settings: Fetch failed")) {
		t.Fatal("organization settings request failed; inspect isolated debug log")
	}
	if requested == "inherited-provider" {
		after, err := os.ReadFile(settingsPath)
		if err != nil || string(after) != `{"model":"claude-Qwen/Qwen3.8-27B"}` {
			t.Fatalf("foreign provider settings changed: %s, %v", after, err)
		}
	}

	if captured["model"] != expected {
		t.Fatalf("upstream model = %#v, want %s; request=%#v", captured["model"], expected, captured)
	}
	assertCapturedReasoningEffort(t, captured, "max")
	assertCapturedReasoningSummary(t, captured, "auto")
	if _, ok := captured["instructions"]; ok {
		t.Fatalf("installed Claude request retained removed top-level instructions field; request=%#v", captured)
	}
	instructions := ""
	if input, ok := captured["input"].([]any); ok && len(input) > 0 {
		if developer, ok := input[0].(map[string]any); ok && developer["role"] == "developer" {
			if content, ok := developer["content"].([]any); ok && len(content) > 0 {
				if text, ok := content[0].(map[string]any)["text"].(string); ok {
					instructions = text
				}
			}
		}
	}
	if !strings.Contains(instructions, "the follow-up after tool results must not greet again or restart the conversation") {
		t.Fatalf("installed Claude request is missing Claudodex same-turn greeting guard; instructions=%q request=%#v", instructions, captured)
	}
	if !strings.Contains(instructions, "perform that opening at most once per user-visible turn") {
		t.Fatalf("installed Claude request is missing Claudodex setup continuation guard; instructions=%q request=%#v", instructions, captured)
	}
	if !strings.Contains(instructions, "resolve symlinks first and operate on the real target path") {
		t.Fatalf("installed Claude request is missing Claudodex sidecar path guidance; instructions=%q request=%#v", instructions, captured)
	}
}

func TestInstalledClaudeUIPatchSmoke(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Skipf("claude binary not available: %v", err)
	}

	home := t.TempDir()
	claudeVersion, sourceSHA := requireInstalledClaudeUIPatch(t, claudePath)
	patched, claudeVersion, sourceSHA, err := preparePatchedClaude(context.Background(), home, claudePath, "smoke", modelconfig.Default())
	if err != nil {
		t.Fatalf("prepare patched installed Claude failed for version=%s sha=%s: %v", claudeVersion, sourceSHA, err)
	}
	if patched == claudePath {
		t.Fatalf("patched path = source path %q", patched)
	}
	data, err := os.ReadFile(patched)
	if err != nil {
		t.Fatal(err)
	}
	wants := []string{
		"Claudodex Info",
		"Thank you for using Claudodex!",
		"smoke using Claude Code v" + claudeVersion,
		"Set the AI model for Claudodex",
		"Codex Plan",
	}
	switch claudeVersion {
	case "2.1.337":
		wants = append(wants, "function UO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.336":
		wants = append(wants, "function tO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.334":
		wants = append(wants, "function EP(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.333":
		wants = append(wants, "function NI(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.332":
		wants = append(wants, "function dO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.331":
		wants = append(wants, "function Hx(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.330":
		wants = append(wants, "function CR(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.329":
		wants = append(wants, "function DA(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}")
	case "2.1.327":
		wants = append(wants, "function BC(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.326":
		wants = append(wants, "function lC(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.325":
		wants = append(wants, "function Xk(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.323":
		wants = append(wants, "function Ck(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.322":
		wants = append(wants, "function Fv(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.319":
		wants = append(wants, "function wR(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.318":
		wants = append(wants, "function eR(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.317":
		wants = append(wants, "function nA(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.316":
		wants = append(wants, "function jT(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.314":
		wants = append(wants, "function AT(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.296":
		wants = append(wants, "function KL(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.295":
		wants = append(wants, "function DL(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.294":
		wants = append(wants, "function DD(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.292":
		wants = append(wants, "function _D(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.291":
		wants = append(wants, "function qM(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.289":
		wants = append(wants, "function VH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.288":
		wants = append(wants, "function WH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.287":
		wants = append(wants, "function TH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.286":
		wants = append(wants, "function $H(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.284":
		wants = append(wants, "function xH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.283":
		wants = append(wants, "function mH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.282":
		wants = append(wants, "function RN(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.281":
		wants = append(wants, "function sN(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.278":
		wants = append(wants, "function XD(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.276":
		wants = append(wants, "function wD(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.274":
		wants = append(wants, "function XO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.273":
		wants = append(wants, "function aO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.263":
		wants = append(wants, "function RH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.261":
		wants = append(wants, "function RH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.260":
		wants = append(wants, "function TH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.259":
		wants = append(wants, "function p0(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.258":
		wants = append(wants, "function QH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.252":
		wants = append(wants, "function _H(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.251":
		wants = append(wants, "function gH(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.247":
		wants = append(wants, "function f(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.246":
		wants = append(wants, "function f(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.245":
		wants = append(wants, "function f(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.234":
		wants = append(wants, "function k1e(){return V.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.233":
		wants = append(wants, "function sYe(){return V.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.229":
		wants = append(wants, "function _8e(){return Q.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.228":
		wants = append(wants, "function cGe(){return X.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.227":
		wants = append(wants, "function f5e(){return re.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.226":
		wants = append(wants, "function eje(){return te.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.223":
		wants = append(wants, "function u9e(){return te.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.222":
		wants = append(wants, "function F4e(){return te.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.221":
		wants = append(wants, "function V4e(){return re.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.218":
		wants = append(wants, "function iFe(){return Z.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.219":
		wants = append(wants, "function q2e(){return Z.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	case "2.1.220":
		wants = append(wants, "function q2e(){return Z.CLAUDE_BRIDGE_OAUTH_TOKEN}")
	}
	for _, want := range wants {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("patched installed Claude missing %q for version=%s sha=%s", want, claudeVersion, sourceSHA)
		}
	}
	if claudeVersion == "2.1.216" || claudeVersion == "2.1.218" || claudeVersion == "2.1.219" || claudeVersion == "2.1.220" || claudeVersion == "2.1.221" || claudeVersion == "2.1.222" || claudeVersion == "2.1.223" || claudeVersion == "2.1.226" || claudeVersion == "2.1.227" || claudeVersion == "2.1.228" || claudeVersion == "2.1.229" || claudeVersion == "2.1.233" || claudeVersion == "2.1.234" || claudeVersion == "2.1.245" || claudeVersion == "2.1.246" || claudeVersion == "2.1.247" || claudeVersion == "2.1.251" || claudeVersion == "2.1.252" || claudeVersion == "2.1.258" || claudeVersion == "2.1.259" || claudeVersion == "2.1.260" || claudeVersion == "2.1.261" || claudeVersion == "2.1.263" || claudeVersion == "2.1.273" || claudeVersion == "2.1.274" || claudeVersion == "2.1.276" || claudeVersion == "2.1.278" || claudeVersion == "2.1.281" || claudeVersion == "2.1.282" || claudeVersion == "2.1.283" || claudeVersion == "2.1.284" || claudeVersion == "2.1.286" || claudeVersion == "2.1.287" || claudeVersion == "2.1.288" || claudeVersion == "2.1.289" || claudeVersion == "2.1.291" || claudeVersion == "2.1.292" || claudeVersion == "2.1.294" || claudeVersion == "2.1.295" || claudeVersion == "2.1.296" || claudeVersion == "2.1.314" || claudeVersion == "2.1.316" || claudeVersion == "2.1.317" || claudeVersion == "2.1.318" || claudeVersion == "2.1.319" || claudeVersion == "2.1.322" || claudeVersion == "2.1.323" || claudeVersion == "2.1.325" || claudeVersion == "2.1.326" || claudeVersion == "2.1.327" || claudeVersion == "2.1.329" || claudeVersion == "2.1.330" || claudeVersion == "2.1.331" || claudeVersion == "2.1.332" || claudeVersion == "2.1.333" || claudeVersion == "2.1.334" || claudeVersion == "2.1.336" || claudeVersion == "2.1.337" {
		normalizer := "function CDX216("
		pickerEnd := "function tAe("
		tierCall := `n("`
		tierCount := 3
		switch claudeVersion {
		case "2.1.337":
			tierCount = 4
			normalizer = "function CDX337("
			pickerEnd = "function Yn("
			tierCall = `m("`
		case "2.1.336":
			tierCount = 4
			normalizer = "function CDX336("
			pickerEnd = "function xw("
			tierCall = `r("`
		case "2.1.334":
			tierCount = 4
			normalizer = "function CDX334("
			pickerEnd = "function Sw("
			tierCall = `r("`
		case "2.1.333":
			tierCount = 4
			normalizer = "function CDX333("
			pickerEnd = "function pS("
			tierCall = `r("`
		case "2.1.332":
			tierCount = 4
			normalizer = "function CDX332("
			pickerEnd = "function V_("
			tierCall = `r("`
		case "2.1.331":
			tierCount = 4
			normalizer = "function CDX331("
			pickerEnd = "function sw("
			tierCall = `r("`
		case "2.1.330":
			tierCount = 4
			normalizer = "function CDX330("
			pickerEnd = "function qb("
			tierCall = `r("`
		case "2.1.329":
			tierCount = 4
			normalizer = "function CDX329("
			pickerEnd = "function PE("
			tierCall = `r("`
		case "2.1.327":
			tierCount = 4
			normalizer = "function CDX327("
			pickerEnd = "function vE("
			tierCall = `r("`
		case "2.1.326":
			tierCount = 4
			normalizer = "function CDX326("
			pickerEnd = "function TE("
			tierCall = `r("`
		case "2.1.325":
			tierCount = 4
			normalizer = "function CDX325("
			pickerEnd = "function lw("
			tierCall = `r("`
		case "2.1.323":
			tierCount = 4
			normalizer = "function CDX323("
			pickerEnd = "function rw("
			tierCall = `r("`
		case "2.1.322":
			tierCount = 4
			normalizer = "function CDX322("
			pickerEnd = "function hE("
			tierCall = `r("`
		case "2.1.319":
			tierCount = 4
			normalizer = "function CDX319("
			pickerEnd = "function ow("
			tierCall = `r("`
		case "2.1.318":
			tierCount = 4
			normalizer = "function CDX318("
			pickerEnd = "function Sb("
			tierCall = `r("`
		case "2.1.317":
			tierCount = 4
			normalizer = "function CDX317("
			pickerEnd = "function ab("
			tierCall = `r("`
		case "2.1.316":
			tierCount = 4
			normalizer = "function CDX316("
			pickerEnd = "function J_("
			tierCall = `r("`
		case "2.1.314":
			tierCount = 4
			normalizer = "function CDX314("
			pickerEnd = "function X_("
			tierCall = `r("`
		case "2.1.296":
			normalizer = "function CDX296("
			pickerEnd = "function mb("
			tierCall = `r("`
		case "2.1.295":
			normalizer = "function CDX295("
			pickerEnd = "function ig("
			tierCall = `r("`
		case "2.1.294":
			normalizer = "function CDX294("
			pickerEnd = "function GJ("
			tierCall = `r("`
		case "2.1.292":
			normalizer = "function CDX292("
			pickerEnd = "function K3("
			tierCall = `r("`
		case "2.1.291":
			normalizer = "function CDX291("
			pickerEnd = "function xJ("
			tierCall = `r("`
		case "2.1.289":
			normalizer = "function CDX289("
			pickerEnd = "function UJ("
			tierCall = `r("`
		case "2.1.288":
			normalizer = "function CDX288("
			pickerEnd = "function X8("
			tierCall = `r("`
		case "2.1.287":
			normalizer = "function CDX287("
			pickerEnd = "function s8("
			tierCall = `r("`
		case "2.1.286":
			normalizer = "function CDX286("
			pickerEnd = "function t3("
			tierCall = `r("`
		case "2.1.284":
			normalizer = "function CDX284("
			pickerEnd = "function d2("
			tierCall = `r("`
		case "2.1.283":
			normalizer = "function CDX283("
			pickerEnd = "function Yr("
			tierCall = `r("`
		case "2.1.282":
			normalizer = "function CDX282("
			pickerEnd = "function zr("
			tierCall = `r("`
		case "2.1.281":
			normalizer = "function CDX281("
			pickerEnd = "function or("
			tierCall = `r("`
		case "2.1.278":
			normalizer = "function CDX278("
			pickerEnd = "function lS("
			tierCall = `r("`
		case "2.1.276":
			normalizer = "function CDX276("
			pickerEnd = "function BC("
			tierCall = `r("`
		case "2.1.274":
			normalizer = "function CDX274("
			pickerEnd = "function Kx("
			tierCall = `r("`
		case "2.1.273":
			normalizer = "function CDX273("
			pickerEnd = "function yR("
			tierCall = `r("`
		case "2.1.263":
			normalizer = "function CDX263("
			pickerEnd = "function lto("
			tierCall = `r("`
		case "2.1.261":
			normalizer = "function CDX261("
			pickerEnd = "function rto("
			tierCall = `r("`
		case "2.1.260":
			normalizer = "function CDX260("
			pickerEnd = "function dQr("
			tierCall = `r("`
		case "2.1.259":
			normalizer = "function CDX259("
			pickerEnd = "function _ro("
			tierCall = `r("`
		case "2.1.258":
			normalizer = "function CDX258("
			pickerEnd = "function X9r("
			tierCall = `r("`
		case "2.1.252":
			normalizer = "function CDX252("
			pickerEnd = "function S("
		case "2.1.251":
			normalizer = "function CDX251("
			pickerEnd = "function S("
		case "2.1.247":
			normalizer = "function CDX247("
			pickerEnd = "function h("
		case "2.1.246":
			normalizer = "function CDX246("
			pickerEnd = "function h("
		case "2.1.245":
			normalizer = "function CDX245("
			pickerEnd = "function h("
		case "2.1.234":
			normalizer = "function CDX234("
			pickerEnd = "function GOe("
		case "2.1.233":
			normalizer = "function CDX233("
			pickerEnd = "function UPe("
		case "2.1.229":
			normalizer = "function CDX229("
			pickerEnd = "function lxe("
		case "2.1.228":
			normalizer = "function CDX228("
			pickerEnd = "function ixe("
		case "2.1.227":
			normalizer = "function CDX227("
			pickerEnd = "function bAe("
		case "2.1.226":
			normalizer = "function CDX226("
			pickerEnd = "function Kwe("
		case "2.1.223":
			normalizer = "function CDX223("
			pickerEnd = "function Cve("
		case "2.1.222":
			normalizer = "function CDX222("
			pickerEnd = "function QTe("
		case "2.1.221":
			normalizer = "function CDX221("
			pickerEnd = "function wTe("
		case "2.1.218":
			normalizer = "function CDX218("
			pickerEnd = "function vRe("
		case "2.1.219":
			normalizer = "function CDX219("
			pickerEnd = "function Fye("
		case "2.1.220":
			normalizer = "function CDX220("
			pickerEnd = "function Fye("
		}
		pickerStart := bytes.Index(data, []byte(normalizer))
		if pickerStart < 0 {
			t.Fatalf("patched installed Claude missing %s model picker normalizer", claudeVersion)
		}
		pickerEndRel := bytes.Index(data[pickerStart:], []byte(pickerEnd))
		if pickerEndRel < 0 {
			t.Fatalf("patched installed Claude missing %s model picker end marker", claudeVersion)
		}
		picker := data[pickerStart : pickerStart+pickerEndRel]
		if tiers := bytes.Count(picker, []byte(tierCall)); tiers != tierCount {
			t.Fatalf("patched installed Claude picker tier count = %d, want %d", tiers, tierCount)
		}
		for _, want := range []string{tierCall + `opus",`, tierCall + `sonnet",`, tierCall + `haiku",`, "gpt-6.1-sol", "gpt-6.1-terra", "gpt-6-luna"} {
			if !bytes.Contains(picker, []byte(want)) {
				t.Fatalf("patched installed Claude picker missing %q", want)
			}
		}
		forbiddenMarkers := []string{"fable", "Fable", "mythos", "Mythos", "ANTHROPIC_DEFAULT_FABLE_MODEL"}
		if claudeVersion == "2.1.314" || claudeVersion == "2.1.316" || claudeVersion == "2.1.317" || claudeVersion == "2.1.318" || claudeVersion == "2.1.319" || claudeVersion == "2.1.322" || claudeVersion == "2.1.323" || claudeVersion == "2.1.325" || claudeVersion == "2.1.326" || claudeVersion == "2.1.327" || claudeVersion == "2.1.329" || claudeVersion == "2.1.330" || claudeVersion == "2.1.331" || claudeVersion == "2.1.332" || claudeVersion == "2.1.333" || claudeVersion == "2.1.334" || claudeVersion == "2.1.336" || claudeVersion == "2.1.337" {
			forbiddenMarkers = []string{"mythos", "Mythos"}
			if !bytes.Contains(picker, []byte(tierCall+`fable",`)) || !bytes.Contains(picker, []byte(modelconfig.DefaultFableModel)) {
				t.Fatal("Fable/Astra picker option missing")
			}
		}
		for _, forbidden := range forbiddenMarkers {
			if bytes.Contains(picker, []byte(forbidden)) {
				t.Fatalf("patched installed Claude picker retained forbidden fourth-tier marker %q", forbidden)
			}
		}
	}
	versionOutput, err := exec.Command(patched, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("patched installed Claude did not launch: %v\noutput:\n%s", err, versionOutput)
	}
	if !bytes.Contains(versionOutput, []byte(claudeVersion)) {
		t.Fatalf("patched installed Claude version output = %q, want version %s", versionOutput, claudeVersion)
	}
	for _, parseFailure := range []string{"Bun", "SyntaxError", "JavaScript parse error"} {
		if bytes.Contains(versionOutput, []byte(parseFailure)) {
			t.Fatalf("patched installed Claude reported parse failure %q: %s", parseFailure, versionOutput)
		}
	}
	if runtime.GOOS == "darwin" {
		if output, err := exec.Command("codesign", "--verify", "--deep", "--strict", "--verbose=2", patched).CombinedOutput(); err != nil {
			t.Fatalf("patched installed Claude has invalid code signature: %v\noutput:\n%s", err, output)
		}
		signatureOutput, err := exec.Command("codesign", "-dvv", patched).CombinedOutput()
		if err != nil {
			t.Fatalf("could not inspect patched installed Claude signature: %v\noutput:\n%s", err, signatureOutput)
		}
		if !bytes.Contains(signatureOutput, []byte("Signature=adhoc")) {
			t.Fatalf("patched installed Claude signature is not ad-hoc:\n%s", signatureOutput)
		}
	}
	var brandingReplacements []claude209UIBrandingReplacement
	switch claudeVersion {
	case "2.1.337":
		brandingReplacements = claude337UIBrandingReplacements
	case "2.1.336":
		brandingReplacements = claude336UIBrandingReplacements
	case "2.1.334":
		brandingReplacements = claude334UIBrandingReplacements
	case "2.1.333":
		brandingReplacements = claude333UIBrandingReplacements
	case "2.1.332":
		brandingReplacements = claude332UIBrandingReplacements
	case "2.1.331":
		brandingReplacements = claude331UIBrandingReplacements
	case "2.1.330":
		brandingReplacements = claude330UIBrandingReplacements
	case "2.1.329":
		brandingReplacements = claude329UIBrandingReplacements
	case "2.1.327":
		brandingReplacements = claude327UIBrandingReplacements
	case "2.1.326":
		brandingReplacements = claude326UIBrandingReplacements
	case "2.1.325":
		brandingReplacements = claude325UIBrandingReplacements
	case "2.1.323":
		brandingReplacements = claude323UIBrandingReplacements
	case "2.1.322":
		brandingReplacements = claude322UIBrandingReplacements
	case "2.1.319":
		brandingReplacements = claude319UIBrandingReplacements
	case "2.1.318":
		brandingReplacements = claude318UIBrandingReplacements
	case "2.1.317":
		brandingReplacements = claude317UIBrandingReplacements
	case "2.1.316":
		brandingReplacements = claude316UIBrandingReplacements
	case "2.1.314":
		brandingReplacements = claude314UIBrandingReplacements
	case "2.1.296":
		brandingReplacements = claude296UIBrandingReplacements
	case "2.1.295":
		brandingReplacements = claude295UIBrandingReplacements
	case "2.1.294":
		brandingReplacements = claude294UIBrandingReplacements
	case "2.1.289":
		brandingReplacements = claude289UIBrandingReplacements
	case "2.1.288":
		brandingReplacements = claude288UIBrandingReplacements
	case "2.1.287":
		brandingReplacements = claude287UIBrandingReplacements
	case "2.1.286":
		brandingReplacements = claude286UIBrandingReplacements
	case "2.1.284":
		brandingReplacements = claude284UIBrandingReplacements
	case "2.1.283":
		brandingReplacements = claude283UIBrandingReplacements
	case "2.1.282":
		brandingReplacements = claude282UIBrandingReplacements
	case "2.1.281":
		brandingReplacements = claude281UIBrandingReplacements
	case "2.1.278":
		brandingReplacements = claude278UIBrandingReplacements
	case "2.1.276":
		brandingReplacements = claude276UIBrandingReplacements
	case "2.1.274":
		brandingReplacements = claude274UIBrandingReplacements
	case "2.1.273":
		brandingReplacements = claude273UIBrandingReplacements
	case "2.1.263":
		brandingReplacements = claude263UIBrandingReplacements
	case "2.1.261":
		brandingReplacements = claude261UIBrandingReplacements
	case "2.1.260":
		brandingReplacements = claude260UIBrandingReplacements
	case "2.1.259":
		brandingReplacements = claude259UIBrandingReplacements
	case "2.1.258":
		brandingReplacements = claude258UIBrandingReplacements
	case "2.1.252":
		brandingReplacements = claude252UIBrandingReplacements
	case "2.1.251":
		brandingReplacements = claude251UIBrandingReplacements
	case "2.1.247":
		brandingReplacements = claude247UIBrandingReplacements
	case "2.1.246":
		brandingReplacements = claude246UIBrandingReplacements
	case "2.1.245":
		brandingReplacements = claude245UIBrandingReplacements
	case "2.1.234":
		brandingReplacements = claude234UIBrandingReplacements
	case "2.1.233":
		brandingReplacements = claude233UIBrandingReplacements
	case "2.1.229":
		brandingReplacements = claude229UIBrandingReplacements
	case "2.1.228":
		brandingReplacements = claude228UIBrandingReplacements
	case "2.1.227":
		brandingReplacements = claude227UIBrandingReplacements
	case "2.1.226":
		brandingReplacements = claude226UIBrandingReplacements
	case "2.1.223":
		brandingReplacements = claude223UIBrandingReplacements
	case "2.1.222":
		brandingReplacements = claude222UIBrandingReplacements
	case "2.1.221":
		brandingReplacements = claude221UIBrandingReplacements
	case "2.1.209":
		brandingReplacements = claude209UIBrandingReplacements
	case "2.1.211":
		brandingReplacements = claude211UIBrandingReplacements
	case "2.1.212":
		brandingReplacements = claude212UIBrandingReplacements
	case "2.1.216":
		brandingReplacements = claude216UIBrandingReplacements
	case "2.1.218":
		brandingReplacements = claude218UIBrandingReplacements
	case "2.1.219":
		brandingReplacements = claude219UIBrandingReplacements
	case "2.1.220":
		brandingReplacements = claude220UIBrandingReplacements
	}
	for _, replacement := range brandingReplacements {
		if bytes.Contains(data, []byte(replacement.old)) {
			t.Fatalf("patched installed Claude retained %q for version=%s sha=%s", replacement.old, claudeVersion, sourceSHA)
		}
		if !bytes.Contains(data, []byte(replacement.replacement)) {
			t.Fatalf("patched installed Claude missing %q for version=%s sha=%s", replacement.replacement, claudeVersion, sourceSHA)
		}
	}
}

func installedClaudeTargetsCoveredByLaterTest(version, target string) bool {
	order := map[string]int{
		"2.1.220": 0,
		"2.1.221": 1,
		"2.1.222": 2,
		"2.1.223": 3,
		"2.1.226": 4,
		"2.1.227": 5,
		"2.1.228": 6,
		"2.1.229": 7,
		"2.1.233": 8,
		"2.1.234": 9,
		"2.1.245": 10,
		"2.1.246": 11,
		"2.1.247": 12,
		"2.1.251": 13,
		"2.1.252": 14,
		"2.1.258": 15,
		"2.1.259": 16,
		"2.1.260": 17,
		"2.1.261": 18,
		"2.1.263": 19,
		"2.1.273": 20,
		"2.1.274": 21,
		"2.1.276": 22,
		"2.1.278": 23,
		"2.1.281": 24,
		"2.1.282": 25,
		"2.1.283": 26,
		"2.1.284": 27,
		"2.1.286": 28,
		"2.1.287": 29,
		"2.1.288": 30,
		"2.1.289": 31,
		"2.1.291": 32,
		"2.1.292": 33,
		"2.1.294": 34,
		"2.1.295": 35,
		"2.1.296": 36,
		"2.1.314": 37,
		"2.1.316": 38,
		"2.1.317": 39,
		"2.1.318": 40,
		"2.1.319": 41,
		"2.1.322": 42,
		"2.1.323": 43,
		"2.1.325": 44,
		"2.1.326": 45,
		"2.1.327": 46,
		"2.1.329": 47,
		"2.1.330": 48,
		"2.1.331": 49,
		"2.1.332": 50,
		"2.1.333": 51,
		"2.1.334": 52,
		"2.1.336": 53,
		"2.1.337": 54,
	}
	return order[version] > order[target]
}

func TestArchivedClaude220PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Skipf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.220" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.220") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}

	transformations := []struct {
		name  string
		apply func([]byte) bool
	}{
		{"logo", func(data []byte) bool { return patchLogoDisplayDataFunction_2_1_220(data, "test", "2.1.220") }},
		{"whats-new", patchWhatsNewFeedFunction_2_1_220},
		{"usage", patchUsageFetchFunction_2_1_220},
		{"model-options", patchModelPickerOptions_2_1_220},
		{"model-extra-options", patchModelPickerExtraOptions_2_1_220},
		{"model-selection", patchModelPickerSelectionValue_2_1_220},
		{"agent-model-validator", patchAgentModelValidator_2_1_220},
		{"fast-mode-gate", func(data []byte) bool {
			return replaceFirstFixed(data, `function El(){if(xn()!=="firstParty")return!1;return!Z.CLAUDE_CODE_DISABLE_FAST_MODE}`, `function El(){return!Z.CLAUDE_CODE_DISABLE_FAST_MODE}`)
		}},
		{"fast-mode-name", func(data []byte) bool {
			return replaceFirstFixed(data, `function pq(){return"Opus 5"}`, `function pq(){return"Codex"}`)
		}},
		{"fast-mode-model", func(data []byte) bool {
			return replaceFirstFixed(data, `function jkt(){return"opus"+(YM()?"[1m]":"")}`, `function jkt(){return"opus"}`)
		}},
		{"fast-mode-support", func(data []byte) bool {
			return replaceFirstFixed(data, `function fE(e){if(!El())return!1;let t=e??ZN(),r=Ei(t);if(LN(lo(r),"fast_mode"))return!0;let n=r.toLowerCase();return n.includes("opus-4-7")||n.includes("opus-4-8")||n.includes("opus-5")}`, `function fE(e){return El()}`)
		}},
		{"fast-mode-pricing", patchFastModePricing_2_1_220},
		{"context-warning", patchContextWarningHint_2_1_220},
		{"resume-hints", patchResumeCommandHints_2_1_220},
		{"compact-progress", patchCompactProgressCurve_2_1_220},
		{"remote-control", patchRemoteControlRuntimeFunctions_2_1_220},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude220UIBrandingReplacements)
		}},
	}
	for _, transformation := range transformations {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.220", transformation.name)
			}
		})
	}
	for _, replacement := range claude220UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude221PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.221" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.221") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}

	transformations := []struct {
		name  string
		apply func([]byte) bool
	}{
		{"logo", func(data []byte) bool { return patchLogoDisplayDataFunction_2_1_221(data, "test", "2.1.221") }},
		{"whats-new", patchWhatsNewFeedFunction_2_1_221},
		{"usage", patchUsageFetchFunction_2_1_221},
		{"model-options", patchModelPickerOptions_2_1_221},
		{"model-extra-options", patchModelPickerExtraOptions_2_1_221},
		{"model-selection", patchModelPickerSelectionValue_2_1_221},
		{"agent-model-validator", patchAgentModelValidator_2_1_221},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_221},
		{"fast-mode-pricing", patchFastModePricing_2_1_221},
		{"context-warning", patchContextWarningHint_2_1_221},
		{"resume-hints", patchResumeCommandHints_2_1_221},
		{"compact-progress", patchCompactProgressCurve_2_1_221},
		{"remote-control", patchRemoteControlRuntimeFunctions_2_1_221},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude221UIBrandingReplacements)
		}},
	}
	for _, transformation := range transformations {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.221", transformation.name)
			}
		})
	}
	for _, replacement := range claude221UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude222PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.222" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.222") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.222", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}

	transformations := []struct {
		name  string
		apply func([]byte) bool
	}{
		{"logo", func(data []byte) bool { return patchLogoDisplayDataFunction_2_1_222(data, "test", "2.1.222") }},
		{"whats-new", patchWhatsNewFeedFunction_2_1_222},
		{"usage", patchUsageFetchFunction_2_1_222},
		{"model-options", patchModelPickerOptions_2_1_222},
		{"model-extra-options", patchModelPickerExtraOptions_2_1_222},
		{"model-selection", patchModelPickerSelectionValue_2_1_222},
		{"agent-model-validator", patchAgentModelValidator_2_1_222},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_222},
		{"fast-mode-pricing", patchFastModePricing_2_1_222},
		{"context-warning", patchContextWarningHint_2_1_222},
		{"resume-hints", patchResumeCommandHints_2_1_222},
		{"compact-progress", patchCompactProgressCurve_2_1_222},
		{"remote-control", patchRemoteControlRuntimeFunctions_2_1_222},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude222UIBrandingReplacements)
		}},
	}
	for _, transformation := range transformations {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.222", transformation.name)
			}
		})
	}
	for _, replacement := range claude222UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude223PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.223" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.223") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.223", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}

	transformations := []struct {
		name  string
		apply func([]byte) bool
	}{
		{"logo", func(data []byte) bool { return patchLogoDisplayDataFunction_2_1_223(data, "test", "2.1.223") }},
		{"whats-new", patchWhatsNewFeedFunction_2_1_223},
		{"usage", patchUsageFetchFunction_2_1_223},
		{"model-options", patchModelPickerOptions_2_1_223},
		{"model-extra-options", patchModelPickerExtraOptions_2_1_223},
		{"model-selection", patchModelPickerSelectionValue_2_1_223},
		{"agent-model-validator", patchAgentModelValidator_2_1_223},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_223},
		{"fast-mode-pricing", patchFastModePricing_2_1_223},
		{"context-warning", patchContextWarningHint_2_1_223},
		{"resume-hints", patchResumeCommandHints_2_1_223},
		{"compact-progress", patchCompactProgressCurve_2_1_223},
		{"remote-control", patchRemoteControlRuntimeFunctions_2_1_223},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude223UIBrandingReplacements)
		}},
	}
	for _, transformation := range transformations {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.223", transformation.name)
			}
		})
	}
	for _, replacement := range claude223UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude226PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.226" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.226") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.226", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude226Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.226", transformation.name)
			}
		})
	}
	for _, replacement := range claude226UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude227PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.227" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.227") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.227", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude227Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.227", transformation.name)
			}
		})
	}
	for _, replacement := range claude227UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude228PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.228" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.228") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.228", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude228Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.228", transformation.name)
			}
		})
	}
	for _, replacement := range claude228UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude229PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.229" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.229") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.229", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude229Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.229", transformation.name)
			}
		})
	}
	for _, replacement := range claude229UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude233PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.233" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.233") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.233", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude233Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.233", transformation.name)
			}
		})
	}
	for _, replacement := range claude233UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude234PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.234" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.234") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.234", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude234Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.234", transformation.name)
			}
		})
	}
	for _, replacement := range claude234UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude245PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.245" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.245") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude245Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.245", transformation.name)
			}
		})
	}
	for _, replacement := range claude245UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude246PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.246" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.246") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude246Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.246", transformation.name)
			}
		})
	}
	for _, replacement := range claude246UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude247PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.247" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.247") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.247", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude247Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.247", transformation.name)
			}
		})
	}
	for _, replacement := range claude247UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude251PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.251" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.251") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.251", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude251Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.251", transformation.name)
			}
		})
	}
	for _, replacement := range claude251UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude252PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.252" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.252") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude252Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.252", transformation.name)
			}
		})
	}
	for _, replacement := range claude252UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
}

func TestArchivedClaude258PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.258" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.258") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.258", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, transformation := range claude258Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.258", transformation.name)
			}
		})
	}
	for _, transformation := range claude258RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.258", transformation.name)
			}
		})
	}
	for _, target := range []struct {
		value string
		want  int
	}{
		{"\nResume this session with:\nclaude ", 2},
		{"Previous session saved \\xB7 resume with: claude --resume ", 1},
		{"Run claude --continue or claude --resume to resume a conversation", 2},
		{"Run claude --resume to pick a session, or start a new one.", 2},
	} {
		if got := bytes.Count(source, []byte(target.value)); got != target.want {
			t.Errorf("resume target count for %q = %d, want %d", target.value, got, target.want)
		}
	}
	for _, replacement := range claude258UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), []byte("function fHe(){let l=a.DEMO_VERSION??"), []byte("function fHe(){let l=MISSING_TARGET??"), 1)
		if applyClaudeUIPatches_2_1_258(broken, "test", "2.1.258", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude259PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.259" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.259") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.259", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude259SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude259SHA)
	}
	for _, transformation := range claude259Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.259", transformation.name)
			}
		})
	}
	for _, transformation := range claude259RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.259", transformation.name)
			}
		})
	}
	for _, replacement := range claude259UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), []byte("function x0e(){let l=a.DEMO_VERSION??"), []byte("function x0e(){let l=MISSING_TARGET??"), 1)
		if applyClaudeUIPatches_2_1_259(broken, "test", "2.1.259", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude260PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.260" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.260") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.260", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude260SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude260SHA)
	}
	for _, transformation := range claude260Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.260", transformation.name)
			}
		})
	}
	for _, transformation := range claude260RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.260", transformation.name)
			}
		})
	}
	for _, replacement := range claude260UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), []byte("function Lxe(){let l=a.DEMO_VERSION??"), []byte("function Lxe(){let l=MISSING_TARGET??"), 1)
		if applyClaudeUIPatches_2_1_260(broken, "test", "2.1.260", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude261PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.261" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.261") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.261", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude261SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude261SHA)
	}
	for _, transformation := range claude261Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.261", transformation.name)
			}
		})
	}
	for _, transformation := range claude261RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.261", transformation.name)
			}
		})
	}
	for _, replacement := range claude261UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), []byte("function PHe(){let l=a.DEMO_VERSION??"), []byte("function PHe(){let l=MISSING_TARGET??"), 1)
		if applyClaudeUIPatches_2_1_261(broken, "test", "2.1.261", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude263PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.263" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.263") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.263", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude263SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude263SHA)
	}
	for _, transformation := range claude263Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.263", transformation.name)
			}
		})
	}
	for _, transformation := range claude263RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.263", transformation.name)
			}
		})
	}
	for _, replacement := range claude263UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), []byte("function PHe(){let l=a.DEMO_VERSION??"), []byte("function PHe(){let l=MISSING_TARGET??"), 1)
		if applyClaudeUIPatches_2_1_263(broken, "test", "2.1.263", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude273PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.273" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.273") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.273", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude273SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude273SHA)
	}
	for _, transformation := range claude273Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.273", transformation.name)
			}
		})
	}
	for _, transformation := range claude273RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.273", transformation.name)
			}
		})
	}
	for _, replacement := range claude273UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), []byte("function Z$e(){let l=a.DEMO_VERSION??"), []byte("function Z$e(){let l=MISSING_TARGET??"), 1)
		if applyClaudeUIPatches_2_1_273(broken, "test", "2.1.273", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude274PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.274" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.274") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.274", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude274SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude274SHA)
	}
	for _, transformation := range claude274Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.274", transformation.name)
			}
		})
	}
	for _, transformation := range claude274RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.274", transformation.name)
			}
		})
	}
	for _, replacement := range claude274UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude274RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_274(broken, "test", "2.1.274", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestArchivedClaude276PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.276" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.276") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.276", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude276SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude276SHA)
	}
	for _, transformation := range claude276Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.276", transformation.name)
			}
		})
	}
	for _, transformation := range claude276RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.276", transformation.name)
			}
		})
	}
	for _, replacement := range claude276UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude276RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_276(broken, "test", "2.1.276", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude278PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.278" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.278") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.278", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude278SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude278SHA)
	}
	for _, transformation := range claude278Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.278", transformation.name)
			}
		})
	}
	for _, transformation := range claude278RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.278", transformation.name)
			}
		})
	}
	for _, replacement := range claude278UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude278RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_278(broken, "test", "2.1.278", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude281PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.281" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.281") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.281", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude281SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude281SHA)
	}
	for _, transformation := range claude281Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.281", transformation.name)
			}
		})
	}
	for _, transformation := range claude281RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.281", transformation.name)
			}
		})
	}
	for _, replacement := range claude281UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude281RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_281(broken, "test", "2.1.281", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude282PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.282" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.282") {
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.282", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude282SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude282SHA)
	}
	for _, transformation := range claude282Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.282", transformation.name)
			}
		})
	}
	for _, transformation := range claude282RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.282", transformation.name)
			}
		})
	}
	for _, replacement := range claude282UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude282RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_282(broken, "test", "2.1.282", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude283PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.283" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.283") {
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.283", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude283SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude283SHA)
	}
	for _, transformation := range claude283Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.283", transformation.name)
			}
		})
	}
	for _, transformation := range claude283RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.283", transformation.name)
			}
		})
	}
	for _, replacement := range claude283UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude283RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_283(broken, "test", "2.1.283", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude284PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.284" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.284") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.284", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude284SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude284SHA)
	}
	for _, transformation := range claude284Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.284", transformation.name)
			}
		})
	}
	for _, transformation := range claude284RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.284", transformation.name)
			}
		})
	}
	for _, replacement := range claude284UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude284RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_284(broken, "test", "2.1.284", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude286PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.286" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.286") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.286", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude286SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude286SHA)
	}
	for _, transformation := range claude286Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.286", transformation.name)
			}
		})
	}
	for _, transformation := range claude286RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.286", transformation.name)
			}
		})
	}
	for _, replacement := range claude286UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude286RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_286(broken, "test", "2.1.286", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude287PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.287" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.287") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.287", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude287SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude287SHA)
	}
	for _, transformation := range claude287Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.287", transformation.name)
			}
		})
	}
	for _, transformation := range claude287RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.287", transformation.name)
			}
		})
	}
	for _, replacement := range claude287UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude287RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_287(broken, "test", "2.1.287", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude288PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.288" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.288") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.288", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude288SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude288SHA)
	}
	for _, transformation := range claude288Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.288", transformation.name)
			}
		})
	}
	for _, transformation := range claude288RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.288", transformation.name)
			}
		})
	}
	for _, replacement := range claude288UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude288RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_288(broken, "test", "2.1.288", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude289PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.289" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.289") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.289", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude289SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude289SHA)
	}
	for _, transformation := range claude289Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.289", transformation.name)
			}
		})
	}
	for _, transformation := range claude289RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.289", transformation.name)
			}
		})
	}
	for _, replacement := range claude289UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude289RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_289(broken, "test", "2.1.289", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude291PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.291" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.291") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.291", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude291SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude291SHA)
	}
	for _, transformation := range claude291Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.291", transformation.name)
			}
		})
	}
	for _, transformation := range claude291RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.291", transformation.name)
			}
		})
	}
	for _, replacement := range claude291UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude291RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_291(broken, "test", "2.1.291", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude292PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.292" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.292") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.292", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude292SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude292SHA)
	}
	for _, transformation := range claude292Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.292", transformation.name)
			}
		})
	}
	for _, transformation := range claude292RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.292", transformation.name)
			}
		})
	}
	for _, replacement := range claude292UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude292RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_292(broken, "test", "2.1.292", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude294PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.294" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.294") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude294SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude294SHA)
	}
	for _, transformation := range claude294Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.294", transformation.name)
			}
		})
	}
	for _, transformation := range claude294RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.294", transformation.name)
			}
		})
	}
	for _, replacement := range claude294UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude294RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_294(broken, "test", "2.1.294", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude296PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.296" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.296") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.296", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude296SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude296SHA)
	}
	for _, transformation := range claude296Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.296", transformation.name)
			}
		})
	}
	for _, transformation := range claude296RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.296", transformation.name)
			}
		})
	}
	for _, replacement := range claude296UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude296RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_296(broken, "test", "2.1.296", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude314PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.314" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.314") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.314", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude314SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude314SHA)
	}
	for _, transformation := range claude314Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.314", transformation.name)
			}
		})
	}
	for _, transformation := range claude314RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.314", transformation.name)
			}
		})
	}
	for _, replacement := range claude314UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude314RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_314(broken, "test", "2.1.314", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude316PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.316" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.316") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.316", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude316SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude316SHA)
	}
	for _, transformation := range claude316Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.316", transformation.name)
			}
		})
	}
	for _, transformation := range claude316RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.316", transformation.name)
			}
		})
	}
	for _, replacement := range claude316UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude316RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_316(broken, "test", "2.1.316", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude317PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.317" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.317") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.317", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.317 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude317SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude317SHA)
	}
	for _, transformation := range claude317Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.317", transformation.name)
			}
		})
	}
	for _, transformation := range claude317RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.317", transformation.name)
			}
		})
	}
	for _, replacement := range claude317UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude317RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_317(broken, "test", "2.1.317", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude318PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.318" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.318") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.318", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.318 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude318SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude318SHA)
	}
	for _, transformation := range claude318Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.318", transformation.name)
			}
		})
	}
	for _, transformation := range claude318RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.318", transformation.name)
			}
		})
	}
	for _, replacement := range claude318UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude318RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_318(broken, "test", "2.1.318", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}
func TestInstalledClaude319PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.319" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.319") {
			t.Log("targets covered by the installed version-specific test")
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.319", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.319 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude319SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude319SHA)
	}
	for _, transformation := range claude319Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.319", transformation.name)
			}
		})
	}
	for _, transformation := range claude319RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.319", transformation.name)
			}
		})
	}
	for _, replacement := range claude319UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude319RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_319(broken, "test", "2.1.319", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude322PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.322" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.322") {
			t.Log("targets covered by the installed version-specific test")
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.322", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.322 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude322SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude322SHA)
	}
	for _, transformation := range claude322Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.322", transformation.name)
			}
		})
	}
	for _, transformation := range claude322RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.322", transformation.name)
			}
		})
	}
	for _, replacement := range claude322UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude322RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_322(broken, "test", "2.1.322", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude323PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.323" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.323") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.323", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.323 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude323SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude323SHA)
	}
	for _, transformation := range claude323Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.323", transformation.name)
			}
		})
	}
	for _, transformation := range claude323RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.323", transformation.name)
			}
		})
	}
	for _, replacement := range claude323UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude323RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_323(broken, "test", "2.1.323", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude325PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.325" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.325") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.325", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.325 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude325SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude325SHA)
	}
	for _, transformation := range claude325Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.325", transformation.name)
			}
		})
	}
	for _, transformation := range claude325RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.325", transformation.name)
			}
		})
	}
	for _, replacement := range claude325UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude325RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_325(broken, "test", "2.1.325", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude326PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.326" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.326") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want 2.1.326", version)
	}
	for name, check := range map[string]func(context.Context, string) bool{
		"settings":           claudeFastModeSettingsFallbackRequired,
		"picker-args":        claudeThreeTierPickerArgsRequired,
		"source-picker-args": claudeSourcePatchedPickerArgsRequired,
	} {
		if !check(context.Background(), claudePath) {
			t.Fatalf("selected 2.1.326 source is missing its %s compatibility", name)
		}
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude326SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude326SHA)
	}
	for _, transformation := range claude326Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.326", transformation.name)
			}
		})
	}
	for _, transformation := range claude326RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.326", transformation.name)
			}
		})
	}
	for _, replacement := range claude326UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude326RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_326(broken, "test", "2.1.326", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaude295PatchTargets(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Fatalf("claude binary not available: %v", err)
	}
	if version := detectClaudeVersion(context.Background(), claudePath); version != "2.1.295" {
		if installedClaudeTargetsCoveredByLaterTest(version, "2.1.295") {
			t.Logf("installed Claude %s targets are covered by its version-specific test", version)
			return
		}
		t.Fatalf("installed Claude version = %s, want a registered supported version", version)
	}
	source, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(source); got != claude295SHA {
		t.Fatalf("installed Claude SHA = %s, want %s", got, claude295SHA)
	}
	for _, transformation := range claude295Transformations("test") {
		t.Run(transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Fatalf("%s patch target did not match installed Claude 2.1.295", transformation.name)
			}
		})
	}
	for _, transformation := range claude295RemoteControlTransformations() {
		t.Run("remote-control/"+transformation.name, func(t *testing.T) {
			data := append([]byte(nil), source...)
			if !transformation.apply(data) {
				t.Errorf("remote-control %s patch target did not match installed Claude 2.1.295", transformation.name)
			}
		})
	}
	for _, replacement := range claude295UIBrandingReplacements {
		if got := bytes.Count(source, []byte(replacement.old)); got != replacement.expectedCount {
			t.Errorf("branding count for %q = %d, want %d", replacement.old, got, replacement.expectedCount)
		}
	}
	t.Run("all-required-transformations-gate", func(t *testing.T) {
		broken := bytes.Replace(append([]byte(nil), source...), claude295RequiredLogoAnchor(), []byte("function MISSING_TARGET(){"), 1)
		if applyClaudeUIPatches_2_1_295(broken, "test", "2.1.295", modelconfig.Default()) {
			t.Fatal("patch succeeded without the required logo transformation target")
		}
	})
}

func TestInstalledClaudeFastModeSmokeWithFakeCodexUpstream(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Skipf("claude binary not available: %v", err)
	}
	requireInstalledClaudeUIPatch(t, claudePath)

	home := t.TempDir()
	saveLauncherAuth(t, home)
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	settingsPath := filepath.Join(userHome, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(settingsPath, map[string]any{"fastMode": true}, 0o600); err != nil {
		t.Fatal(err)
	}

	var upstreamRequests atomic.Int32
	var captured map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/codex/models" {
			_, _ = io.WriteString(w, `{"models":[{"slug":"gpt-6.1-sol","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"service_tiers":[{"id":"priority","name":"Fast"}],"additional_speed_tiers":["fast"]},{"slug":"gpt-6-astra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"service_tiers":[{"id":"priority","name":"Fast"}],"additional_speed_tiers":["fast"]},{"slug":"gpt-6.1-terra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"service_tiers":[{"id":"priority","name":"Fast"}],"additional_speed_tiers":["fast"]},{"slug":"gpt-6-luna","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"service_tiers":[{"id":"priority","name":"Fast"}],"additional_speed_tiers":["fast"]}]}`)
			return
		}
		if r.URL.Path != "/codex/responses" {
			t.Fatalf("unexpected upstream path %s", r.URL.Path)
		}
		upstreamRequests.Add(1)
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("content-type", "text/event-stream")
		_, _ = w.Write([]byte(strings.Join([]string{
			`event: response.created`,
			`data: {"type":"response.created","response":{"id":"resp_fast_smoke"}}`,
			``,
			`event: response.output_item.added`,
			`data: {"type":"response.output_item.added","item":{"type":"message","id":"item_fast_smoke"}}`,
			``,
			`event: response.output_text.delta`,
			`data: {"type":"response.output_text.delta","delta":"ok"}`,
			``,
			`event: response.output_item.done`,
			`data: {"type":"response.output_item.done","item":{"type":"message","id":"item_fast_smoke","content":[{"type":"output_text","text":"ok"}]}}`,
			``,
			`event: response.completed`,
			`data: {"type":"response.completed","response":{"stop_reason":"stop","usage":{"input_tokens":2,"output_tokens":1}}}`,
			``,
			``,
		}, "\n")))
	}))
	defer upstream.Close()
	t.Setenv("CLAUDODEX_CODEX_BASE_URL", upstream.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err = (ProcessLauncher{}).Launch(ctx, []string{
		"-p", "say ok",
		"--model", "opus",
		"--settings", `{"fastMode":true}`,
		"--dangerously-skip-permissions",
		"--max-turns", "1",
	}, Config{
		Version:      "smoke",
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       &stderr,
		Home:         home,
		CodexBaseURL: upstream.URL,
	})
	if err != nil {
		t.Fatalf("launch failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	if upstreamRequests.Load() == 0 {
		t.Fatalf("fake Codex upstream was not called\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if captured["model"] != "gpt-6.1-sol" {
		t.Fatalf("upstream model = %#v, want gpt-6.1-sol; request=%#v", captured["model"], captured)
	}
	if captured["service_tier"] != "priority" {
		t.Fatalf("service_tier = %#v, want priority", captured["service_tier"])
	}
}

func requireInstalledClaudeUIPatch(t *testing.T, claudePath string) (string, string) {
	t.Helper()
	if strings.TrimSpace(os.Getenv("CLAUDODEX_DISABLE_CLAUDE_PATCH")) == "1" {
		t.Skip("installed Claude UI patch smoke requires CLAUDODEX_DISABLE_CLAUDE_PATCH unset")
	}
	claudeVersion := detectClaudeVersion(context.Background(), claudePath)
	sourceData, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	sourceSHA := sha256Hex(sourceData)
	if findClaudeUIPatch(claudeVersion, sourceSHA) == nil {
		t.Skipf("no verified installed Claude UI patch for version=%s sha=%s", claudeVersion, sourceSHA)
	}
	return claudeVersion, sourceSHA
}

func TestInstalledClaudeSmokeWithUIPatchDisabled(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	if _, err := exec.LookPath("claude"); err != nil {
		t.Skipf("claude binary not available: %v", err)
	}

	t.Setenv("CLAUDODEX_DISABLE_CLAUDE_PATCH", "1")

	home := t.TempDir()
	saveLauncherAuth(t, home)
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)

	var upstreamRequests atomic.Int32
	var captured map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/codex/models" {
			_, _ = io.WriteString(w, `{"models":[{"slug":"gpt-6.1-sol","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]},{"slug":"gpt-6-astra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]},{"slug":"gpt-6.1-terra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]},{"slug":"gpt-6-luna","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]}]}`)
			return
		}
		if r.URL.Path != "/codex/responses" {
			t.Fatalf("unexpected upstream path %s", r.URL.Path)
		}
		upstreamRequests.Add(1)
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("content-type", "text/event-stream")
		_, _ = w.Write([]byte(strings.Join([]string{
			`event: response.created`,
			`data: {"type":"response.created","response":{"id":"resp_unpatched_smoke"}}`,
			``,
			`event: response.output_item.added`,
			`data: {"type":"response.output_item.added","item":{"type":"message","id":"item_unpatched_smoke"}}`,
			``,
			`event: response.output_text.delta`,
			`data: {"type":"response.output_text.delta","delta":"ok"}`,
			``,
			`event: response.output_item.done`,
			`data: {"type":"response.output_item.done","item":{"type":"message","id":"item_unpatched_smoke","content":[{"type":"output_text","text":"ok"}]}}`,
			``,
			`event: response.completed`,
			`data: {"type":"response.completed","response":{"stop_reason":"stop","usage":{"input_tokens":2,"output_tokens":1}}}`,
			``,
			``,
		}, "\n")))
	}))
	defer upstream.Close()
	t.Setenv("CLAUDODEX_CODEX_BASE_URL", upstream.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := (ProcessLauncher{}).Launch(ctx, []string{
		"-p", "say ok",
		"--model", "claude-sonnet-4-6",
		"--dangerously-skip-permissions",
		"--max-turns", "1",
	}, Config{
		Version:      "smoke",
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       &stderr,
		Home:         home,
		CodexBaseURL: upstream.URL,
	})
	if err != nil {
		t.Fatalf("launch failed with UI patch disabled: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	if upstreamRequests.Load() == 0 {
		t.Fatalf("fake Codex upstream was not called\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "ok") {
		t.Fatalf("stdout did not include model output\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if captured["model"] != "gpt-6.1-terra" {
		t.Fatalf("upstream model = %#v, want gpt-6.1-terra; request=%#v", captured["model"], captured)
	}
	assertCapturedReasoningEffort(t, captured, "medium")
}

func assertCapturedReasoningEffort(t *testing.T, captured map[string]any, want string) {
	t.Helper()
	reasoning, _ := captured["reasoning"].(map[string]any)
	if reasoning["effort"] != want {
		t.Fatalf("reasoning.effort = %#v, want %q", reasoning["effort"], want)
	}
}

func assertCapturedReasoningSummary(t *testing.T, captured map[string]any, want string) {
	t.Helper()
	reasoning, _ := captured["reasoning"].(map[string]any)
	if reasoning["summary"] != want {
		t.Fatalf("reasoning.summary = %#v, want %q; request=%#v", reasoning["summary"], want, captured)
	}
}

// This opt-in test runs the real installed Claude, but both model metadata and
// generation use a local fake Codex backend. It never calls a paid model API.
func TestInstalledClaudeVerifiedFallbackResumesFakeCodexSession(t *testing.T) {
	if os.Getenv("CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE") != "1" {
		t.Skip("set CLAUDODEX_RUN_INSTALLED_CLAUDE_SMOKE=1 to run installed Claude smoke test")
	}
	installed, err := exec.LookPath("claude")
	if err != nil {
		t.Skipf("claude binary not available: %v", err)
	}
	installed, err = filepath.EvalSymlinks(installed)
	if err != nil {
		t.Fatal(err)
	}
	version, sha := requireInstalledClaudeUIPatch(t, installed)
	if findClaudeUIPatch(version, sha) == nil {
		t.Fatal("fallback smoke requires an exact registered original")
	}
	artifacts := os.Getenv("CLAUDODEX_NATIVE_FALLBACK_ARTIFACT_DIR")
	if artifacts == "" {
		artifacts = t.TempDir()
	}
	if err := os.MkdirAll(artifacts, 0o700); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	work := t.TempDir()
	bin := t.TempDir()
	t.Chdir(work)
	t.Setenv("HOME", home)
	t.Setenv("CLAUDODEX_DISABLE_CLAUDE_PATCH", "")
	t.Setenv("CLAUDODEX_DISABLE_REAL_CLAUDE_BRIDGE_AUTH", "1")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CLAUDE_SECURESTORAGE_CONFIG_DIR", "")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	saveLauncherAuth(t, home)
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	settings := []byte(`{"model":"fable","alwaysThinkingEnabled":true}`)
	if err := os.WriteFile(settingsPath, settings, 0o600); err != nil {
		t.Fatal(err)
	}
	statusScript := filepath.Join(home, ".claude", "user-statusline.sh")
	statusBytes := []byte("#!/bin/sh\nprintf 'unchanged-user-statusline'\n")
	if err := os.WriteFile(statusScript, statusBytes, 0o700); err != nil {
		t.Fatal(err)
	}
	claudeLink := filepath.Join(bin, "claude")
	if err := os.Symlink(installed, claudeLink); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var requests []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/codex/models" {
			_, _ = io.WriteString(w, `{"models":[{"slug":"gpt-6.1-sol","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true},{"slug":"gpt-6-astra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true},{"slug":"gpt-6.1-terra","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true},{"slug":"gpt-6-luna","context_window":372000,"max_context_window":372000,"supported_in_api":true,"visibility":"list","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}],"supports_reasoning_summaries":true}]}`)
			return
		}
		if r.URL.Path != "/codex/responses" {
			t.Errorf("unexpected fake backend path %s", r.URL.Path)
			http.Error(w, "unexpected fake backend path", http.StatusNotFound)
			return
		}
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode fake backend request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		requests = append(requests, request)
		n := len(requests)
		mu.Unlock()
		text := "first-fake-session"
		if n > 1 {
			text = "resumed-fake-session"
		}
		w.Header().Set("content-type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_fallback_%d\"}}\n\nevent: response.output_item.added\ndata: {\"type\":\"response.output_item.added\",\"item\":{\"type\":\"message\",\"id\":\"item_fallback_%d\"}}\n\nevent: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":%q}\n\nevent: response.output_item.done\ndata: {\"type\":\"response.output_item.done\",\"item\":{\"type\":\"message\",\"id\":\"item_fallback_%d\",\"content\":[{\"type\":\"output_text\",\"text\":%q}]}}\n\nevent: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"stop_reason\":\"stop\",\"usage\":{\"input_tokens\":2,\"output_tokens\":1}}}\n\n", n, n, text, n, text)
	}))
	defer upstream.Close()
	t.Setenv("CLAUDODEX_CODEX_BASE_URL", upstream.URL)
	const session = "548211cd-9330-451b-8821-1dcf7e9e77ec"
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	launch := func(name, prompt string, extra ...string) ([]byte, []byte) {
		t.Helper()
		args := []string{"-p", prompt, "--model", "fable", "--effort", "max", "--dangerously-skip-permissions", "--max-turns", "1", "--output-format", "stream-json", "--verbose", "--system-prompt", "Local fake-backend fallback and resume acceptance fixture.", "--debug-file", filepath.Join(artifacts, name+"-debug.log")}
		args = append(args, extra...)
		var stdout, stderr bytes.Buffer
		err := (ProcessLauncher{}).Launch(ctx, args, Config{Version: "smoke", Home: home, Stdin: strings.NewReader(""), Stdout: &stdout, Stderr: &stderr, CodexBaseURL: upstream.URL})
		if writeErr := os.WriteFile(filepath.Join(artifacts, name+"-stdout.jsonl"), stdout.Bytes(), 0o600); writeErr != nil {
			t.Fatal(writeErr)
		}
		if writeErr := os.WriteFile(filepath.Join(artifacts, name+"-stderr.txt"), stderr.Bytes(), 0o600); writeErr != nil {
			t.Fatal(writeErr)
		}
		if err != nil {
			t.Fatalf("%s launch failed: %v\nstdout:\n%s\nstderr:\n%s", name, err, stdout.String(), stderr.String())
		}
		if strings.Contains(stderr.String(), "[claude-code:unrecognized_model]") {
			t.Fatalf("%s launch did not recognize its configured Codex model: %s", name, stderr.String())
		}
		return stdout.Bytes(), stderr.Bytes()
	}
	first, firstErr := launch("first", "initial-user-marker", "--session-id", session)
	if !bytes.Contains(first, []byte("first-fake-session")) || bytes.Contains(firstErr, []byte("using verified local")) {
		t.Fatalf("initial registered launch failed or unexpectedly fell back: %s\n%s", first, firstErr)
	}
	root, err := claudeCacheRoot(home)
	if err != nil {
		t.Fatal(err)
	}
	snapshots := claudeFallbackCandidates(home, filepath.Join(bin, "3.0.0"), root)
	if len(snapshots) != 1 || !strings.HasPrefix(snapshots[0], filepath.Join(root, "sources")) {
		t.Fatalf("initial launch did not retain one verified private source: %v", snapshots)
	}
	unsupported := filepath.Join(bin, "3.0.0")
	executed := filepath.Join(bin, "unsupported-executed")
	if err := os.WriteFile(unsupported, []byte("#!/bin/sh\necho unsupported-executed > "+shellQuote(executed)+"\nexit 99\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(claudeLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(unsupported, claudeLink); err != nil {
		t.Fatal(err)
	}
	resumed, resumedErr := launch("resumed", "resume-user-marker", "--resume", session)
	if !bytes.Contains(resumedErr, []byte("using verified local Claude Code "+version)) || !bytes.Contains(resumed, []byte("resumed-fake-session")) {
		t.Fatalf("resume did not use retained verified Claude: %s\n%s", resumed, resumedErr)
	}
	if _, err := os.Stat(executed); !os.IsNotExist(err) {
		t.Fatalf("unsupported installed binary was executed: %v", err)
	}
	for _, output := range [][]byte{first, resumed} {
		foundResult := false
		scanner := bufio.NewScanner(bytes.NewReader(output))
		scanner.Buffer(make([]byte, 4096), 2*1024*1024)
		for scanner.Scan() {
			var event map[string]any
			if json.Unmarshal(scanner.Bytes(), &event) == nil && event["type"] == "result" {
				foundResult = true
				if event["session_id"] != session || event["is_error"] != false {
					t.Fatalf("real Claude did not preserve session identity: %s", scanner.Text())
				}
			}
		}
		if scanner.Err() != nil || !foundResult {
			t.Fatalf("no successful result from real Claude: %s", output)
		}
	}
	mu.Lock()
	captured := append([]map[string]any(nil), requests...)
	mu.Unlock()
	if len(captured) != 2 {
		t.Fatalf("fake generation requests = %d, want exactly two", len(captured))
	}
	for _, request := range captured {
		if request["model"] != modelconfig.Default().Fable {
			t.Fatalf("fallback version's Fable route changed: %#v", request["model"])
		}
		assertCapturedReasoningEffort(t, request, "max")
	}
	resumeInput, _ := json.Marshal(captured[1]["input"])
	for _, marker := range []string{"initial-user-marker", "first-fake-session", "resume-user-marker"} {
		if !bytes.Contains(resumeInput, []byte(marker)) {
			t.Fatalf("real resume lost prior history %q: %s", marker, resumeInput)
		}
	}
	if !bytes.Equal(mustReadTestFile(t, settingsPath), settings) || !bytes.Equal(mustReadTestFile(t, statusScript), statusBytes) {
		t.Fatal("isolated user settings or statusline script changed")
	}
	sidecar := filepath.Join(home, ".claudodex", claudeSidecarDirName)
	flagPath, _ := statusLineSessionPaths(sidecar)
	flagSettings, err := readJSONMap(flagPath)
	if err != nil || mapValue(flagSettings["modelPicker"])["replaceBuiltInOptions"] != true {
		t.Fatalf("selected-source model picker settings were not applied: %#v, %v", flagSettings, err)
	}
	global, err := readJSONMap(filepath.Join(sidecar, claudeGlobalConfigName))
	features := mapValue(global["cachedGrowthBookFeatures"])
	if err != nil || features["tengu_ccr_bridge"] != true || features["tengu_bridge_repl_v2"] != true {
		t.Fatalf("selected-source private feature cache was not applied: %#v, %v", features, err)
	}
	result := map[string]any{"passed": true, "claude_version": version, "source_sha256": sha, "generation_backend": "local fake Codex HTTP server", "generation_requests": len(captured), "paid_model_requests": 0, "same_session_resumed": true, "retained_source_used": true, "unsupported_executable_ran": false, "user_settings_unchanged": true, "statusline_script_unchanged": true, "selected_source_picker_settings": true, "selected_source_feature_cache": true}
	for name, value := range map[string]any{"result.json": result, "fake-requests.json": captured} {
		data, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(artifacts, name), append(data, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
