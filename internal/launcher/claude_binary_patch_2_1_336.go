package launcher

import (
	"bytes"
	"strings"

	"github.com/bassner/claudodex/internal/modelconfig"
)

const claude336SHA = "5ff7d132ea6b4c7bed79e6d51d617585a7e3dd24b69bec55904fbed685e47772"

var claudeUIPatch_2_1_336 = claudeUIPatchSpec{
	Version: "2.1.336",
	GOOS:    "darwin",
	GOARCH:  "arm64",
	SHA256:  claude336SHA,
	Apply:   applyClaudeUIPatches_2_1_336,
}

var claude336UIBrandingReplacements = func() []claude209UIBrandingReplacement {
	// The guided-tour prompt is gone from this binary. Its computer-access
	// notification still requires branding.
	replacements := make([]claude209UIBrandingReplacement, 0, len(claude329UIBrandingReplacements))
	for _, replacement := range claude329UIBrandingReplacements {
		switch replacement.old {
		case "Claude wants to guide you through ":
			replacement = claude209UIBrandingReplacement{"Claude wants to use your computer", "Codex wants to use your computer", 2}
		case "Fix with Claude":
			replacement.expectedCount = 3
		}
		replacements = append(replacements, replacement)
	}
	return replacements
}()

func applyClaudeUIPatches_2_1_336(data []byte, claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) bool {
	if !validateClaude209UIBrandingReplacements(data, claude336UIBrandingReplacements) {
		return false
	}
	records, hashes, ok := claude281EmbeddedBunModuleHashes(data)
	if !ok {
		return false
	}
	for _, transformation := range claude336SourceTransformationsForConfig(claudodexVersion, claudeVersion, modelCfg) {
		if !transformation.apply(data) {
			return false
		}
	}
	applyClaudeUIFixedReplacements_2_1_208(data, modelCfg)
	return disableClaude281ChangedEmbeddedModuleBytecode(data, records, hashes)
}

func claude336RequiredLogoAnchor() []byte {
	return []byte("function r7t(){let i=s.DEMO_VERSION??")
}

func patchLogoDisplayDataFunction_2_1_336(data []byte, claudodexVersion, claudeVersion string) bool {
	replacement := `function r7t(){let o=s.DEMO_VERSION??` + quoteJSString(claudodexLogoVersion(claudodexVersion, claudeVersion)) + `,l=uSr(),t=s.DEMO_VERSION?"/code/claude":zn()&&(jt("tengu_violin_wood",!1)||jt(N0a,!1))?hs(Ae()):Ur(ue()),a=s.CLAUDE_CODE_HIDE_CWD?"":l?` + "`${t} in ${l.replace(/^https?:\\/\\//,\"\")}`" + `:t,m="Codex Plan",p=Rt().agent;return{version:o,cwd:a,billingType:m,agentName:p}}`
	return replaceClaude208Function(data, string(claude336RequiredLogoAnchor()), "function iji(i,r,t,n){", replacement)
}

func patchWhatsNewFeedFunction_2_1_336(data []byte) bool {
	const replacement = `var W=async(s,n)=>{return p("Claudodex Info\nThank you for using Claudodex!\nExperimental - treat it as such.\nhttps://github.com/bassner/claudodex/issues",n.applyMessageOp,s),null};`
	return replaceClaude208Function(data, `var W=async(s,n)=>{try{await ln(R7i(n.storageV5),500,"Timeout")}`, "function w(s){let a=k(19)", replacement)
}

