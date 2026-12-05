package launcher

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bassner/claudodex/internal/codex"
	"github.com/bassner/claudodex/internal/modelconfig"
)

func TestCatalogRecognitionOverlayRequiresExactRegisteredIdentity(t *testing.T) {
	for _, test := range []struct{ version, sha, function, matches string }{
		{"2.1.314", claude314SHA, "kat", "uv"},
		{"2.1.316", claude316SHA, "tlt", "wv"},
		{"2.1.337", claude337SHA, "zLt", "rD"},
		{"2.1.336", claude336SHA, "sIt", "TM"},
		{"2.1.334", claude334SHA, "BTt", "fL"},
		{"2.1.333", claude333SHA, "Ikt", "kP"},
		{"2.1.332", claude332SHA, "hHt", "JP"},
		{"2.1.331", claude331SHA, "XPt", "fO"},
		{"2.1.330", claude330SHA, "dCt", "dP"},
		{"2.1.329", claude329SHA, "KBt", "lx"},
		{"2.1.327", claude327SHA, "GDt", "ZA"},
		{"2.1.326", claude326SHA, "n0t", "SA"},
		{"2.1.325", claude325SHA, "kCt", "dC"},
		{"2.1.323", claude323SHA, "pvt", "BT"},
		{"2.1.322", claude322SHA, "fSt", "Jv"},
		{"2.1.319", claude319SHA, "nyt", "Rv"},
		{"2.1.318", claude318SHA, "Lmt", "bv"},
		{"2.1.317", claude317SHA, "Ect", "Lv"},
	} {
		t.Run(test.version, func(t *testing.T) {
			original := `function ` + test.function + `(e){return[i.ANTHROPIC_DEFAULT_FABLE_MODEL,i.ANTHROPIC_DEFAULT_OPUS_MODEL,i.ANTHROPIC_DEFAULT_SONNET_MODEL,i.ANTHROPIC_DEFAULT_HAIKU_MODEL].some((n)=>n!==void 0&&` + test.matches + `(n,e))}`
			if test.version == "2.1.336" || test.version == "2.1.334" || test.version == "2.1.333" || test.version == "2.1.332" || test.version == "2.1.331" || test.version == "2.1.330" || test.version == "2.1.329" || test.version == "2.1.326" || test.version == "2.1.327" {
				original = strings.ReplaceAll(original, "i.ANTHROPIC", "s.ANTHROPIC")
			}
			if test.version == "2.1.336" || test.version == "2.1.330" || test.version == "2.1.329" {
				original = strings.ReplaceAll(original, "(n)=>n!==void 0&&"+test.matches+"(n,e)", "(r)=>r!==void 0&&"+test.matches+"(r,e)")
			}
			if test.version == "2.1.337" {
				original = `function zLt(e){return[r.ANTHROPIC_DEFAULT_FABLE_MODEL,r.ANTHROPIC_DEFAULT_OPUS_MODEL,r.ANTHROPIC_DEFAULT_SONNET_MODEL,r.ANTHROPIC_DEFAULT_HAIKU_MODEL].some((o)=>o!==void 0&&rD(o,e))}`
			}
			data := []byte(original)
			if !patchClaudeCatalogRecognition(data, claudeSource{Version: test.version, SHA256: "wrong"}) || string(data) != original {
				t.Fatal("overlay changed a different binary")
			}
			if !patchClaudeCatalogRecognition(data, claudeSource{Version: test.version, SHA256: test.sha}) {
				t.Fatal("overlay failed for the exact registered anchor")
			}
			if len(data) != len(original) || !bytes.Contains(data, []byte(catalogModelIDsEnv)) || !bytes.Contains(data, []byte(test.matches+"(n,e)")) {
				t.Fatal("overlay changed size or dropped native matching")
			}
		})
	}
}

func TestCatalogRecognitionEnvReplacesInheritedAllowlist(t *testing.T) {
	env := envMap(BuildClaudeEnv([]string{catalogModelIDsEnv + "=untrusted-inherited-model"}, 1, t.TempDir(), "", "", "", []codex.ModelInfo{
		{Slug: "gpt-8.2-sol", SupportedInAPI: true, Visibility: "list"},
		{Slug: "gpt-6.1-sol", SupportedInAPI: true, Visibility: "list"},
		{Slug: "gpt-hidden-sol", SupportedInAPI: true, Visibility: "hidden"},
		{Slug: "gpt-noapi-sol", Visibility: "list"},
	}, modelconfig.Default()))
	if got := env[catalogModelIDsEnv]; got != "gpt-8.2-sol,gpt-6.1-sol" || strings.Contains(got, "inherited") {
		t.Fatalf("wrong catalog recognition allowlist: %q", got)
	}
}
