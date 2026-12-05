package launcher

import (
	"bytes"
	"strings"

	"github.com/bassner/claudodex/internal/modelconfig"
)

const claude337SHA = "75b51a9f6ec341865954479a8ea2096e4831222816712b51bb32ace1ee45657f"

var claudeUIPatch_2_1_337 = claudeUIPatchSpec{
	Version: "2.1.337",
	GOOS:    "darwin",
	GOARCH:  "arm64",
	SHA256:  claude337SHA,
	Apply:   applyClaudeUIPatches_2_1_337,
}

var claude337UIBrandingReplacements = func() []claude209UIBrandingReplacement {
	replacements := make([]claude209UIBrandingReplacement, 0, len(claude336UIBrandingReplacements))
	for _, replacement := range claude336UIBrandingReplacements {
		switch replacement.old {
		case "In plan mode, Claude will:",
			"Claude has written up a plan and is ready to execute. Would you like to proceed?":
			// The redesigned dialogs dropped these branded strings.
			continue
		}
		replacements = append(replacements, replacement)
	}
	return replacements
}()

func applyClaudeUIPatches_2_1_337(data []byte, claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) bool {
	if !validateClaude209UIBrandingReplacements(data, claude337UIBrandingReplacements) {
		return false
	}
	records, hashes, ok := claude281EmbeddedBunModuleHashes(data)
	if !ok {
		return false
	}
	for _, transformation := range claude337SourceTransformationsForConfig(claudodexVersion, claudeVersion, modelCfg) {
		if !transformation.apply(data) {
			return false
		}
	}
	applyClaudeUIFixedReplacements_2_1_208(data, modelCfg)
	return disableClaude281ChangedEmbeddedModuleBytecode(data, records, hashes)
}

func claude337RequiredLogoAnchor() []byte {
	return []byte("function vJt(){let e=r.DEMO_VERSION??")
}

func patchLogoDisplayDataFunction_2_1_337(data []byte, claudodexVersion, claudeVersion string) bool {
	replacement := `function vJt(){let o=r.DEMO_VERSION??` + quoteJSString(claudodexLogoVersion(claudodexVersion, claudeVersion)) + `,l=qAr(),t=r.DEMO_VERSION?"/code/claude":jn()&&(zt("tengu_violin_wood",!1)||zt(Hja,!1))?bs(we()):Kr(ue()),a=r.CLAUDE_CODE_HIDE_CWD?"":l?` + "`${t} in ${l.replace(/^https?:\\/\\//,\"\")}`" + `:t,m="Codex Plan",p=vt().agent;return{version:o,cwd:a,billingType:m,agentName:p}}`
	return replaceClaude208Function(data, string(claude337RequiredLogoAnchor()), "function Z3i(e,o,t,s){", replacement)
}

func patchWhatsNewFeedFunction_2_1_337(data []byte) bool {
	const replacement = `var W=async(r,n)=>{return p("Claudodex Info\nThank you for using Claudodex!\nExperimental - treat it as such.\nhttps://github.com/bassner/claudodex/issues",n.applyMessageOp,r),null};`
	return replaceClaude208Function(data, `var W=async(r,n)=>{try{await an(Xta(n.storageV5),500,"Timeout")}`, "function k(r){let a=A(19)", replacement)
}

func patchUsageFetchFunction_2_1_337(data []byte) bool {
	const anchor = `function yt(e){switch(e.read){case void 0:case"plain":return"/api/oauth/usage";case"kind_fountain":return"/api/oauth/usage?kind_fountain=1";case"windows":return"/api/oauth/usage?skip_spend=1";case"cedar_ember":return`
	if bytes.Count(data, []byte(anchor)) != 1 {
		return false
	}
	start := bytes.Index(data, []byte(anchor))
	return replaceClaude208Function(data[start:], "async function bt(e,o,s,d){", "function Ue(e){return e===null?void 0:wt.recall(e)}", `async function bt(e,n,o,u){return Fs(n==="at_wall"?"api_usage_fetch_at_wall":n==="cedar_ember"?"api_usage_fetch_cedar_ember":n==="starry_waterfall"?"api_usage_fetch_starry_waterfall":"api_usage_fetch",async()=>{let b=(process.env.CLAUDE_LOCAL_OAUTH_API_BASE||"https://api.anthropic.com").replace(/\/$/,""),d=await fetch(b+o,{headers:{"Content-Type":"application/json"}});if(!d.ok)throw Error("Auth error: "+d.status);u?.(Date.parse(d.headers.get("date")));return await d.json()},He)}`)
}

