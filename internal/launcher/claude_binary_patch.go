package launcher

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/bassner/claudodex/internal/filelock"
	"github.com/bassner/claudodex/internal/modelconfig"
)

const (
	claudodexPatchedClaudeDirName = "patched-claude"
	claudodexPatchSchemaVersion   = "claude-ui-patch-v146"
)

var (
	errClaudePatchUnsupported = errors.New("unsupported Claude Code version for UI patch")
	errClaudePatchNoMatch     = errors.New("Claude Code UI patch did not match binary")
)

type claudeUIPatchFunc func(data []byte, claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) bool

type claudeUIPatchSpec struct {
	Version string
	GOOS    string
	GOARCH  string
	SHA256  string
	Apply   claudeUIPatchFunc
}

var claudeUIPatches = []claudeUIPatchSpec{
	claudeUIPatch_2_1_337,
	claudeUIPatch_2_1_336,
	claudeUIPatch_2_1_334,
	claudeUIPatch_2_1_333,
	claudeUIPatch_2_1_332,
	claudeUIPatch_2_1_331,
	claudeUIPatch_2_1_330,
	claudeUIPatch_2_1_329,
	claudeUIPatch_2_1_327,
	claudeUIPatch_2_1_326,
	claudeUIPatch_2_1_325,
	claudeUIPatch_2_1_323,
	claudeUIPatch_2_1_322,
	claudeUIPatch_2_1_319,
	claudeUIPatch_2_1_318,
	claudeUIPatch_2_1_317,
	claudeUIPatch_2_1_316,
	claudeUIPatch_2_1_314,
	claudeUIPatch_2_1_296,
	claudeUIPatch_2_1_295,
	claudeUIPatch_2_1_294,
	claudeUIPatch_2_1_292,
	claudeUIPatch_2_1_291,
	claudeUIPatch_2_1_289,
	claudeUIPatch_2_1_288,
	claudeUIPatch_2_1_287,
	claudeUIPatch_2_1_286,
	claudeUIPatch_2_1_284,
	claudeUIPatch_2_1_283,
	claudeUIPatch_2_1_282,
	claudeUIPatch_2_1_281,
	claudeUIPatch_2_1_278,
	claudeUIPatch_2_1_276,
	claudeUIPatch_2_1_274,
	claudeUIPatch_2_1_273,
	claudeUIPatch_2_1_263,
	claudeUIPatch_2_1_261,
	claudeUIPatch_2_1_260,
	claudeUIPatch_2_1_259,
	claudeUIPatch_2_1_258,
	claudeUIPatch_2_1_252,
	claudeUIPatch_2_1_251,
	claudeUIPatch_2_1_247,
	claudeUIPatch_2_1_246,
	claudeUIPatch_2_1_245,
	claudeUIPatch_2_1_234,
	claudeUIPatch_2_1_233,
	claudeUIPatch_2_1_229,
	claudeUIPatch_2_1_228,
	claudeUIPatch_2_1_227,
	claudeUIPatch_2_1_226,
	claudeUIPatch_2_1_223,
	claudeUIPatch_2_1_222,
	claudeUIPatch_2_1_221,
	claudeUIPatch_2_1_220,
	claudeUIPatch_2_1_219,
	claudeUIPatch_2_1_218,
	claudeUIPatch_2_1_216,
	claudeUIPatch_2_1_212,
	claudeUIPatch_2_1_211,
	claudeUIPatch_2_1_209,
	claudeUIPatch_2_1_208,
	claudeUIPatch_2_1_207,
	claudeUIPatch_2_1_198,
	claudeUIPatch_2_1_197,
	claudeUIPatch_2_1_196,
	claudeUIPatch_2_1_195,
	claudeUIPatch_2_1_159,
	claudeUIPatch_2_1_156,
	claudeUIPatch_2_1_154,
	claudeUIPatch_2_1_153,
}

func prepareClaudeExecutable(ctx context.Context, home, claudePath, claudodexVersion string, modelCfg modelconfig.Config, stderr io.Writer) string {
	if strings.TrimSpace(os.Getenv("CLAUDODEX_DISABLE_CLAUDE_PATCH")) == "1" {
		return claudePath
	}
	patched, claudeVersion, sourceSHA, err := preparePatchedClaude(ctx, home, claudePath, claudodexVersion, modelCfg)
	if err != nil {
		warnClaudePatchSkipped(stderr, claudeVersion, sourceSHA, err)
		return claudePath
	}
	return patched
}

