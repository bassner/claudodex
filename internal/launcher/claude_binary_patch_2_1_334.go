package launcher

import (
	"bytes"
	"strings"

	"github.com/bassner/claudodex/internal/modelconfig"
)

const claude334SHA = "99400f510692e6ff7ce1a5b816c2e88ad5ac8f67e4aac6dfca57d3ac6f6a127d"

var claudeUIPatch_2_1_334 = claudeUIPatchSpec{
	Version: "2.1.334",
	GOOS:    "darwin",
	GOARCH:  "arm64",
	SHA256:  claude334SHA,
	Apply:   applyClaudeUIPatches_2_1_334,
}

var claude334UIBrandingReplacements = func() []claude209UIBrandingReplacement {
	replacements := append([]claude209UIBrandingReplacement(nil), claude329UIBrandingReplacements...)
	for i := range replacements {
		if replacements[i].old == "Fix with Claude" {
			replacements[i].expectedCount = 4
		}
	}
	return replacements
}()

func applyClaudeUIPatches_2_1_334(data []byte, claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) bool {
	if !validateClaude209UIBrandingReplacements(data, claude334UIBrandingReplacements) {
		return false
	}
	records, hashes, ok := claude281EmbeddedBunModuleHashes(data)
	if !ok {
		return false
	}
	for _, transformation := range claude334SourceTransformationsForConfig(claudodexVersion, claudeVersion, modelCfg) {
		if !transformation.apply(data) {
			return false
		}
	}
	applyClaudeUIFixedReplacements_2_1_208(data, modelCfg)
	return disableClaude281ChangedEmbeddedModuleBytecode(data, records, hashes)
}

func claude334RequiredLogoAnchor() []byte {
	return []byte("function g4t(){let i=s.DEMO_VERSION??")
}

func patchLogoDisplayDataFunction_2_1_334(data []byte, claudodexVersion, claudeVersion string) bool {
	replacement := `function g4t(){let o=s.DEMO_VERSION??` + quoteJSString(claudodexLogoVersion(claudodexVersion, claudeVersion)) + `,l=ddr(),t=s.DEMO_VERSION?"/code/claude":Vn()&&(zt("tengu_violin_wood",!1)||zt(Ywa,!1))?Ns(Ae()):Dr(fe()),a=s.CLAUDE_CODE_HIDE_CWD?"":l?` + "`${t} in ${l.replace(/^https?:\\/\\//,\"\")}`" + `:t,m="Codex Plan",p=Pt().agent;return{version:o,cwd:a,billingType:m,agentName:p}}`
	return replaceClaude208Function(data, string(claude334RequiredLogoAnchor()), "function exi(i,r,t,n){", replacement)
}

func patchWhatsNewFeedFunction_2_1_334(data []byte) bool {
	const replacement = `var W=async(s,n)=>{return p("Claudodex Info\nThank you for using Claudodex!\nExperimental - treat it as such.\nhttps://github.com/bassner/claudodex/issues",n.applyMessageOp,s),null};`
	return replaceClaude208Function(data, `var W=async(s,n)=>{try{await an(vUi(n.storageV5),500,"Timeout")}`, "function L(s){let a=k(19)", replacement)
}

func patchUsageFetchFunction_2_1_334(data []byte) bool {
	const anchor = `function Fe(e){switch(e.read){case void 0:case"plain":return"/api/oauth/usage";case"windows":return"/api/oauth/usage?skip_spend=1";case"cedar_ember":return`
	if bytes.Count(data, []byte(anchor)) != 1 {
		return false
	}
	start := bytes.Index(data, []byte(anchor))
	return replaceClaude208Function(data[start:], "async function ze(e,n,r,d){", "function _e(e){return e===null?void 0:$e.recall(e)}", `async function ze(e,n,o,u){return Cs(n==="at_wall"?"api_usage_fetch_at_wall":n==="cedar_ember"?"api_usage_fetch_cedar_ember":n==="starry_waterfall"?"api_usage_fetch_starry_waterfall":"api_usage_fetch",async()=>{let b=(process.env.CLAUDE_LOCAL_OAUTH_API_BASE||"https://api.anthropic.com").replace(/\/$/,""),d=await fetch(b+o,{headers:{"Content-Type":"application/json"}});if(!d.ok)throw Error("Auth error: "+d.status);u?.(Date.parse(d.headers.get("date")));return await d.json()},Re)}`)
}