func patchModelPickerOptions_2_1_337(data []byte, modelCfg modelconfig.Config) bool {
	modelCfg = modelCfg.Normalize()
	replacement := `function CDX337(e){let n=(r)=>String(r??"").replaceAll("[1m]","").trim();if(e==null||e==="")return"opus";let t=n(e),o=` + quoteJSString(modelCfg.Opus) + `,z=` + quoteJSString(modelCfg.Sonnet) + `,h=` + quoteJSString(modelCfg.Haiku) + `,f=` + quoteJSString(modelCfg.Fable) + `;return(t===n(r.ANTHROPIC_DEFAULT_OPUS_MODEL)||t===n(o))?"opus":(t===n(r.ANTHROPIC_DEFAULT_SONNET_MODEL)||t===n(z))?"sonnet":(t===n(r.ANTHROPIC_DEFAULT_HAIKU_MODEL)||t===n(h))?"haiku":(t===n(r.ANTHROPIC_DEFAULT_FABLE_MODEL)||t===n(f))?"fable":e}function CDXOpts337(e=!1){let n=r,m=(v,l,d)=>({value:v,label:l,description:d,descriptionForModel:d});return[m("opus","Opus",n.ANTHROPIC_DEFAULT_OPUS_MODEL_NAME??n.ANTHROPIC_DEFAULT_OPUS_MODEL??` + quoteJSString(modelCfg.Opus) + `),m("sonnet","Sonnet",n.ANTHROPIC_DEFAULT_SONNET_MODEL_NAME??n.ANTHROPIC_DEFAULT_SONNET_MODEL??` + quoteJSString(modelCfg.Sonnet) + `),m("haiku","Haiku",n.ANTHROPIC_DEFAULT_HAIKU_MODEL_NAME??n.ANTHROPIC_DEFAULT_HAIKU_MODEL??` + quoteJSString(modelCfg.Haiku) + `),m("fable","Fable",n.ANTHROPIC_DEFAULT_FABLE_MODEL_NAME??n.ANTHROPIC_DEFAULT_FABLE_MODEL??` + quoteJSString(modelCfg.Fable) + `)]}function S5e(e=!1,n=null){return CDXOpts337(e)}`
	return replaceClaude208Function(data, "function S5e(e=!1,n=null){", "function Yn(e){if(!fU())return e;", replacement)
}

func patchModelPickerSelectionValue_2_1_337(data []byte) bool {
	const replacement = `function hFd(e,n){if(n==null)return void 0;let k=CDX337(n),h=e.find(y=>y.value===k||CDX337(y.value)===k);return h?.value??k}`
	return replaceClaude208Function(data, "function hFd(e,n){", "function un(){return!($r()||{}).availableModels", replacement)
}

func patchModelPickerDefaultFocus_2_1_337(data []byte) bool {
	const original = `function bU(h,U){return U===null?ux:hFd(h,U)??U}`
	const replacement = `function bU(h,U){return hFd(h,U??gt())??U??ux}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchConfiguredModelRecognition_2_1_337(data []byte) bool {
	// The native request recognizer calls a stub for non-Claude IDs. Reuse
	// the catalog-aware configured-model matcher for those IDs.
	const original = `function MAe(e,o=yt(e)){return J9(o)||kU(e,o)}`
	const replacement = `function MAe(e,o=yt(e)){return J9(o)||zLt(e)}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchAgentModelValidator_2_1_337(data []byte) bool {
	const original = `model:B(IZa).optional()`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, `model:n().optional()`)
}