func preparePatchedClaude(ctx context.Context, home, claudePath, claudodexVersion string, modelCfg modelconfig.Config) (string, string, string, error) {
	if resolved, err := filepath.EvalSymlinks(claudePath); err == nil {
		claudePath = resolved
	}
	source, err := readClaudeSource(ctx, claudePath)
	if err != nil {
		return "", source.Version, source.SHA256, err
	}
	root, err := claudeCacheRoot(home)
	if err != nil {
		return "", source.Version, source.SHA256, err
	}
	unlock, err := filelock.Acquire(ctx, filepath.Join(root, ".lock"))
	if err != nil {
		return "", source.Version, source.SHA256, err
	}
	defer unlock()
	patched, err := preparePatchedClaudeSource(ctx, root, source, claudodexVersion, modelCfg.Normalize())
	return patched, source.Version, source.SHA256, err
}

func findClaudeUIPatch(version, sourceSHA string) *claudeUIPatchSpec {
	for i := range claudeUIPatches {
		patch := &claudeUIPatches[i]
		if patch.Version == version &&
			patch.GOOS == runtime.GOOS &&
			patch.GOARCH == runtime.GOARCH &&
			strings.EqualFold(patch.SHA256, sourceSHA) {
			return patch
		}
	}
	return nil
}

func claudeFastModeSettingsFallbackRequired(ctx context.Context, claudePath string) bool {
	if strings.TrimSpace(os.Getenv("CLAUDODEX_DISABLE_CLAUDE_PATCH")) == "1" {
		return false
	}
	version := detectClaudeVersion(ctx, claudePath)
	sourceData, err := os.ReadFile(claudePath)
	if err != nil {
		return false
	}
	patch := findClaudeUIPatch(version, sha256Hex(sourceData))
	if patch != nil && (patch.Version == claudeUIPatch_2_1_337.Version && patch.SHA256 == claude337SHA || patch.Version == claudeUIPatch_2_1_336.Version && patch.SHA256 == claude336SHA || patch.Version == claudeUIPatch_2_1_334.Version && patch.SHA256 == claude334SHA || patch.Version == claudeUIPatch_2_1_333.Version && patch.SHA256 == claude333SHA || patch.Version == claudeUIPatch_2_1_332.Version && patch.SHA256 == claude332SHA || patch.Version == claudeUIPatch_2_1_331.Version && patch.SHA256 == claude331SHA || patch.Version == claudeUIPatch_2_1_330.Version || patch.Version == claudeUIPatch_2_1_329.Version || patch.Version == claudeUIPatch_2_1_327.Version || patch.Version == claudeUIPatch_2_1_326.Version || patch.Version == claudeUIPatch_2_1_325.Version || patch.Version == claudeUIPatch_2_1_323.Version || patch.Version == claudeUIPatch_2_1_322.Version || patch.Version == claudeUIPatch_2_1_319.Version || patch.Version == claudeUIPatch_2_1_318.Version || patch.Version == claudeUIPatch_2_1_317.Version || patch.Version == claudeUIPatch_2_1_316.Version || patch.Version == claudeUIPatch_2_1_314.Version || patch.Version == claudeUIPatch_2_1_296.Version || patch.Version == claudeUIPatch_2_1_295.Version || patch.Version == claudeUIPatch_2_1_294.Version || patch.Version == claudeUIPatch_2_1_292.Version || patch.Version == claudeUIPatch_2_1_291.Version || patch.Version == claudeUIPatch_2_1_289.Version || patch.Version == claudeUIPatch_2_1_288.Version || patch.Version == claudeUIPatch_2_1_287.Version || patch.Version == claudeUIPatch_2_1_286.Version || patch.Version == claudeUIPatch_2_1_284.Version) {
		return true
	}
	return patch != nil && (patch.Version == claudeUIPatch_2_1_283.Version || patch.Version == claudeUIPatch_2_1_282.Version || patch.Version == claudeUIPatch_2_1_281.Version || patch.Version == claudeUIPatch_2_1_278.Version || patch.Version == claudeUIPatch_2_1_276.Version || patch.Version == claudeUIPatch_2_1_274.Version || patch.Version == claudeUIPatch_2_1_273.Version || patch.Version == claudeUIPatch_2_1_263.Version || patch.Version == claudeUIPatch_2_1_261.Version || patch.Version == claudeUIPatch_2_1_260.Version || patch.Version == claudeUIPatch_2_1_259.Version || patch.Version == claudeUIPatch_2_1_258.Version || patch.Version == claudeUIPatch_2_1_252.Version || patch.Version == claudeUIPatch_2_1_251.Version || patch.Version == claudeUIPatch_2_1_247.Version || patch.Version == claudeUIPatch_2_1_246.Version)
}

