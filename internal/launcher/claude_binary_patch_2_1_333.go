package launcher

import (
	"bytes"
	"strings"

	"github.com/bassner/claudodex/internal/modelconfig"
)

const claude333SHA = "f6e6e83714cb7d73c65e2235e1df6a008f44e4668b3cfecc1dea9631c8159d12"

var claudeUIPatch_2_1_333 = claudeUIPatchSpec{
	Version: "2.1.333",
	GOOS:    "darwin",
	GOARCH:  "arm64",
	SHA256:  claude333SHA,
	Apply:   applyClaudeUIPatches_2_1_333,
}

var claude333UIBrandingReplacements = func() []claude209UIBrandingReplacement {
	replacements := append([]claude209UIBrandingReplacement(nil), claude329UIBrandingReplacements...)
	for i := range replacements {
		if replacements[i].old == "Fix with Claude" {
			replacements[i].expectedCount = 4
		}
	}
	return replacements
}()

func applyClaudeUIPatches_2_1_333(data []byte, claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) bool {
	if !validateClaude209UIBrandingReplacements(data, claude333UIBrandingReplacements) {
		return false
	}
	records, hashes, ok := claude281EmbeddedBunModuleHashes(data)
	if !ok {
		return false
	}
	for _, transformation := range claude333SourceTransformationsForConfig(claudodexVersion, claudeVersion, modelCfg) {
		if !transformation.apply(data) {
			return false
		}
	}
	applyClaudeUIFixedReplacements_2_1_208(data, modelCfg)
	return disableClaude281ChangedEmbeddedModuleBytecode(data, records, hashes)
}

func claude333RequiredLogoAnchor() []byte {
	return []byte("function B6t(){let i=s.DEMO_VERSION??")
}

func patchLogoDisplayDataFunction_2_1_333(data []byte, claudodexVersion, claudeVersion string) bool {
	replacement := `function B6t(){let o=s.DEMO_VERSION??` + quoteJSString(claudodexLogoVersion(claudodexVersion, claudeVersion)) + `,l=xnr(),t=s.DEMO_VERSION?"/code/claude":Wn()&&(Kt("tengu_violin_wood",!1)||Kt(Hca,!1))?Ms(Ae()):Wr(fe()),a=s.CLAUDE_CODE_HIDE_CWD?"":l?` + "`${t} in ${l.replace(/^https?:\\/\\//,\"\")}`" + `:t,m="Codex Plan",p=xt().agent;return{version:o,cwd:a,billingType:m,agentName:p}}`
	return replaceClaude208Function(data, string(claude333RequiredLogoAnchor()), "function Zwi(i,r,t,n){", replacement)
}

func patchWhatsNewFeedFunction_2_1_333(data []byte) bool {
	const replacement = `var W=async(s,n)=>{return p("Claudodex Info\nThank you for using Claudodex!\nExperimental - treat it as such.\nhttps://github.com/bassner/claudodex/issues",n.applyMessageOp,s),null};`
	return replaceClaude208Function(data, `var W=async(s,n)=>{try{await rn(lPi(n.storageV5),500,"Timeout")}`, "function L(s){let a=k(19)", replacement)
}

func patchUsageFetchFunction_2_1_333(data []byte) bool {
	const anchor = `function Fe(e){switch(e.read){case void 0:case"plain":return"/api/oauth/usage";case"windows":return"/api/oauth/usage?skip_spend=1";case"cedar_ember":return`
	if bytes.Count(data, []byte(anchor)) != 1 {
		return false
	}
	start := bytes.Index(data, []byte(anchor))
	return replaceClaude208Function(data[start:], "async function ze(e,n,r,d){", "function be(e){return e===null?void 0:Ge.recall(e)}", `async function ze(e,n,o,u){return ps(n==="at_wall"?"api_usage_fetch_at_wall":n==="cedar_ember"?"api_usage_fetch_cedar_ember":n==="starry_waterfall"?"api_usage_fetch_starry_waterfall":"api_usage_fetch",async()=>{let b=(process.env.CLAUDE_LOCAL_OAUTH_API_BASE||"https://api.anthropic.com").replace(/\/$/,""),d=await fetch(b+o,{headers:{"Content-Type":"application/json"}});if(!d.ok)throw Error("Auth error: "+d.status);u?.(Date.parse(d.headers.get("date")));return await d.json()},Ee)}`)
}