func patchFastModeRuntimeFunctions_2_1_337(data []byte) bool {
	checks := []bool{
		replaceFirstFixed(data, `function fl(){return iS()&&!r.CLAUDE_CODE_DISABLE_FAST_MODE}`, `function fl(){return!r.CLAUDE_CODE_DISABLE_FAST_MODE}`),
		replaceClaude208Function(data, `function Lqt(e){`, `function F8e(){if(Ae()==="vertex")`, `function Lqt(e){return"Codex"}`),
		replaceClaude208Function(data, `function F8e(){if(Ae()==="vertex")`, `function Ffr(e,o,s){`, `function F8e(){return"opus"}`),
		replaceFirstFixed(data, `function Ffr(e,o,s){if(!fl())return!1;return ULt(e,s)&&(ht()||qV()||o)}`, `function Ffr(e,o,s){return fl()&&!!e}`),
		replaceClaude208Function(data, `function $fr(e){if(!fl())`, `function fyt(e,o){`, `function $fr(e){return fl()&&(fe("flagSettings")?.fastMode===!0||fyt(vt()))}`),
		replaceClaude208Function(data, `function fyt(e,o){`, `function Ufr(e,o,s){`, `function fyt(e,o){return e.fastMode===true}`),
		replaceClaude208Function(data, `function Pk(e){let o=Ae(),s=oS[o];`, `function YV(e,o){`, `function Pk(e){return fl()}`),
		replaceClaude208Function(data, `function YV(e,o){`, `function _X(e,o){`, `function YV(e,o){return fl()&&(o!==void 0?!!o:fyt(vt()))}`),
		replaceFirstFixed(data, `R={model:s.model,...fl()&&{fastMode:s.fastMode}}`, `R={model:s.model,fastMode:s.fastMode}`),
		replaceFirstFixed(data, `...rt.gates.fastModeEnabled&&{fastMode:A.options.fastMode}`, `fastMode:A.options.fastMode`),
		replaceFirstFixed(data, `toolFreeHelper:o.toolFreeHelper,...fl()&&{fastMode:o.fastMode}`, `toolFreeHelper:o.toolFreeHelper,fastMode:o.fastMode`),
		replaceFirstFixed(data, `...fl()&&{fastMode:mL}`, `fastMode:mL`),
		replaceFirstFixed(data, `...fl()&&{fastMode:$fr(Ae()==="firstParty"?we??null:Re)}`, `fastMode:$fr(Ae()==="firstParty"?we??null:Re)`),
		replaceFirstFixed(data, `...fl()?{fastMode:mL}:!1`, `fastMode:mL`),
		replaceFirstFixed(data, `f8=fl()&&ze(()=>qV())&&!Dqt()&&ze(()=>Pk(Yo))&&(Ae()==="firstParty"||ze(()=>Pk(no.model)))&&!!no.fastMode&&cVn(Yo)&&!oc(cst)&&!Wfr(no.model);`, `f8=!!no.fastMode;`),
	}
	for _, check := range checks {
		if !check {
			return false
		}
	}
	return true
}

func patchFastModePricing_2_1_337(data []byte) bool {
	const label = `vo=gs;ko=hP(zo)??"Opus"`
	const subtitle = "const Yn=`High-speed mode for ${ko}. ${uYe()?\"Draws from usage credits\":\"Billed\"} at a higher rate. Separate rate limits apply.`"
	if bytes.Count(data, []byte(label)) != 1 || bytes.Count(data, []byte(subtitle)) != 1 {
		return false
	}
	return replaceClaude208Function(data, "function Yfr(e){", "function Rbs(e){", `function Yfr(e){return"Codex priority"}`) &&
		replaceFirstFixed(data, label, `vo=gs;ko=gt()`) &&
		replaceFirstFixed(data, subtitle, "const Yn=`High-speed mode for ${ko}. Separate Codex rate limits apply.`")
}