func patchUsageFetchFunction_2_1_336(data []byte) bool {
	const anchor = `function Ge(e){switch(e.read){case void 0:case"plain":return"/api/oauth/usage";case"kind_fountain":return"/api/oauth/usage?kind_fountain=1";case"windows":return"/api/oauth/usage?skip_spend=1";case"cedar_ember":return`
	if bytes.Count(data, []byte(anchor)) != 1 {
		return false
	}
	start := bytes.Index(data, []byte(anchor))
	return replaceClaude208Function(data[start:], "async function Be(e,r,o,d){", "function be(e){return e===null?void 0:$e.recall(e)}", `async function Be(e,n,o,u){return Hs(n==="at_wall"?"api_usage_fetch_at_wall":n==="cedar_ember"?"api_usage_fetch_cedar_ember":n==="starry_waterfall"?"api_usage_fetch_starry_waterfall":"api_usage_fetch",async()=>{let b=(process.env.CLAUDE_LOCAL_OAUTH_API_BASE||"https://api.anthropic.com").replace(/\/$/,""),d=await fetch(b+o,{headers:{"Content-Type":"application/json"}});if(!d.ok)throw Error("Auth error: "+d.status);u?.(Date.parse(d.headers.get("date")));return await d.json()},Te)}`)
}

func patchModelPickerOptions_2_1_336(data []byte, modelCfg modelconfig.Config) bool {
	modelCfg = modelCfg.Normalize()
	replacement := `function CDX336(e){let n=(r)=>String(r??"").replaceAll("[1m]","").trim();if(e==null||e==="")return"opus";let t=n(e),o=` + quoteJSString(modelCfg.Opus) + `,z=` + quoteJSString(modelCfg.Sonnet) + `,h=` + quoteJSString(modelCfg.Haiku) + `,f=` + quoteJSString(modelCfg.Fable) + `;return(t===n(s.ANTHROPIC_DEFAULT_OPUS_MODEL)||t===n(o))?"opus":(t===n(s.ANTHROPIC_DEFAULT_SONNET_MODEL)||t===n(z))?"sonnet":(t===n(s.ANTHROPIC_DEFAULT_HAIKU_MODEL)||t===n(h))?"haiku":(t===n(s.ANTHROPIC_DEFAULT_FABLE_MODEL)||t===n(f))?"fable":e}function CDXOpts336(e=!1){let n=s,r=(v,l,d)=>({value:v,label:l,description:d,descriptionForModel:d});return[r("opus","Opus",n.ANTHROPIC_DEFAULT_OPUS_MODEL_NAME??n.ANTHROPIC_DEFAULT_OPUS_MODEL??` + quoteJSString(modelCfg.Opus) + `),r("sonnet","Sonnet",n.ANTHROPIC_DEFAULT_SONNET_MODEL_NAME??n.ANTHROPIC_DEFAULT_SONNET_MODEL??` + quoteJSString(modelCfg.Sonnet) + `),r("haiku","Haiku",n.ANTHROPIC_DEFAULT_HAIKU_MODEL_NAME??n.ANTHROPIC_DEFAULT_HAIKU_MODEL??` + quoteJSString(modelCfg.Haiku) + `),r("fable","Fable",n.ANTHROPIC_DEFAULT_FABLE_MODEL_NAME??n.ANTHROPIC_DEFAULT_FABLE_MODEL??` + quoteJSString(modelCfg.Fable) + `)]}function cKe(e=!1,r=null){return CDXOpts336(e)}`
	return replaceClaude208Function(data, "function cKe(e=!1,r=null){", "function xw(e){if(!xF())return e;", replacement)
}

func patchModelPickerSelectionValue_2_1_336(data []byte) bool {
	const replacement = `function dPd(e,r){if(r==null)return void 0;let n=CDX336(r),h=e.find(y=>y.value===n||CDX336(y.value)===n);return h?.value??n}`
	return replaceClaude208Function(data, "function dPd(e,r){", "function dp(){return!(Hr()||{}).availableModels", replacement)
}

