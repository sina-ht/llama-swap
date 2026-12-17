package capcompat

import (
	"context"
	"strings"

	"github.com/mostlygeek/llama-swap/internal/config"
	"github.com/mostlygeek/llama-swap/internal/hint"
)

// Citron is a single-model Ruby + Vulkan Qwen4 engine that serves the
// llama.cpp server API: the same /props shape and the same usage plus timings
// blocks, but it identifies itself with owned_by "citron" in /v1/models and
// lists no context length. It therefore needs its own owner match, and is
// probed exactly like llama-server, whose /props shape Citron's is written to
// match.
type citronProber struct{}

var _ Prober = citronProber{}

func (citronProber) Name() string                          { return "citron" }
func (citronProber) Upstream(ModelsResponse) hint.Upstream { return hint.Citron }
func (citronProber) Matches(models ModelsResponse) bool {
	return strings.EqualFold(models.OwnedBy(), "citron")
}
func (citronProber) Probe(ctx context.Context, c *Client, models ModelsResponse, modelName string) (config.ModelCapConfig, error) {
	return llamaServerProber{}.Probe(ctx, c, models, modelName)
}
