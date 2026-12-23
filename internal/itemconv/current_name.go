package itemconv

import (
	"strings"

	"github.com/df-mc/worldupgrader/itemupgrader"

	"github.com/helix-bedrock/multiversion/internal/vanilla"
)

// CurrentName returns today's identifier of the item that an older version calls name. A chain's
// block item becomes vanilla.Chain, which today's game does not have: see CurrentNameWithChain.
func CurrentName(name string) string {
	resolved := BlockItemName(itemupgrader.Upgrade(itemupgrader.ItemMeta{Name: name}).Name)
	if resolved == vanilla.Reeds {
		return vanilla.SugarCane
	}
	return resolved
}

// CurrentNameWithChain is CurrentName, but a chain's block item becomes today's iron chain too.
func CurrentNameWithChain(name string) string {
	resolved := CurrentName(name)
	if resolved == vanilla.Chain {
		return vanilla.IronChain
	}
	return resolved
}

// BlockItemName returns the identifier of the block that the item called name places, for an item
// under vanilla.BlockItemNamespace, and any other name as it is.
func BlockItemName(name string) string {
	if block, ok := strings.CutPrefix(name, vanilla.BlockItemNamespace); ok {
		return vanilla.Namespace + block
	}
	return name
}