func patchModelPickerDefaultFocus_2_1_336(data []byte) bool {
	const original = `function HB(h,F){return F===null?c_:dPd(h,F)??F}`
	const replacement = `function HB(h,F){return dPd(h,F??_t())??F??c_}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchConfiguredModelRecognition_2_1_336(data []byte) bool {
	// The native request recognizer calls a stub for non-Claude IDs. Reuse
	// the catalog-aware configured-model matcher for those IDs.
	const original = `function Vbe(e,r=At(e)){return z5(r)||_U(e,r)}`
	const replacement = `function Vbe(e,r=At(e)){return z5(r)||sIt(e)}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchAgentModelValidator_2_1_336(data []byte) bool {
	const original = `model:B(B5a).optional()`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, `model:n().optional()`)
}

func patchFastModeRuntimeFunctions_2_1_336(data []byte) bool {
	checks := []bool{
		replaceFirstFixed(data, `function dl(){return Ub()&&!s.CLAUDE_CODE_DISABLE_FAST_MODE}`, `function dl(){return!s.CLAUDE_CODE_DISABLE_FAST_MODE}`),
		replaceClaude208Function(data, `function f4t(e){`, `function i5e(){if(Ee()==="vertex")`, `function f4t(e){return"Codex"}`),
		replaceClaude208Function(data, `function i5e(){if(Ee()==="vertex")`, `function olr(e,r,o){`, `function i5e(){return"opus"}`),
		replaceFirstFixed(data, `function olr(e,r,o){if(!dl())return!1;return eIt(e,o)&&(yt()||nz()||r)}`, `function olr(e,r,o){return dl()&&!!e}`),
		replaceClaude208Function(data, `function rlr(e){if(!dl())`, `function Hht(e,r){`, `function rlr(e){return dl()&&(pe("flagSettings")?.fastMode===!0||Hht(Rt()))}`),
		replaceClaude208Function(data, `function Hht(e,r){`, `function slr(e,r,o){`, `function Hht(e,r){return e.fastMode===true}`),
		replaceClaude208Function(data, `function kA(e){let r=Ee(),o=Lb[r];`, `function oz(e,r){`, `function kA(e){return dl()}`),
		replaceClaude208Function(data, `function oz(e,r){`, `function hY(e,r){`, `function oz(e,r){return dl()&&(r!==void 0?!!r:Hht(Rt()))}`),
		replaceFirstFixed(data, `k={model:r.model,...dl()&&{fastMode:r.fastMode}}`, `k={model:r.model,fastMode:r.fastMode}`),
		replaceFirstFixed(data, `...Sr.gates.fastModeEnabled&&{fastMode:A.options.fastMode}`, `fastMode:A.options.fastMode`),
		replaceFirstFixed(data, `toolFreeHelper:o.toolFreeHelper,...dl()&&{fastMode:o.fastMode}`, `toolFreeHelper:o.toolFreeHelper,fastMode:o.fastMode`),
		replaceFirstFixed(data, `...dl()&&{fastMode:AD}`, `fastMode:AD`),
		replaceFirstFixed(data, `...dl()&&{fastMode:rlr(Ee()==="firstParty"?Pe??null:ke)}`, `fastMode:rlr(Ee()==="firstParty"?Pe??null:ke)`),
		replaceFirstFixed(data, `...dl()?{fastMode:AD}:!1`, `fastMode:AD`),
		replaceFirstFixed(data, `lV=dl()&&$e(()=>nz())&&!m4t()&&$e(()=>kA(ro))&&(Ee()==="firstParty"||$e(()=>kA(no.model)))&&!!no.fastMode&&_2n(ro)&&!Pu(Ont)&&!alr(no.model);`, `lV=!!no.fastMode;`),
	}
	for _, check := range checks {
		if !check {
			return false
		}
	}
	return true
}

func patchFastModePricing_2_1_336(data []byte) bool {
	const label = `vo=ms;bo=UI(No)??"Opus"`
	const subtitle = "const Mn=`High-speed mode for ${bo}. ${U9e()?\"Draws from usage credits\":\"Billed\"} at a higher rate. Separate rate limits apply.`"
	if bytes.Count(data, []byte(label)) != 1 || bytes.Count(data, []byte(subtitle)) != 1 {
		return false
	}
	return replaceClaude208Function(data, "function mlr(e){", "function Uhs(e){", `function mlr(e){return"Codex priority"}`) &&
		replaceFirstFixed(data, label, `vo=ms;bo=_t()`) &&
		replaceFirstFixed(data, subtitle, "const Mn=`High-speed mode for ${bo}. Separate Codex rate limits apply.`")
}