func claudeThreeTierPickerArgsRequired(ctx context.Context, claudePath string) bool {
	version := detectClaudeVersion(ctx, claudePath)
	if version == "" {
		return false
	}
	sourceData, err := os.ReadFile(claudePath)
	if err != nil {
		return false
	}
	patch := findClaudeUIPatch(version, sha256Hex(sourceData))
	if patch != nil && (patch.Version == claudeUIPatch_2_1_337.Version && patch.SHA256 == claude337SHA || patch.Version == claudeUIPatch_2_1_336.Version && patch.SHA256 == claude336SHA || patch.Version == claudeUIPatch_2_1_334.Version && patch.SHA256 == claude334SHA || patch.Version == claudeUIPatch_2_1_333.Version && patch.SHA256 == claude333SHA || patch.Version == claudeUIPatch_2_1_332.Version && patch.SHA256 == claude332SHA || patch.Version == claudeUIPatch_2_1_331.Version && patch.SHA256 == claude331SHA || patch.Version == claudeUIPatch_2_1_330.Version || patch.Version == claudeUIPatch_2_1_329.Version || patch.Version == claudeUIPatch_2_1_327.Version || patch.Version == claudeUIPatch_2_1_326.Version || patch.Version == claudeUIPatch_2_1_325.Version || patch.Version == claudeUIPatch_2_1_323.Version || patch.Version == claudeUIPatch_2_1_322.Version || patch.Version == claudeUIPatch_2_1_319.Version || patch.Version == claudeUIPatch_2_1_318.Version || patch.Version == claudeUIPatch_2_1_317.Version || patch.Version == claudeUIPatch_2_1_316.Version || patch.Version == claudeUIPatch_2_1_314.Version || patch.Version == claudeUIPatch_2_1_296.Version || patch.Version == claudeUIPatch_2_1_295.Version || patch.Version == claudeUIPatch_2_1_294.Version || patch.Version == claudeUIPatch_2_1_292.Version || patch.Version == claudeUIPatch_2_1_291.Version || patch.Version == claudeUIPatch_2_1_289.Version || patch.Version == claudeUIPatch_2_1_288.Version || patch.Version == claudeUIPatch_2_1_287.Version || patch.Version == claudeUIPatch_2_1_286.Version || patch.Version == claudeUIPatch_2_1_284.Version) {
		return true
	}
	return patch != nil && (patch.Version == claudeUIPatch_2_1_283.Version || patch.Version == claudeUIPatch_2_1_282.Version || patch.Version == claudeUIPatch_2_1_281.Version || patch.Version == claudeUIPatch_2_1_278.Version || patch.Version == claudeUIPatch_2_1_276.Version || patch.Version == claudeUIPatch_2_1_274.Version || patch.Version == claudeUIPatch_2_1_273.Version || patch.Version == claudeUIPatch_2_1_263.Version || patch.Version == claudeUIPatch_2_1_261.Version || patch.Version == claudeUIPatch_2_1_260.Version || patch.Version == claudeUIPatch_2_1_259.Version || patch.Version == claudeUIPatch_2_1_258.Version)
}