// Only Markdown opts in to resolving scheme-less destinations. The shared
// normalizer retains its native behavior for plugin URL and allowlist callers.
func patchRelativeMarkdownFileLinks_2_1_337(data []byte) bool {
	const original = `function sJr(r){let e=/^file:/i.test(r);if(!e){if(!(r.startsWith("/")&&!lr(r)))return r}let t=e?r.slice(5):r;if(t.startsWith("//")){if(t=t.slice(2),t==="localhost")t="/";else if(t.startsWith("localhost/"))t=t.slice(9)}let s=t.search(/[#?]/),u=s===-1?"":t.slice(s),l=s===-1?t:t.slice(0,s);if(l==="")return null;try{l=decodeURIComponent(l)}catch{}if(l=h(l),!uk(l))return null;let f=n(l)?l:c(ue(),l),i=v$(f);if(i===null)return null;let o=i+u;return Tel(o)?null:o}`
	const replacement = `function sJr(r,t){let e=/^file:/i.test(r);if(!e&&(t?/^[a-z][a-z0-9+.-]*:|^[#?]|^$/i.test(r)||lr(r):!(r.startsWith("/")&&!lr(r))))return r;let o=e?r.slice(5):r;if(o.startsWith("//"))o=o.slice(2).replace(/^localhost(?:\/|(?![\s\S]))/,"/");let a=o.search(/[#?]/),s=a<0?"":o.slice(a),l=a<0?o:o.slice(0,a);if(!l)return null;try{l=decodeURIComponent(l)}catch{}l=h(l);if(!uk(l))return null;let f=v$(n(l)?l:c(ue(),l));if(f===null)return null;return Tel(f+=s)?null:f}`
	const originalMarkdown = `function Ee(e){let t=sJr(e);if(t===null||mz.test(t)||Re.test(t)||t!==t.trimEnd())return null;if(ke.test(t))return t;let n=bur(t),s=n.some((i)=>/^file:/i.test(Cel(i)));return HRi(t,n)||s?null:t}`
	const replacementMarkdown = `function Ee(e){let t=sJr(e,1);if(t===null||mz.test(t)||Re.test(t)||t!==t.trimEnd())return null;if(ke.test(t))return t;let n=bur(t),s=n.some(i=>/^file:/i.test(Cel(i)));return HRi(t,n)||s?null:t}`
	if bytes.Count(data, []byte(original)) != 1 || bytes.Count(data, []byte(originalMarkdown)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement) && replaceFirstFixed(data, originalMarkdown, replacementMarkdown)
}

// Preserve the exact route for the catalog window cache. Claude still uses its
// canonical model key for shared per-model settings.
func patchAutoCompactCacheLookup_2_1_337(data []byte) bool {
	const lookup = `clientDataAutoCompactWindow:DUs(s)`
	const original = `function DUs(e){let o=(y)=>typeof y==="number"&&Number.isInteger(y)&&y>=bI?y:null,s=(y)=>{if(!b(y))return{window:null,present:!1};if(!Object.hasOwn(y,e))return{window:null,present:!1};return{window:o(zVe(y[e])),present:!0}},g=s(wQd("rowan_thicket")?.rowan_thicket),h=s(bQd());return{window:g.window??h.window,replacesDefault:h.present}}`
	const replacement = `function DUs(e){let n=e.toLowerCase(),o=yt(e),s=y=>{let k=b(y)&&(Object.hasOwn(y,n)?n:Object.hasOwn(y,o)&&o);if(!k)return{window:null,present:!1};let v=zVe(y[k]);return{window:Number.isInteger(v)&&v>=bI?v:null,present:!0}},g=s(wQd("rowan_thicket")?.rowan_thicket),h=s(bQd());return{window:g.window??h.window,replacesDefault:h.present}}`
	if bytes.Count(data, []byte(lookup)) != 1 || bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement) &&
		replaceFirstFixed(data, lookup, `clientDataAutoCompactWindow:DUs(e)`)
}

func patchContextWarningHint_2_1_337(data []byte) bool {
	return replaceClaude208Function(data, `function _(e,o,n){let{source:s,window:d}=Hg`, "export{rua,sua,iua,aua,FJl,I2r}", `function _(e,o,n){return null}`)
}

// Suppress Anthropic's Opus/Sonnet 1_ upgrade hint in both the context
// footer and tips. Claudodex resolves context limits from the Codex catalog.
func patchContextUpgradeHint_2_1_337(data []byte) bool {
	const start = `function act(e){let t=n();if(!t)return null;switch(e){case"warning":return`
	if bytes.Count(data, []byte(start)) != 1 {
		return false
	}
	return replaceClaude208Function(data, start, "\nexport{act};", `function act(e){return null}`)
}

func patchDefaultTierLabel_2_1_337(data []byte) bool {
	const target = "Default (recommended)"
	return bytes.Count(data, []byte(target)) == 4 && replaceAllFixed(data, target, "Sonnet")
}

func patchActiveHeaderBrand_2_1_337(data []byte) bool {
	const target = `gZo="Claude Code",ars=`
	if bytes.Count(data, []byte(target)) != 1 {
		return false
	}
	return replaceFirstFixed(data, target, `gZo="Claudodex",  ars=`)
}

func patchActiveFastModeBrand_2_1_337(data []byte) bool {
	// The native header derives its fast label from the model.
	return replaceClaude208Function(data, `function Fgn(){let e=nn(JV(F8e()));`, `function Lqt(e){`, `function Fgn(){return"Codex"}`)
}