// Only Markdown opts in to resolving scheme-less destinations. The shared
// normalizer retains its native behavior for plugin URL and allowlist callers.
func patchRelativeMarkdownFileLinks_2_1_336(data []byte) bool {
	const original = `function K5r(r){let e=/^file:/i.test(r);if(!e){if(!(r.startsWith("/")&&!dr(r)))return r}let t=e?r.slice(5):r;if(t.startsWith("//")){if(t=t.slice(2),t==="localhost")t="/";else if(t.startsWith("localhost/"))t=t.slice(9)}let s=t.search(/[#?]/),u=s===-1?"":t.slice(s),l=s===-1?t:t.slice(0,s);if(l==="")return null;try{l=decodeURIComponent(l)}catch{}if(l=h(l),!nA(l))return null;let f=n(l)?l:c(ue(),l),i=E1(f);if(i===null)return null;let o=i+u;return L9a(o)?null:o}`
	const replacement = `function K5r(r,t){let e=/^file:/i.test(r);if(!e&&(t?/^[a-z][a-z0-9+.-]*:|^[#?]|^$/i.test(r)||dr(r):!(r.startsWith("/")&&!dr(r))))return r;let o=e?r.slice(5):r;if(o.startsWith("//"))o=o.slice(2).replace(/^localhost(?:\/|(?![\s\S]))/,"/");let a=o.search(/[#?]/),s=a<0?"":o.slice(a),l=a<0?o:o.slice(0,a);if(!l)return null;try{l=decodeURIComponent(l)}catch{}l=h(l);if(!nA(l))return null;let f=E1(n(l)?l:c(ue(),l));if(f===null)return null;return L9a(f+=s)?null:f}`
	const originalMarkdown = `function Te(e){let t=K5r(e);if(t===null||C6.test(t)||Se.test(t)||t!==t.trimEnd())return null;if(Ce.test(t))return t;let n=jir(t),r=n.some((i)=>/^file:/i.test(P9a(i)));return Gbi(t,n)||r?null:t}`
	const replacementMarkdown = `function Te(e){let t=K5r(e,1);if(t===null||C6.test(t)||Se.test(t)||t!==t.trimEnd())return null;if(Ce.test(t))return t;let n=jir(t),r=n.some(i=>/^file:/i.test(P9a(i)));return Gbi(t,n)||r?null:t}`
	if bytes.Count(data, []byte(original)) != 1 || bytes.Count(data, []byte(originalMarkdown)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement) && replaceFirstFixed(data, originalMarkdown, replacementMarkdown)
}

// Preserve the exact route for the catalog window cache. Claude still uses its
// canonical model key for shared per-model settings.
func patchAutoCompactCacheLookup_2_1_336(data []byte) bool {
	const lookup = `clientDataAutoCompactWindow:U0s(r)`
	const original = `function U0s(e){let o=(y)=>typeof y==="number"&&Number.isInteger(y)&&y>=AM?y:null,r=(y)=>{if(!b(y))return{window:null,present:!1};if(!Object.hasOwn(y,e))return{window:null,present:!1};return{window:o(kKe(y[e])),present:!0}},g=r(z3d("rowan_thicket")?.rowan_thicket),h=r(K3d());return{window:g.window??h.window,replacesDefault:h.present}}`
	const replacement = `function U0s(e){let n=e.toLowerCase(),o=At(e),r=y=>{let k=b(y)&&(Object.hasOwn(y,n)?n:Object.hasOwn(y,o)&&o);if(!k)return{window:null,present:!1};let v=kKe(y[k]);return{window:Number.isInteger(v)&&v>=AM?v:null,present:!0}},g=r(z3d("rowan_thicket")?.rowan_thicket),h=r(K3d());return{window:g.window??h.window,replacesDefault:h.present}}`
	if bytes.Count(data, []byte(lookup)) != 1 || bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement) &&
		replaceFirstFixed(data, lookup, `clientDataAutoCompactWindow:U0s(e)`)
}