func patchModelPickerOptions_2_1_333(data []byte, modelCfg modelconfig.Config) bool {
	modelCfg = modelCfg.Normalize()
	replacement := `function CDX333(e){let n=(r)=>String(r??"").replaceAll("[1m]","").trim();if(e==null||e==="")return"opus";let t=n(e),o=` + quoteJSString(modelCfg.Opus) + `,z=` + quoteJSString(modelCfg.Sonnet) + `,h=` + quoteJSString(modelCfg.Haiku) + `,f=` + quoteJSString(modelCfg.Fable) + `;return(t===n(s.ANTHROPIC_DEFAULT_OPUS_MODEL)||t===n(o))?"opus":(t===n(s.ANTHROPIC_DEFAULT_SONNET_MODEL)||t===n(z))?"sonnet":(t===n(s.ANTHROPIC_DEFAULT_HAIKU_MODEL)||t===n(h))?"haiku":(t===n(s.ANTHROPIC_DEFAULT_FABLE_MODEL)||t===n(f))?"fable":e}function CDXOpts333(e=!1){let n=s,r=(v,l,d)=>({value:v,label:l,description:d,descriptionForModel:d});return[r("opus","Opus",n.ANTHROPIC_DEFAULT_OPUS_MODEL_NAME??n.ANTHROPIC_DEFAULT_OPUS_MODEL??` + quoteJSString(modelCfg.Opus) + `),r("sonnet","Sonnet",n.ANTHROPIC_DEFAULT_SONNET_MODEL_NAME??n.ANTHROPIC_DEFAULT_SONNET_MODEL??` + quoteJSString(modelCfg.Sonnet) + `),r("haiku","Haiku",n.ANTHROPIC_DEFAULT_HAIKU_MODEL_NAME??n.ANTHROPIC_DEFAULT_HAIKU_MODEL??` + quoteJSString(modelCfg.Haiku) + `),r("fable","Fable",n.ANTHROPIC_DEFAULT_FABLE_MODEL_NAME??n.ANTHROPIC_DEFAULT_FABLE_MODEL??` + quoteJSString(modelCfg.Fable) + `)]}function bwt(e=!1,n=null){return CDXOpts333(e)}`
	return replaceClaude208Function(data, "function bwt(e=!1,n=null){", "function pS(e,n){let r=XI()", replacement)
}

func patchModelPickerSelectionValue_2_1_333(data []byte) bool {
	const replacement = `function kXl(e,n){if(n==null)return void 0;let r=CDX333(n),h=e.find(y=>y.value===r||CDX333(y.value)===r);return h?.value??r}`
	return replaceClaude208Function(data, "function kXl(e,n){", "function th(){return!(hr()||{}).availableModels", replacement)
}

func patchModelPickerDefaultFocus_2_1_333(data []byte) bool {
	const original = `function aB(h,N){return N===null?$P:kXl(h,N)??N}`
	const replacement = `function aB(h,N){return kXl(h,N??ht())??N??$P}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchConfiguredModelRecognition_2_1_333(data []byte) bool {
	// The native picker already uses Ikt to recognize the four configured
	// ANTHROPIC_DEFAULT_*_MODEL targets. Its request recognizer instead calls a
	// stub returning false, so valid Codex targets emit an unknown-model warning.
	// Reuse native configured-target matching; unknown IDs still fail recognition.
	const original = `function jke(e,n=At(e)){return K4(n)||A0(e,n)}`
	const replacement = `function jke(e,n=At(e)){return K4(n)||Ikt(e)}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchAgentModelValidator_2_1_333(data []byte) bool {
	const original = `model:W(jfd).optional()`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, `model:o().optional()`)
}

