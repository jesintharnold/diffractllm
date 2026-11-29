package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/kinds"
)

// 1284 in (512 of them cache reads) + 902 out: three lines that sum to the bill.
func TestCostBreakdownSumsToTheBill(t *testing.T) {
	in, out, cached := 2.5e-6, 10e-6, 1.25e-6
	p := Pricing{InputCostPerToken: &in, OutputCostPerToken: &out, CacheReadInputTokenCost: &cached}
	u := kinds.Usage{InputTokens: 1284, OutputTokens: 902, CachedInputTokens: 512}

	lines := CostBreakdown(p, u)
	require.Len(t, lines, 3)
	assert.Equal(t, CostLine{Item: "input", Quantity: 772, Unit: "token", UnitCost: in, CostUSD: 772 * in}, lines[0])
	assert.Equal(t, "output", lines[1].Item)
	assert.Equal(t, "input_cache_read", lines[2].Item)

	var sum float64
	for _, l := range lines {
		sum += l.CostUSD
	}
	assert.InDelta(t, CalculateCost(p, u), sum, 1e-15)
}

// The image tool is billed on its own row, and its lines are part of the total.
func TestImageGenToolCostLines(t *testing.T) {
	in, out, imgIn, imgOut, session := 2.5e-6, 10e-6, 5e-6, 40e-6, 0.03
	p := Pricing{InputCostPerToken: &in, OutputCostPerToken: &out, CodeInterpreterCostPerSession: &session,
		ImageGenTool: &Pricing{InputCostPerToken: &imgIn, OutputCostPerToken: &imgOut}}
	u := kinds.Usage{InputTokens: 100, OutputTokens: 50, CodeSessions: 1, ImageGenTool: &kinds.Usage{InputTokens: 10, OutputTokens: 20}}

	lines := CostBreakdown(p, u)
	var sum float64
	items := map[string]float64{}
	for _, l := range lines {
		sum += l.CostUSD
		items[l.Item] = l.CostUSD
	}
	assert.InDelta(t, CalculateCost(p, u), sum, 1e-12)
	assert.InDelta(t, 0.00075+0.03+0.00085, sum, 1e-12)
	assert.InDelta(t, 10*imgIn, items["image_gen_tool_input"], 1e-12)
	assert.InDelta(t, 20*imgOut, items["image_gen_tool_output"], 1e-12)

	p.ImageGenTool = nil
	assert.InDelta(t, 0.00075+0.03, CalculateCost(p, u), 1e-12, "no image row: the tool costs 0")
}