func patchContextWarningHint_2_1_336(data []byte) bool {
	return replaceClaude208Function(data, `function _(e,o,n){let{source:r,window:d}=vg`, "export{Zoa,era,tra,nra,EKl,O$r}", `function _(e,o,n){return null}`)
}

// Suppress Anthropic's Opus/Sonnet 1_ upgrade hint in both the context
// footer and tips. Claudodex resolves context limits from the Codex catalog.
func patchContextUpgradeHint_2_1_336(data []byte) bool {
	const start = `function kat(e){let t=n();if(!t)return null;switch(e){case"warning":return`
	if bytes.Count(data, []byte(start)) != 1 {
		return false
	}
	return replaceClaude208Function(data, start, "\nexport{kat};", `function kat(e){return null}`)
}

func patchDefaultTierLabel_2_1_336(data []byte) bool {
	const target = "Default (recommended)"
	return bytes.Count(data, []byte(target)) == 4 && replaceAllFixed(data, target, "Sonnet")
}

func patchActiveHeaderBrand_2_1_336(data []byte) bool {
	const target = `K7o="Claude Code",MQr=`
	if bytes.Count(data, []byte(target)) != 1 {
		return false
	}
	return replaceFirstFixed(data, target, `K7o="Claudodex",  MQr=`)
}

func patchActiveFastModeBrand_2_1_336(data []byte) bool {
	// The native header derives its fast label from the model.
	return replaceClaude208Function(data, `function ypn(){`, `function f4t(e){`, `function ypn(){return"Codex"}`)
}

func patchResumeCommandHints_2_1_336(data []byte) bool {
	required := []struct {
		old           string
		replacement   string
		expectedCount int
	}{
		{"Resume this session with:", "Resume with Claudodex:   ", 3},
		{"Previous session saved \\xB7 resume with: claude --resume ", "Previous session saved \\xB7 resume: claudodex --resume ", 1},
		{"Run claude --continue or claude --resume to resume a session", "Run claudodex --resume to resume a session", 2},
		{"Run claude --resume to pick a session, or start a new one.", "Run claudodex -r to pick a session, or start a new one.", 2},
	}
	for _, target := range required {
		if bytes.Count(data, []byte(target.old)) != target.expectedCount || len(target.replacement) > len(target.old) {
			return false
		}
	}
	for _, target := range required {
		if !replaceAllFixed(data, target.old, target.replacement) {
			return false
		}
	}
	// The resume command is now built separately from the hint text. Keep the
	// original argument quoting and width handling, and change only the binary.
	const startMarker = `function ffl({sessionId:e,worktree:o,columns:r,envAssignment:a,launchFlags:l="",launcherProgram:c}){`
	const endMarker = `var vo="anthropic-plugin-directory"`
	start := bytes.Index(data, []byte(startMarker))
	if start < 0 {
		return false
	}
	end := bytes.Index(data[start:], []byte(endMarker))
	if end < 0 {
		return false
	}
	old := string(data[start : start+end])
	const oldCommand = "let p=a===void 0?\"claude\":`${a} claude`"
	const newCommand = `let p=(a===void 0?"":a+" ")+"claudodex"`
	if strings.Count(old, oldCommand) != 1 {
		return false
	}
	return replaceFirstFixed(data, old, strings.Replace(old, oldCommand, newCommand, 1))
}