func patchFastModeRuntimeFunctions_2_1_333(data []byte) bool {
	checks := []bool{
		replaceFirstFixed(data, `function Ba(){return hS()&&!s.CLAUDE_CODE_DISABLE_FAST_MODE}`, `function Ba(){return!s.CLAUDE_CODE_DISABLE_FAST_MODE}`),
		replaceClaude208Function(data, `function nUt(e){`, `function x6e(){`, `function nUt(e){return"Codex"}`),
		replaceClaude208Function(data, `function x6e(){`, `function F5o(e,n,r){`, `function x6e(){return"opus"}`),
		replaceFirstFixed(data, `function F5o(e,n,r){if(!Ba())return!1;return Rkt(e,r)&&(wt()||uG()||n)}`, `function F5o(e,n,r){return Ba()&&!!e}`),
		replaceClaude208Function(data, `function $5o(e){if(!Ba())`, `function mlt(e,n){`, `function $5o(e){return Ba()&&(ge("flagSettings")?.fastMode===!0||mlt(xt()))}`),
		replaceClaude208Function(data, `function mlt(e,n){`, `function fYr(e,n,r){`, `function mlt(e,n){return e.fastMode===true}`),
		replaceClaude208Function(data, `function hb(e){let n=ke(),r=mS[n];`, `function fG(e,n){`, `function hb(e){return Ba()}`),
		replaceClaude208Function(data, `function fG(e,n){`, `function t9(e,n){`, `function fG(e,n){return Ba()&&(n!==void 0?!!n:mlt(xt()))}`),
		replaceFirstFixed(data, `k={model:r.model,...Ba()&&{fastMode:r.fastMode}}`, `k={model:r.model,fastMode:r.fastMode}`),
		replaceFirstFixed(data, `...rt.gates.fastModeEnabled&&{fastMode:C.options.fastMode}`, `fastMode:C.options.fastMode`),
		replaceFirstFixed(data, `toolFreeHelper:n.toolFreeHelper,...Ba()&&{fastMode:n.fastMode}`, `toolFreeHelper:n.toolFreeHelper,fastMode:n.fastMode`),
		replaceFirstFixed(data, `...Ba()&&{fastMode:PD}`, `fastMode:PD`),
		replaceFirstFixed(data, `...Ba()&&{fastMode:$5o(ke()==="firstParty"?Ie??null:Fe)}`, `fastMode:$5o(ke()==="firstParty"?Ie??null:Fe)`),
		replaceFirstFixed(data, `...Ba()?{fastMode:PD}:!1`, `fastMode:PD`),
		replaceFirstFixed(data, `qY=Ba()&&Me(()=>uG())&&!rUt()&&Me(()=>hb(no))&&(ke()==="firstParty"||Me(()=>hb(Zn.model)))&&!!Zn.fastMode&&FPn(no)&&!tu(MYe)&&!B5o(Zn.model);`, `qY=!!Zn.fastMode;`),
	}
	for _, check := range checks {
		if !check {
			return false
		}
	}
	return true
}

func patchFastModePricing_2_1_333(data []byte) bool {
	const label = `Mo=as;To=jR(Ko)??"Opus"`
	const subtitle = "const In=`High-speed mode for ${To}. ${aze()?\"Draws from usage credits\":\"Billed\"} at a higher rate. Separate rate limits apply.`"
	if bytes.Count(data, []byte(label)) != 1 || bytes.Count(data, []byte(subtitle)) != 1 {
		return false
	}
	return replaceClaude208Function(data, "function q5o(e){", "function yYr(e){", `function q5o(e){return"Codex priority"}`) &&
		replaceFirstFixed(data, label, `Mo=as;To=ht()`) &&
		replaceFirstFixed(data, subtitle, "const In=`High-speed mode for ${To}. Separate Codex rate limits apply.`")
}

