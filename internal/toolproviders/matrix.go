package toolproviders

import "context"

// ModelEntry is one live model from a provider's dynamic catalog — the
// shaped, provider-asserted truth about what can be generated right now
// (e.g. the magpie gateway's capability matrix). Unlike Capabilities on a
// static chain ref, entries come and go with the upstream pool.
type ModelEntry struct {
	// Ref is the model reference the caller pins (without the provider
	// prefix — a magpie entry "gptfree-pool/gpt-image-2.6" is addressed
	// as "magpie/gptfree-pool/gpt-image-2.6" on the chain).
	Ref string `json:"ref"`
	// Label is the human display name from the provider, when it has one.
	Label string `json:"label,omitempty"`
	// CanGenerate reports text-to-image works for this model right now.
	CanGenerate bool `json:"canGenerate"`
	// CanEdit reports reference-image edits are accepted (垫图).
	CanEdit bool `json:"canEdit"`
	// Caps carries the declared capability matrix; Declared=false means
	// the provider asserts nothing (consumers fail open).
	Caps Capabilities `json:"caps"`
}

// ModelCatalog is the optional interface a Provider implements to expose
// its live model list — what catalog endpoints walk instead of guessing
// from static registration. Erroring is fine: the caller falls back to
// the chain-ref row rather than blocking on the provider being down.
type ModelCatalog interface {
	ModelMatrix(ctx context.Context, cfg ProviderConfig) ([]ModelEntry, error)
}