func claudeSourcePatchedPickerArgsRequired(ctx context.Context, claudePath string) bool {
	version := detectClaudeVersion(ctx, claudePath)
	if version == "" {
		return false
	}
	sourceData, err := os.ReadFile(claudePath)
	if err != nil {
		return false
	}
	patch := findClaudeUIPatch(version, sha256Hex(sourceData))
	if patch != nil && (patch.Version == claudeUIPatch_2_1_337.Version && patch.SHA256 == claude337SHA || patch.Version == claudeUIPatch_2_1_336.Version && patch.SHA256 == claude336SHA || patch.Version == claudeUIPatch_2_1_334.Version && patch.SHA256 == claude334SHA || patch.Version == claudeUIPatch_2_1_333.Version && patch.SHA256 == claude333SHA || patch.Version == claudeUIPatch_2_1_332.Version && patch.SHA256 == claude332SHA || patch.Version == claudeUIPatch_2_1_331.Version && patch.SHA256 == claude331SHA || patch.Version == claudeUIPatch_2_1_330.Version || patch.Version == claudeUIPatch_2_1_329.Version || patch.Version == claudeUIPatch_2_1_327.Version || patch.Version == claudeUIPatch_2_1_326.Version || patch.Version == claudeUIPatch_2_1_325.Version || patch.Version == claudeUIPatch_2_1_323.Version || patch.Version == claudeUIPatch_2_1_322.Version || patch.Version == claudeUIPatch_2_1_319.Version || patch.Version == claudeUIPatch_2_1_318.Version || patch.Version == claudeUIPatch_2_1_317.Version || patch.Version == claudeUIPatch_2_1_316.Version || patch.Version == claudeUIPatch_2_1_314.Version || patch.Version == claudeUIPatch_2_1_296.Version || patch.Version == claudeUIPatch_2_1_295.Version || patch.Version == claudeUIPatch_2_1_294.Version || patch.Version == claudeUIPatch_2_1_292.Version || patch.Version == claudeUIPatch_2_1_291.Version || patch.Version == claudeUIPatch_2_1_289.Version || patch.Version == claudeUIPatch_2_1_288.Version || patch.Version == claudeUIPatch_2_1_287.Version || patch.Version == claudeUIPatch_2_1_286.Version || patch.Version == claudeUIPatch_2_1_284.Version) {
		return true
	}
	return patch != nil && (patch.Version == claudeUIPatch_2_1_283.Version || patch.Version == claudeUIPatch_2_1_282.Version || patch.Version == claudeUIPatch_2_1_281.Version || patch.Version == claudeUIPatch_2_1_278.Version || patch.Version == claudeUIPatch_2_1_276.Version || patch.Version == claudeUIPatch_2_1_274.Version || patch.Version == claudeUIPatch_2_1_273.Version || patch.Version == claudeUIPatch_2_1_263.Version || patch.Version == claudeUIPatch_2_1_261.Version || patch.Version == claudeUIPatch_2_1_260.Version || patch.Version == claudeUIPatch_2_1_259.Version)
}