// Only Markdown opts in to resolving scheme-less destinations. The shared
// normalizer retains its native behavior for plugin URL and allowlist callers.
func patchRelativeMarkdownFileLinks_2_1_333(data []byte) bool {
	const original = `function b0r(r){let e=/^file:/i.test(r);if(!e){if(!(r.startsWith("/")&&!Qo(r)))return r}let t=e?r.slice(5):r;if(t.startsWith("//")){if(t=t.slice(2),t==="localhost")t="/";else if(t.startsWith("localhost/"))t=t.slice(9)}let s=t.search(/[#?]/),u=s===-1?"":t.slice(s),l=s===-1?t:t.slice(0,s);if(l==="")return null;try{l=decodeURIComponent(l)}catch{}if(l=h(l),!HA(l))return null;let f=n(l)?l:c(fe(),l),i=Xq(f);if(i===null)return null;let o=i+u;return uRa(o)?null:o}`
	const replacement = `function b0r(r,t){let e=/^file:/i.test(r);if(!e&&(t?/^[a-z][a-z0-9+.-]*:|^[#?]|^$/i.test(r)||Qo(r):!(r.startsWith("/")&&!Qo(r))))return r;let o=e?r.slice(5):r;if(o.startsWith("//"))o=o.slice(2).replace(/^localhost(?:\/|(?![\s\S]))/,"/");let a=o.search(/[#?]/),s=a<0?"":o.slice(a),l=a<0?o:o.slice(0,a);if(!l)return null;try{l=decodeURIComponent(l)}catch{}l=h(l);if(!HA(l))return null;let f=Xq(n(l)?l:c(fe(),l));if(f===null)return null;return uRa(f+=s)?null:f}`
	const originalMarkdown = `function pe(e){let t=b0r(e);if(t===null||Yj.test(t)||Ee.test(t)||t!==t.trimEnd())return null;if(ke.test(t))return t;let n=_qo(t),r=n.some((i)=>/^file:/i.test(cRa(i)));return XJs(t,n)||r?null:t}`
	const replacementMarkdown = `function pe(e){let t=b0r(e,1);if(t===null||Yj.test(t)||Ee.test(t)||t!==t.trimEnd())return null;if(ke.test(t))return t;let n=_qo(t),r=n.some(i=>/^file:/i.test(cRa(i)));return XJs(t,n)||r?null:t}`
	if bytes.Count(data, []byte(original)) != 1 || bytes.Count(data, []byte(originalMarkdown)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement) && replaceFirstFixed(data, originalMarkdown, replacementMarkdown)
}

func patchContextWarningHint_2_1_333(data []byte) bool {
	return replaceClaude208Function(data, `function M(e,o,n){let{source:r,window:d}=ib`, "export{tUi,nUi,oUi,rUi,oAl,ckr}", `function M(e,o,n){return null}`)
}

// Suppress Anthropic's Opus/Sonnet 1M upgrade hint in both the context
// footer and tips. Claudodex resolves context limits from the Codex catalog.
func patchContextUpgradeHint_2_1_333(data []byte) bool {
	const start = `function oet(e){let t=n();if(!t)return null;switch(e){case"warning":return`
	if bytes.Count(data, []byte(start)) != 1 {
		return false
	}
	return replaceClaude208Function(data, start, "\nexport{oet};", `function oet(e){return null}`)
}

func patchDefaultTierLabel_2_1_333(data []byte) bool {
	const target = "Default (recommended)"
	return bytes.Count(data, []byte(target)) == 4 && replaceAllFixed(data, target, "Sonnet")
}

func patchActiveHeaderBrand_2_1_333(data []byte) bool {
	const target = `var IYe="Claude Code";function DYe(h){`
	if bytes.Count(data, []byte(target)) != 1 {
		return false
	}
	return replaceFirstFixed(data, target, `var IYe="Claudodex  ";function DYe(h){`)
}

func patchActiveFastModeBrand_2_1_333(data []byte) bool {
	// The native header derives its fast label from the model.
	return replaceClaude208Function(data, `function Hnn(){`, `function nUt(e){`, `function Hnn(){return"Codex"}`)
}