func patchResumeCommandHints_2_1_337(data []byte) bool {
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
	const startMarker = `function rwl({sessionId:e,worktree:o,columns:s,envAssignment:a,launchFlags:l="",launcherProgram:c}){`
	const endMarker = `var wo="anthropic-plugin-directory"`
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

func claude337SourceTransformationsForConfig(claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) []claude258Transformation {
	return []claude258Transformation{
		{"logo", func(data []byte) bool {
			return patchLogoDisplayDataFunction_2_1_337(data, claudodexVersion, claudeVersion)
		}},
		{"active-header-brand", patchActiveHeaderBrand_2_1_337},
		{"default-tier-label", patchDefaultTierLabel_2_1_337},
		{"whats-new", patchWhatsNewFeedFunction_2_1_337},
		{"usage", patchUsageFetchFunction_2_1_337},
		{"model-options", func(data []byte) bool { return patchModelPickerOptions_2_1_337(data, modelCfg) }},
		{"model-selection", patchModelPickerSelectionValue_2_1_337},
		{"model-default-focus", patchModelPickerDefaultFocus_2_1_337},
		{"configured-model-recognition", patchConfiguredModelRecognition_2_1_337},
		{"agent-model-validator", patchAgentModelValidator_2_1_337},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_337},
		{"active-fast-mode-brand", patchActiveFastModeBrand_2_1_337},
		{"fast-mode-pricing", patchFastModePricing_2_1_337},
		{"relative-markdown-file-links", patchRelativeMarkdownFileLinks_2_1_337},
		{"auto-compact-cache-lookup", patchAutoCompactCacheLookup_2_1_337},
		{"context-warning", patchContextWarningHint_2_1_337},
		{"context-upgrade-hint", patchContextUpgradeHint_2_1_337},
		{"resume-hints", patchResumeCommandHints_2_1_337},
		{"remote-control", func(data []byte) bool {
			for _, transformation := range claude337RemoteControlTransformations() {
				if !transformation.apply(data) {
					return false
				}
			}
			return true
		}},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude337UIBrandingReplacements)
		}},
	}
}

func claude337RemoteControlTransformations() []claude258Transformation {
	return []claude258Transformation{
		{"token", func(data []byte) bool {
			return replaceClaude208Function(data, `function UO(){return}function Bln(e=aEe(),n){`, `async function jD(e){if(!(ae()&&e!==void 0))`, `function UO(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}function Bln(e=aEe(),n){return !UO()&&(Dje(e)||n!==void 0&&n!==po()?.accessToken&&Dje(e,!0))}function gN(){return UO()??(Rn()&&Ot()&&!vN()?A_e(po())?.accessToken:void 0)}`)
		}},
		{"available", func(data []byte) bool {
			return replaceClaude208Function(data, `async function zhi(e){if(Jtt())return"not_signed_in";`, `var Uis="Remote Control is disabled by your organization's policy.`, `async function zhi(e){if(Jtt())return"not_signed_in";if(o9())return"managed_disabled";if(r9())return"cloud_session";if(Ei())return"repl_mode";if(Qxt()==="denied")return"org_policy_denied";return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN?null:"not_signed_in"}`)
		}},
		{"enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `async function i_o(){let e=a_o();`, `function Jtt(){return q2n()!==void 0}`, `async function i_o(){let e=a_o();if(e!==void 0)return l("not_signed_in",e);if(o9())return l("managed_disabled",iie);if(r9())return l("cloud_session","Remote Control is not available inside a cloud session.");if(Ei())return l("repl_mode","Remote Control is unavailable in this mode.");if(!process.env.CLAUDE_BRIDGE_OAUTH_TOKEN)return l("not_signed_in","Remote Control requires a normal Claude login. Run claude auth login outside Claudodex, then restart Claudodex.");await IRe();let r=Qxt();if(r==="unavailable")return l("policy_unverified",igi);if(r==="denied")return{reason:V(),code:"org_policy_denied",orgPolicyDenied:!0};return null}`)
		}},
		{"command-enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `function e(){if(f1()||Xer()||l2a())return!0;`, `var r={type:"local-jsx",name:"remote-control"`, `function e(){return!o9()&&!r9()}`)
		}},
		{"command-visible", func(data []byte) bool {
			return replaceFirstFixed(data, `isEnabled:e,get isHidden(){return!f1()},immediate:!0`, `isEnabled:e,get isHidden(){return!e()},immediate:!0`)
		}},
	}
}