func patchModelPickerOptions_2_1_334(data []byte, modelCfg modelconfig.Config) bool {
	modelCfg = modelCfg.Normalize()
	replacement := `function CDX334(e){let n=(r)=>String(r??"").replaceAll("[1m]","").trim();if(e==null||e==="")return"opus";let t=n(e),o=` + quoteJSString(modelCfg.Opus) + `,z=` + quoteJSString(modelCfg.Sonnet) + `,h=` + quoteJSString(modelCfg.Haiku) + `,f=` + quoteJSString(modelCfg.Fable) + `;return(t===n(s.ANTHROPIC_DEFAULT_OPUS_MODEL)||t===n(o))?"opus":(t===n(s.ANTHROPIC_DEFAULT_SONNET_MODEL)||t===n(z))?"sonnet":(t===n(s.ANTHROPIC_DEFAULT_HAIKU_MODEL)||t===n(h))?"haiku":(t===n(s.ANTHROPIC_DEFAULT_FABLE_MODEL)||t===n(f))?"fable":e}function CDXOpts334(e=!1){let n=s,r=(v,l,d)=>({value:v,label:l,description:d,descriptionForModel:d});return[r("opus","Opus",n.ANTHROPIC_DEFAULT_OPUS_MODEL_NAME??n.ANTHROPIC_DEFAULT_OPUS_MODEL??` + quoteJSString(modelCfg.Opus) + `),r("sonnet","Sonnet",n.ANTHROPIC_DEFAULT_SONNET_MODEL_NAME??n.ANTHROPIC_DEFAULT_SONNET_MODEL??` + quoteJSString(modelCfg.Sonnet) + `),r("haiku","Haiku",n.ANTHROPIC_DEFAULT_HAIKU_MODEL_NAME??n.ANTHROPIC_DEFAULT_HAIKU_MODEL??` + quoteJSString(modelCfg.Haiku) + `),r("fable","Fable",n.ANTHROPIC_DEFAULT_FABLE_MODEL_NAME??n.ANTHROPIC_DEFAULT_FABLE_MODEL??` + quoteJSString(modelCfg.Fable) + `)]}function X6e(e=!1,n=null){return CDXOpts334(e)}`
	return replaceClaude208Function(data, "function X6e(e=!1,n=null){", "function Sw(e,n){let r=UP()", replacement)
}

func patchModelPickerSelectionValue_2_1_334(data []byte) bool {
	const replacement = `function wld(e,n){if(n==null)return void 0;let r=CDX334(n),h=e.find(y=>y.value===r||CDX334(y.value)===r);return h?.value??r}`
	return replaceClaude208Function(data, "function wld(e,n){", "function sp(){return!(Ar()||{}).availableModels", replacement)
}

