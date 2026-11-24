package imagegen

// Magpie's live model matrix, exported for catalog endpoints: the
// imgqueue plugin's /v1/capabilities answer is the authoritative answer
// to "which image models can this gateway serve right now", and routeFor
// already trusts it — a UI model picker should too.

import (
	"context"
	"fmt"

	"github.com/fastclaw-ai/fastclaw/internal/toolproviders"
)

// ModelMatrix implements toolproviders.ModelCatalog. Cached like the
// capability path (magpieCapabilityTTL); errors are returned, not
// swallowed — the caller decides the fallback.
func (g *Magpie) ModelMatrix(ctx context.Context, cfg toolproviders.ProviderConfig) ([]toolproviders.ModelEntry, error) {
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("magpie: endpoint (imgqueue 服务地址) not configured")
	}
	m, err := magpieFetchMatrix(ctx, cfg.Endpoint, cfg.APIKey, false)
	if err != nil {
		return nil, err
	}
	out := make([]toolproviders.ModelEntry, 0, len(m.Models))
	for _, e := range m.Models {
		out = append(out, toolproviders.ModelEntry{
			Ref:         e.Ref,
			Label:       e.Label,
			CanGenerate: e.CanGenerate,
			CanEdit:     e.CanEdit,
			Caps:        e.capabilities(),
		})
	}
	return out, nil
}
