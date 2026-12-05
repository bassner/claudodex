package launcher

const catalogModelIDsEnv = "CLAUDODEX_MODEL_IDS"

// These exact registered binaries recognize only their four configured role
// targets. Extend that UI check to the validated catalog without changing the
// historical patches or mapping an explicit GPT ID to a different role. The
// launcher replaces the allowlist environment variable on every launch; request
// validation and all critical routing remain outside this optional UI check.
func patchClaudeCatalogRecognition(data []byte, source claudeSource) bool {
	var function, matches, expectedSHA string
	candidate := "n"
	switch source.Version {
	case "2.1.337":
		function, matches, expectedSHA, candidate = "zLt", "rD", claude337SHA, "o"
	case "2.1.336":
		function, matches, expectedSHA, candidate = "sIt", "TM", claude336SHA, "r"
	case "2.1.334":
		function, matches, expectedSHA = "BTt", "fL", claude334SHA
	case "2.1.333":
		function, matches, expectedSHA = "Ikt", "kP", claude333SHA
	case "2.1.332":
		function, matches, expectedSHA = "hHt", "JP", claude332SHA
	case "2.1.331":
		function, matches, expectedSHA = "XPt", "fO", claude331SHA
	case "2.1.330":
		function, matches, expectedSHA = "dCt", "dP", claude330SHA
		candidate = "r"
	case "2.1.329":
		function, matches, expectedSHA = "KBt", "lx", claude329SHA
		candidate = "r"
	case "2.1.327":
		function, matches, expectedSHA = "GDt", "ZA", claude327SHA
	case "2.1.326":
		function, matches, expectedSHA = "n0t", "SA", claude326SHA
	case "2.1.325":
		function, matches, expectedSHA = "kCt", "dC", claude325SHA
	case "2.1.323":
		function, matches, expectedSHA = "pvt", "BT", claude323SHA
	case "2.1.322":
		function, matches, expectedSHA = "fSt", "Jv", claude322SHA
	case "2.1.319":
		function, matches, expectedSHA = "nyt", "Rv", claude319SHA
	case "2.1.318":
		function, matches, expectedSHA = "Lmt", "bv", claude318SHA
	case "2.1.317":
		function, matches, expectedSHA = "Ect", "Lv", claude317SHA
	case "2.1.314":
		function, matches, expectedSHA = "kat", "uv", claude314SHA
	case "2.1.316":
		function, matches, expectedSHA = "tlt", "wv", claude316SHA
	default:
		return true
	}
	if source.SHA256 != expectedSHA {
		return true // No overlay for any other source; strict selection owns verification.
	}
	env := "i"
	if source.Version == "2.1.336" || source.Version == "2.1.334" || source.Version == "2.1.333" || source.Version == "2.1.332" || source.Version == "2.1.331" || source.Version == "2.1.330" || source.Version == "2.1.329" || source.Version == "2.1.326" || source.Version == "2.1.327" {
		env = "s"
	}
	if source.Version == "2.1.337" {
		env = "r"
	}
	original := `function ` + function + `(e){return[` + env + `.ANTHROPIC_DEFAULT_FABLE_MODEL,` + env + `.ANTHROPIC_DEFAULT_OPUS_MODEL,` + env + `.ANTHROPIC_DEFAULT_SONNET_MODEL,` + env + `.ANTHROPIC_DEFAULT_HAIKU_MODEL].some((` + candidate + `)=>` + candidate + `!==void 0&&` + matches + `(` + candidate + `,e))}`
	// Claude's typed environment view does not export our own key.
	replacement := `function ` + function + `(e){return["FABLE","OPUS","SONNET","HAIKU"].map(n=>` + env + `["ANTHROPIC_DEFAULT_"+n+"_MODEL"]).concat((process.env.` + catalogModelIDsEnv + `??"").split(",")).some(n=>n&&` + matches + `(n,e))}`
	return replaceFirstFixed(data, original, replacement)
}
