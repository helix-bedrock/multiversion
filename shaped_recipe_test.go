package multiversion

import (
	"bytes"
	"testing"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
	"github.com/helix-bedrock/protocol/version"
)

// TestShapedRecipeOfWrongSize checks that no version panics on a shaped recipe whose ingredients are
// not width times height, or writes it: the client would read the rest of the packet wrongly.
func TestShapedRecipeOfWrongSize(t *testing.T) {
	const width, height = 2, 3
	for _, p := range everyVersion() {
		t.Run(p.Ver(), func(t *testing.T) {
			for name, recipe := range map[string]protocol.ShapedRecipe{
				"one short":     {Width: width, Height: height, Input: make([]protocol.ItemDescriptorCount, width*height-1)},
				"one too many":  {Width: width, Height: height, Input: make([]protocol.ItemDescriptorCount, width*height+1)},
				"negative size": {Width: -1, Height: 1},
			} {
				if writeShaped(p, recipe) == nil {
					t.Errorf("%s: written without an error", name)
				}
			}
			whole := protocol.ShapedRecipe{Width: width, Height: height, Input: make([]protocol.ItemDescriptorCount, width*height)}
			if err := writeShaped(p, whole); err != nil {
				t.Errorf("a whole recipe is refused: %v", err)
			}
		})
	}
}

// writeShaped writes a packet with one shaped recipe as p does and returns the writer's error.
func writeShaped(p version.Protocol, recipe protocol.ShapedRecipe) error {
	var data bytes.Buffer
	w := p.NewWriter(&data, 0)
	for _, pk := range p.ConvertFromLatest(&packet.CraftingData{ShapedRecipes: []protocol.ShapedRecipe{recipe}}, nil) {
		pk.Marshal(w)
	}
	return w.Err()
}

// everyVersion returns the adapters of all versions, the newest first.
func everyVersion() []version.Protocol {
	return []version.Protocol{V1_26_45(), V1_26_44(), V1_26_30(), V1_26_20(), V1_26_10(), V1_26_0(),
		V1_21_130(), V1_21_110(), V1_21_100(), V1_21_50(), V1_21_40(), V1_18_10(), V1_18_0(), V1_16_100()}
}