func claude336SourceTransformationsForConfig(claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) []claude258Transformation {
	return []claude258Transformation{
		{"logo", func(data []byte) bool {
			return patchLogoDisplayDataFunction_2_1_336(data, claudodexVersion, claudeVersion)
		}},
		{"active-header-brand", patchActiveHeaderBrand_2_1_336},
		{"default-tier-label", patchDefaultTierLabel_2_1_336},
		{"whats-new", patchWhatsNewFeedFunction_2_1_336},
		{"usage", patchUsageFetchFunction_2_1_336},
		{"model-options", func(data []byte) bool { return patchModelPickerOptions_2_1_336(data, modelCfg) }},
		{"model-selection", patchModelPickerSelectionValue_2_1_336},
		{"model-default-focus", patchModelPickerDefaultFocus_2_1_336},
		{"configured-model-recognition", patchConfiguredModelRecognition_2_1_336},
		{"agent-model-validator", patchAgentModelValidator_2_1_336},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_336},
		{"active-fast-mode-brand", patchActiveFastModeBrand_2_1_336},
		{"fast-mode-pricing", patchFastModePricing_2_1_336},
		{"relative-markdown-file-links", patchRelativeMarkdownFileLinks_2_1_336},
		{"auto-compact-cache-lookup", patchAutoCompactCacheLookup_2_1_336},
		{"context-warning", patchContextWarningHint_2_1_336},
		{"context-upgrade-hint", patchContextUpgradeHint_2_1_336},
		{"resume-hints", patchResumeCommandHints_2_1_336},
		{"remote-control", func(data []byte) bool {
			for _, transformation := range claude336RemoteControlTransformations() {
				if !transformation.apply(data) {
					return false
				}
			}
			return true
		}},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude336UIBrandingReplacements)
		}},
	}
}

func claude336RemoteControlTransformations() []claude258Transformation {
	return []claude258Transformation{
		{"token", func(data []byte) bool {
			return replaceClaude208Function(data, `function tO(){return}function Ssn(e=mAe(),n){`, `async function aD(e){if(!(ae()&&e!==void 0))`, `function tO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}function Ssn(e=mAe(),n){return !tO()&&(_Be(e)||n!==void 0&&n!==io()?.accessToken&&_Be(e,!0))}function I0(){return tO()??(Dn()&&xt()&&!U0()?zhe(io())?.accessToken:void 0)}`)
		}},
		{"available", func(data []byte) bool {
			return replaceClaude208Function(data, `async function Ldi(e){if(EZe())return"not_signed_in";`, `var Y="Remote Control is disabled by your organization's policy.`, `async function Ldi(e){if(EZe())return"not_signed_in";if(o5())return"managed_disabled";if(r5())return"cloud_session";if(Ei())return"repl_mode";if(_Rt()==="denied")return"org_policy_denied";return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN?null:"not_signed_in"}`)
		}},
		{"enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `async function ypo(){let e=Spo();`, `function EZe(){return dBn()!==void 0}`, `async function ypo(){let e=Spo();if(e!==void 0)return l("not_signed_in",e);if(o5())return l("managed_disabled",sse);if(r5())return l("cloud_session","Remote Control is not available inside a cloud session.");if(Ei())return l("repl_mode","Remote Control is unavailable in this mode.");if(!process.env.CLAUDE_BRIDGE_OAUTH_TOKEN)return l("not_signed_in","Remote Control requires a normal Claude login. Run claude auth login outside Claudodex, then restart Claudodex.");await ITe();let r=_Rt();if(r==="unavailable")return l("policy_unverified",Ydi);if(r==="denied")return{reason:V(),code:"org_policy_denied",orgPolicyDenied:!0};return null}`)
		}},
		{"command-enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `function e(){if(pF()||XXo()||XNa())return!0;`, `var r={type:"local-jsx",name:"remote-control"`, `function e(){return!o5()&&!r5()}`)
		}},
		{"command-visible", func(data []byte) bool {
			return replaceFirstFixed(data, `isEnabled:e,get isHidden(){return!pF()},immediate:!0`, `isEnabled:e,get isHidden(){return!e()},immediate:!0`)
		}},
	}
}