func patchResumeCommandHints_2_1_333(data []byte) bool {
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
	const startMarker = `function wxd({sessionId:e,worktree:n,columns:r,envAssignment:a,launchFlags:l="",launcherProgram:c}){`
	const endMarker = `var ho="anthropic-plugin-directory"`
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

func claude333SourceTransformationsForConfig(claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) []claude258Transformation {
	return []claude258Transformation{
		{"logo", func(data []byte) bool {
			return patchLogoDisplayDataFunction_2_1_333(data, claudodexVersion, claudeVersion)
		}},
		{"active-header-brand", patchActiveHeaderBrand_2_1_333},
		{"default-tier-label", patchDefaultTierLabel_2_1_333},
		{"whats-new", patchWhatsNewFeedFunction_2_1_333},
		{"usage", patchUsageFetchFunction_2_1_333},
		{"model-options", func(data []byte) bool { return patchModelPickerOptions_2_1_333(data, modelCfg) }},
		{"model-selection", patchModelPickerSelectionValue_2_1_333},
		{"model-default-focus", patchModelPickerDefaultFocus_2_1_333},
		{"configured-model-recognition", patchConfiguredModelRecognition_2_1_333},
		{"agent-model-validator", patchAgentModelValidator_2_1_333},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_333},
		{"active-fast-mode-brand", patchActiveFastModeBrand_2_1_333},
		{"fast-mode-pricing", patchFastModePricing_2_1_333},
		{"relative-markdown-file-links", patchRelativeMarkdownFileLinks_2_1_333},
		{"context-warning", patchContextWarningHint_2_1_333},
		{"context-upgrade-hint", patchContextUpgradeHint_2_1_333},
		{"resume-hints", patchResumeCommandHints_2_1_333},
		{"remote-control", func(data []byte) bool {
			for _, transformation := range claude333RemoteControlTransformations() {
				if !transformation.apply(data) {
					return false
				}
			}
			return true
		}},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude333UIBrandingReplacements)
		}},
	}
}

func claude333RemoteControlTransformations() []claude258Transformation {
	return []claude258Transformation{
		{"token", func(data []byte) bool {
			return replaceClaude208Function(data, `function NI(){return}function BYt(e=V_e(),n){`, `async function EN(e){if(!(ae()&&e!==void 0))`, `function NI(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}function BYt(e=V_e(),n){return !NI()&&(oNe(e)||n!==void 0&&n!==po()?.accessToken&&oNe(e,!0))}function y7(){return NI()??(Un()&&Rt()&&!CM()?$ue(po())?.accessToken:void 0)}`)
		}},
		{"available", func(data []byte) bool {
			return replaceClaude208Function(data, `async function gKs(e){if(V9e())return"not_signed_in";`, `var Y="Remote Control is disabled by your organization's policy.`, `async function gKs(e){if(V9e())return"not_signed_in";if(f4())return"managed_disabled";if(p4())return"cloud_session";if(Vs())return"repl_mode";if(jwt()==="denied")return"org_policy_denied";return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN?null:"not_signed_in"}`)
		}},
		{"enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `async function aeo(){let e=leo();`, `function V9e(){return xxn()!==void 0}`, `async function aeo(){let e=leo();if(e!==void 0)return l("not_signed_in",e);if(f4())return l("managed_disabled",lge);if(p4())return l("cloud_session","Remote Control is not available inside a cloud session.");if(Vs())return l("repl_mode","Remote Control is unavailable in this mode.");if(!process.env.CLAUDE_BRIDGE_OAUTH_TOKEN)return l("not_signed_in","Remote Control requires a normal Claude login. Run claude auth login outside Claudodex, then restart Claudodex.");await iAe();let r=jwt();if(r==="unavailable")return l("policy_unverified",HKs);if(r==="denied")return{reason:V(),code:"org_policy_denied",orgPolicyDenied:!0};return null}`)
		}},
		{"command-enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `function e(){if(_U()||tGo()||xma())return!0;`, `var r={type:"local-jsx",name:"remote-control"`, `function e(){return!f4()&&!p4()}`)
		}},
		{"command-visible", func(data []byte) bool {
			return replaceFirstFixed(data, `isEnabled:e,get isHidden(){return!_U()},immediate:!0`, `isEnabled:e,get isHidden(){return!e()},immediate:!0`)
		}},
	}
}