func patchModelPickerDefaultFocus_2_1_334(data []byte) bool {
	const original = `function NB(h,F){return F===null?bT:wld(h,F)??F}`
	const replacement = `function NB(h,F){return wld(h,F??ht())??F??bT}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchConfiguredModelRecognition_2_1_334(data []byte) bool {
	// The native request recognizer calls a stub for non-Claude IDs. Reuse
	// the catalog-aware configured-model matcher for those IDs.
	const original = `function HCe(e,n=St(e)){return $K(n)||F0(e,n)}`
	const replacement = `function HCe(e,n=St(e)){return $K(n)||BTt(e)}`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement)
}

func patchAgentModelValidator_2_1_334(data []byte) bool {
	const original = `model:B(nCd).optional()`
	if bytes.Count(data, []byte(original)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, `model:o().optional()`)
}

func patchFastModeRuntimeFunctions_2_1_334(data []byte) bool {
	checks := []bool{
		replaceFirstFixed(data, `function Ya(){return AS()&&!s.CLAUDE_CODE_DISABLE_FAST_MODE}`, `function Ya(){return!s.CLAUDE_CODE_DISABLE_FAST_MODE}`),
		replaceClaude208Function(data, `function Cjt(e){`, `function Kze(){`, `function Cjt(e){return"Codex"}`),
		replaceClaude208Function(data, `function Kze(){`, `function JJo(e,n,r){`, `function Kze(){return"opus"}`),
		replaceFirstFixed(data, `function JJo(e,n,r){if(!Ya())return!1;return DTt(e,r)&&(bt()||o6()||n)}`, `function JJo(e,n,r){return Ya()&&!!e}`),
		replaceClaude208Function(data, `function QJo(e){if(!Ya())`, `function tut(e,n){`, `function QJo(e){return Ya()&&(he("flagSettings")?.fastMode===!0||tut(Pt()))}`),
		replaceClaude208Function(data, `function tut(e,n){`, `function Ins(e,n,r){`, `function tut(e,n){return e.fastMode===true}`),
		replaceClaude208Function(data, `function vb(e){let n=ke(),r=kS[n];`, `function r6(e,n){`, `function vb(e){return Ya()}`),
		replaceClaude208Function(data, `function r6(e,n){`, `function n8(e,n){`, `function r6(e,n){return Ya()&&(n!==void 0?!!n:tut(Pt()))}`),
		replaceFirstFixed(data, `k={model:r.model,...Ya()&&{fastMode:r.fastMode}}`, `k={model:r.model,fastMode:r.fastMode}`),
		replaceFirstFixed(data, `...at.gates.fastModeEnabled&&{fastMode:b.options.fastMode}`, `fastMode:b.options.fastMode`),
		replaceFirstFixed(data, `toolFreeHelper:n.toolFreeHelper,...Ya()&&{fastMode:n.fastMode}`, `toolFreeHelper:n.toolFreeHelper,fastMode:n.fastMode`),
		replaceFirstFixed(data, `...Ya()&&{fastMode:jD}`, `fastMode:jD`),
		replaceFirstFixed(data, `...Ya()&&{fastMode:QJo(ke()==="firstParty"?Me??null:Fe)}`, `fastMode:QJo(ke()==="firstParty"?Me??null:Fe)`),
		replaceFirstFixed(data, `...Ya()?{fastMode:jD}:!1`, `fastMode:jD`),
		replaceFirstFixed(data, `aB=Ya()&&De(()=>o6())&&!vjt()&&De(()=>vb(co))&&(ke()==="firstParty"||De(()=>vb(Xn.model)))&&!!Xn.fastMode&&fNn(co)&&!ql(uQe)&&!eQo(Xn.model);`, `aB=!!Xn.fastMode;`),
	}
	for _, check := range checks {
		if !check {
			return false
		}
	}
	return true
}

func patchFastModePricing_2_1_334(data []byte) bool {
	const label = `Co=Gr;bo=mH(Uo)??"Opus"`
	const subtitle = "const Dn=`High-speed mode for ${bo}. ${P4e()?\"Draws from usage credits\":\"Billed\"} at a higher rate. Separate rate limits apply.`"
	if bytes.Count(data, []byte(label)) != 1 || bytes.Count(data, []byte(subtitle)) != 1 {
		return false
	}
	return replaceClaude208Function(data, "function aQo(e){", "function Fns(e){", `function aQo(e){return"Codex priority"}`) &&
		replaceFirstFixed(data, label, `Co=Gr;bo=ht()`) &&
		replaceFirstFixed(data, subtitle, "const Dn=`High-speed mode for ${bo}. Separate Codex rate limits apply.`")
}

// Only Markdown opts in to resolving scheme-less destinations. The shared
// normalizer retains its native behavior for plugin URL and allowlist callers.
func patchRelativeMarkdownFileLinks_2_1_334(data []byte) bool {
	const original = `function uWr(r){let e=/^file:/i.test(r);if(!e){if(!(r.startsWith("/")&&!dr(r)))return r}let t=e?r.slice(5):r;if(t.startsWith("//")){if(t=t.slice(2),t==="localhost")t="/";else if(t.startsWith("localhost/"))t=t.slice(9)}let s=t.search(/[#?]/),u=s===-1?"":t.slice(s),l=s===-1?t:t.slice(0,s);if(l==="")return null;try{l=decodeURIComponent(l)}catch{}if(l=h(l),!Pb(l))return null;let f=n(l)?l:c(fe(),l),i=qq(f);if(i===null)return null;let o=i+u;return lNa(o)?null:o}`
	const replacement = `function uWr(r,t){let e=/^file:/i.test(r);if(!e&&(t?/^[a-z][a-z0-9+.-]*:|^[#?]|^$/i.test(r)||dr(r):!(r.startsWith("/")&&!dr(r))))return r;let o=e?r.slice(5):r;if(o.startsWith("//"))o=o.slice(2).replace(/^localhost(?:\/|(?![\s\S]))/,"/");let a=o.search(/[#?]/),s=a<0?"":o.slice(a),l=a<0?o:o.slice(0,a);if(!l)return null;try{l=decodeURIComponent(l)}catch{}l=h(l);if(!Pb(l))return null;let f=qq(n(l)?l:c(fe(),l));if(f===null)return null;return lNa(f+=s)?null:f}`
	const originalMarkdown = `function me(e){let t=uWr(e);if(t===null||N2.test(t)||Te.test(t)||t!==t.trimEnd())return null;if(_e.test(t))return t;let n=OXo(t),r=n.some((i)=>/^file:/i.test(aNa(i)));return Sii(t,n)||r?null:t}`
	const replacementMarkdown = `function me(e){let t=uWr(e,1);if(t===null||N2.test(t)||Te.test(t)||t!==t.trimEnd())return null;if(_e.test(t))return t;let n=OXo(t),r=n.some(i=>/^file:/i.test(aNa(i)));return Sii(t,n)||r?null:t}`
	if bytes.Count(data, []byte(original)) != 1 || bytes.Count(data, []byte(originalMarkdown)) != 1 {
		return false
	}
	return replaceFirstFixed(data, original, replacement) && replaceFirstFixed(data, originalMarkdown, replacementMarkdown)
}

func patchContextWarningHint_2_1_334(data []byte) bool {
	return replaceClaude208Function(data, `function M(e,o,n){let{source:r,window:d}=m_`, "export{C3i,T3i,v3i,R3i,gPl,nxr}", `function M(e,o,n){return null}`)
}

// Suppress Anthropic's Opus/Sonnet 1M upgrade hint in both the context
// footer and tips. Claudodex resolves context limits from the Codex catalog.
func patchContextUpgradeHint_2_1_334(data []byte) bool {
	const start = `function Vnt(e){let t=n();if(!t)return null;switch(e){case"warning":return`
	if bytes.Count(data, []byte(start)) != 1 {
		return false
	}
	return replaceClaude208Function(data, start, "\nexport{Vnt};", `function Vnt(e){return null}`)
}

func patchDefaultTierLabel_2_1_334(data []byte) bool {
	const target = "Default (recommended)"
	return bytes.Count(data, []byte(target)) == 4 && replaceAllFixed(data, target, "Sonnet")
}

func patchActiveHeaderBrand_2_1_334(data []byte) bool {
	const target = `var $2e="Claude Code";function V2e(h){`
	if bytes.Count(data, []byte(target)) != 1 {
		return false
	}
	return replaceFirstFixed(data, target, `var $2e="Claudodex  ";function V2e(h){`)
}

func patchActiveFastModeBrand_2_1_334(data []byte) bool {
	// The native header derives its fast label from the model.
	return replaceClaude208Function(data, `function bin(){`, `function Cjt(e){`, `function bin(){return"Codex"}`)
}

func patchResumeCommandHints_2_1_334(data []byte) bool {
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
	const startMarker = `function Q8a({sessionId:e,worktree:n,columns:r,envAssignment:a,launchFlags:l="",launcherProgram:c}){`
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

func claude334SourceTransformationsForConfig(claudodexVersion, claudeVersion string, modelCfg modelconfig.Config) []claude258Transformation {
	return []claude258Transformation{
		{"logo", func(data []byte) bool {
			return patchLogoDisplayDataFunction_2_1_334(data, claudodexVersion, claudeVersion)
		}},
		{"active-header-brand", patchActiveHeaderBrand_2_1_334},
		{"default-tier-label", patchDefaultTierLabel_2_1_334},
		{"whats-new", patchWhatsNewFeedFunction_2_1_334},
		{"usage", patchUsageFetchFunction_2_1_334},
		{"model-options", func(data []byte) bool { return patchModelPickerOptions_2_1_334(data, modelCfg) }},
		{"model-selection", patchModelPickerSelectionValue_2_1_334},
		{"model-default-focus", patchModelPickerDefaultFocus_2_1_334},
		{"configured-model-recognition", patchConfiguredModelRecognition_2_1_334},
		{"agent-model-validator", patchAgentModelValidator_2_1_334},
		{"fast-mode", patchFastModeRuntimeFunctions_2_1_334},
		{"active-fast-mode-brand", patchActiveFastModeBrand_2_1_334},
		{"fast-mode-pricing", patchFastModePricing_2_1_334},
		{"relative-markdown-file-links", patchRelativeMarkdownFileLinks_2_1_334},
		{"context-warning", patchContextWarningHint_2_1_334},
		{"context-upgrade-hint", patchContextUpgradeHint_2_1_334},
		{"resume-hints", patchResumeCommandHints_2_1_334},
		{"remote-control", func(data []byte) bool {
			for _, transformation := range claude334RemoteControlTransformations() {
				if !transformation.apply(data) {
					return false
				}
			}
			return true
		}},
		{"branding", func(data []byte) bool {
			return applyClaude209UIBrandingReplacements(data, claude334UIBrandingReplacements)
		}},
	}
}

func claude334RemoteControlTransformations() []claude258Transformation {
	return []claude258Transformation{
		{"token", func(data []byte) bool {
			return replaceClaude208Function(data, `function EP(){return}function dZt(e=TSe(),n){`, `async function gF(e){if(!(ae()&&e!==void 0))`, `function EP(){return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN||void 0}function dZt(e=TSe(),n){return !EP()&&(VFe(e)||n!==void 0&&n!==go()?.accessToken&&VFe(e,!0))}function bY(){return EP()??(Un()&&Ot()&&!gD()?tpe(go())?.accessToken:void 0)}`)
		}},
		{"available", func(data []byte) bool {
			return replaceClaude208Function(data, `async function pXs(e){if(aYe())return"not_signed_in";`, `var Y="Remote Control is disabled by your organization's policy.`, `async function pXs(e){if(aYe())return"not_signed_in";if(eK())return"managed_disabled";if(tK())return"cloud_session";if(ci())return"repl_mode";if(Ckt()==="denied")return"org_policy_denied";return process.env.CLAUDE_BRIDGE_OAUTH_TOKEN?null:"not_signed_in"}`)
		}},
		{"enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `async function Lro(){let e=Mro();`, `function aYe(){return PMn()!==void 0}`, `async function Lro(){let e=Mro();if(e!==void 0)return l("not_signed_in",e);if(eK())return l("managed_disabled",C_e);if(tK())return l("cloud_session","Remote Control is not available inside a cloud session.");if(ci())return l("repl_mode","Remote Control is unavailable in this mode.");if(!process.env.CLAUDE_BRIDGE_OAUTH_TOKEN)return l("not_signed_in","Remote Control requires a normal Claude login. Run claude auth login outside Claudodex, then restart Claudodex.");await Bke();let r=Ckt();if(r==="unavailable")return l("policy_unverified",TXs);if(r==="denied")return{reason:V(),code:"org_policy_denied",orgPolicyDenied:!0};return null}`)
		}},
		{"command-enabled", func(data []byte) bool {
			return replaceClaude208Function(data, `function e(){if(EF()||r4o()||mka())return!0;`, `var r={type:"local-jsx",name:"remote-control"`, `function e(){return!eK()&&!tK()}`)
		}},
		{"command-visible", func(data []byte) bool {
			return replaceFirstFixed(data, `isEnabled:e,get isHidden(){return!EF()},immediate:!0`, `isEnabled:e,get isHidden(){return!e()},immediate:!0`)
		}},
	}
}