func warnClaudePatchSkipped(stderr io.Writer, claudeVersion, sourceSHA string, err error) {
	if stderr == nil {
		return
	}
	version := strings.TrimSpace(claudeVersion)
	if version == "" {
		version = "unknown"
	}
	fingerprint := "unknown"
	if sourceSHA != "" {
		fingerprint = sourceSHA
		if len(fingerprint) > 12 {
			fingerprint = fingerprint[:12]
		}
	}
	target := fmt.Sprintf("Claude Code %s for %s/%s sha256:%s", version, runtime.GOOS, runtime.GOARCH, fingerprint)
	switch {
	case errors.Is(err, errClaudePatchUnsupported):
		fmt.Fprintf(stderr, "warning: Claudodex has no verified UI patch for %s; launching with the unpatched Claude Code UI. Update Claudodex, or open an issue if none exists for this Claude Code patch target: https://github.com/bassner/claudodex/issues\n", target)
	case errors.Is(err, errClaudePatchNoMatch):
		fmt.Fprintf(stderr, "warning: Claudodex UI patch for %s did not match this binary; launching with the unpatched Claude Code UI. Update Claudodex, or open an issue if none exists for this Claude Code patch target: https://github.com/bassner/claudodex/issues\n", target)
	default:
		fmt.Fprintf(stderr, "warning: Claudodex could not prepare the UI patch for %s (%v); launching with the unpatched Claude Code UI. Update Claudodex, or open an issue if this persists: https://github.com/bassner/claudodex/issues\n", target, err)
	}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func patchedClaudeCacheKey(sourceData []byte, claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) string {
	h := sha256.New()
	h.Write([]byte(claudodexPatchSchemaVersion))
	h.Write([]byte{0})
	h.Write(sourceData)
	h.Write([]byte{0})
	h.Write([]byte(claudodexVersion))
	h.Write([]byte{0})
	h.Write([]byte(claudeVersion))
	h.Write([]byte{0})
	h.Write([]byte(modelCfg.Opus))
	h.Write([]byte{0})
	h.Write([]byte(modelCfg.Sonnet))
	h.Write([]byte{0})
	h.Write([]byte(modelCfg.Haiku))
	h.Write([]byte{0})
	h.Write([]byte(modelCfg.Fable))
	sum := h.Sum(nil)
	return hex.EncodeToString(sum[:12])
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

func detectClaudeVersion(ctx context.Context, claudePath string) string {
	if resolved, err := filepath.EvalSymlinks(claudePath); err == nil {
		base := filepath.Base(resolved)
		if looksLikeVersion(base) {
			return base
		}
	}
	versionCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(versionCtx, claudePath, "--version").Output()
	if err != nil {
		return "unknown"
	}
	fields := strings.Fields(string(output))
	if len(fields) == 0 || !looksLikeVersion(fields[0]) {
		return "unknown"
	}
	return fields[0]
}

func looksLikeVersion(value string) bool {
	parts := strings.Split(value, ".")
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

func claudodexInfoLine() string {
	return "Bugs:\\ngithub.com/bassner/claudodex/issues"
}

func quotedVersion(version string) string {
	version = strings.TrimSpace(version)
	if version == "" {
		version = "dev"
	}
	return `"v` + version + `"`
}

func claudodexLogoVersion(claudodexVersion, claudeVersion string) string {
	claudodexVersion = strings.TrimSpace(claudodexVersion)
	if claudodexVersion == "" {
		claudodexVersion = "dev"
	}
	claudeVersion = strings.TrimSpace(claudeVersion)
	if claudeVersion == "" {
		claudeVersion = "unknown"
	}
	if looksLikeVersion(claudeVersion) {
		claudeVersion = "v" + claudeVersion
	}
	return claudodexVersion + " using Claude Code " + claudeVersion
}

func quoteJSString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func modelDescriptionPatch(model, suffix string) string {
	model = modelconfig.StripLongContext(strings.TrimSpace(model))
	if model == "" {
		return suffix
	}
	return model + " " + suffix
}

func replaceAllFixed(data []byte, old, replacement string) bool {
	if old == "" {
		return false
	}
	oldBytes := []byte(old)
	newBytes := fitDisplayReplacement(oldBytes, replacement)
	changed := false
	// Replacements have fixed width. Never rescan the already patched prefix
	// of a large executable for each subsequent occurrence.
	searchFrom := 0
	for {
		index := bytes.Index(data[searchFrom:], oldBytes)
		if index < 0 {
			return changed
		}
		absolute := searchFrom + index
		copy(data[absolute:absolute+len(oldBytes)], newBytes)
		changed = true
		searchFrom = absolute + len(oldBytes)
	}
}

func replaceAllPatternString(data []byte, pattern, old, replacement string) bool {
	patternBytes := []byte(pattern)
	oldBytes := []byte(old)
	newBytes := fitDisplayReplacement(oldBytes, replacement)
	changed := false
	searchFrom := 0
	for {
		index := bytes.Index(data[searchFrom:], patternBytes)
		if index < 0 {
			return changed
		}
		absolute := searchFrom + index
		inner := bytes.Index(data[absolute:absolute+len(patternBytes)], oldBytes)
		if inner >= 0 {
			copy(data[absolute+inner:absolute+inner+len(oldBytes)], newBytes)
			changed = true
		}
		searchFrom = absolute + len(patternBytes)
	}
}

func replaceFirstFixed(data []byte, old, replacement string) bool {
	oldBytes := []byte(old)
	newBytes, ok := fitReplacement(oldBytes, replacement)
	if !ok {
		return false
	}
	index := bytes.Index(data, oldBytes)
	if index < 0 {
		return false
	}
	copy(data[index:index+len(oldBytes)], newBytes)
	return true
}

func fitReplacement(old []byte, replacement string) ([]byte, bool) {
	newBytes := []byte(replacement)
	if len(newBytes) > len(old) {
		return nil, false
	}
	if len(newBytes) < len(old) {
		padded := make([]byte, len(old))
		copy(padded, newBytes)
		for i := len(newBytes); i < len(padded); i++ {
			padded[i] = ' '
		}
		newBytes = padded
	}
	return newBytes, true
}

func fitDisplayReplacement(old []byte, replacement string) []byte {
	newBytes := []byte(replacement)
	if len(newBytes) > len(old) {
		newBytes = newBytes[:len(old)]
	}
	if len(newBytes) < len(old) {
		padded := make([]byte, len(old))
		copy(padded, newBytes)
		for i := len(newBytes); i < len(padded); i++ {
			padded[i] = ' '
		}
		newBytes = padded
	}
	return newBytes
}
