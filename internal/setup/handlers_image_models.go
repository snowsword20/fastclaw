package setup

// GET /api/chat/image-models?agentId= — the image-model catalog behind the
// web composer's model picker. Walks the image_gen chain refs exactly as
// registerAgentToolChains resolves them, and for providers that expose a
// live model catalog (magpie's capability matrix) enumerates the real
// per-model rows — availability (canGenerate), edit support (canEdit /
// 垫图), and the provider's own declared capabilities. Static chain refs
// without a catalog still get one row with availability from credentials.
// The point: the UI shows models that will actually work, instead of
// discovering "no API key configured" / "no model meets this request"
// mid-generation.

import (
	"net/http"
	"strings"

	"github.com/fastclaw-ai/fastclaw/internal/config"
	"github.com/fastclaw-ai/fastclaw/internal/gateway"
	"github.com/fastclaw-ai/fastclaw/internal/toolproviders"
)

// imageModelRow is one catalog entry's wire shape. Caps is the provider's
// own answer; Declared=false means capabilities are unknown (consumers
// fail open on that, never treat it as "supports nothing").
type imageModelRow struct {
	Ref       string                     `json:"ref"`
	Provider  string                     `json:"provider"`
	Model     string                     `json:"model,omitempty"`
	Label     string                     `json:"label,omitempty"`
	Available bool                       `json:"available"`
	CanEdit   bool                       `json:"canEdit,omitempty"`
	Reason    string                     `json:"reason,omitempty"`
	Caps      toolproviders.Capabilities `json:"caps"`
}

// handleChatImageModels serves GET /api/chat/image-models.
func (s *Server) handleChatImageModels(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agentId")
	cfg, err := s.loadUserConfig(r)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	resolved := cfg.MergedAgentConfig(config.AgentEntry{ID: agentID})
	models := []imageModelRow{}
	if cat, ok := resolved.Tools["image_gen"]; ok {
		reg := gateway.ToolProviderRegistry()
		providers := resolved.ToolProviders
		for _, ref := range cat.Chain() {
			name, model := splitModelRef(ref)
			p := reg.Get("image_gen", name)
			if p == nil {
				models = append(models, imageModelRow{
					Ref: ref, Provider: name, Model: model,
					Reason: "provider not registered",
				})
				continue
			}
			pc := providers[name]
			pcfg := toolproviders.ProviderConfig{
				APIKey:   pc.APIKey,
				Endpoint: pc.Endpoint,
				Options:  pc.Options,
				Model:    model,
			}
			available := pc.APIKey != "" || pc.Endpoint != ""
			if !available {
				if cf, okcf := p.(toolproviders.CredentialFree); okcf && cf.CredentialFree() {
					available = true
				}
			}
			// Live catalog first: a provider that knows its own model list
			// (magpie) enumerates real rows — canGenerate is availability,
			// canEdit gates the reference-image UI. One fetch per provider
			// (provider-side cached); failure falls through to the static row.
			if mc, okmc := p.(toolproviders.ModelCatalog); okmc && available {
				if entries, errc := mc.ModelMatrix(r.Context(), pcfg); errc == nil {
					for _, e := range entries {
						models = append(models, imageModelRow{
							Ref:       name + "/" + e.Ref,
							Provider:  name,
							Model:     e.Ref,
							Label:     e.Label,
							Available: e.CanGenerate,
							CanEdit:   e.CanEdit,
							Reason:    reasonIf(!e.CanGenerate, "not generating right now"),
							Caps:      e.Caps,
						})
					}
					continue
				}
			}
			row := imageModelRow{
				Ref:       ref,
				Provider:  name,
				Model:     model,
				Available: available,
				Reason:    reasonIf(!available, "no API key configured"),
			}
			row.Caps = toolproviders.CapabilitiesOf(reg, "image_gen", name, model, pcfg)
			models = append(models, row)
		}
	}
	jsonResponse(w, http.StatusOK, map[string]any{"models": models})
}

// reasonIf returns the reason when cond holds, else "".
func reasonIf(cond bool, reason string) string {
	if cond {
		return reason
	}
	return ""
}

// splitModelRef splits a chain ref into provider name and the model part
// after the slash ("" when the ref names just the provider). Mirrors
// toolproviders' internal parseRef, which isn't exported.
func splitModelRef(ref string) (name, model string) {
	ref = strings.TrimSpace(ref)
	if i := strings.Index(ref, "/"); i >= 0 {
		return ref[:i], ref[i+1:]
	}
	return ref, ""
}
