package itemconv

import (
	"strings"

	"github.com/df-mc/worldupgrader/itemupgrader"

	"github.com/helix-bedrock/multiversion/internal/vanilla"
)

// CurrentName returns today's identifier of the item that an older version calls name.
func CurrentName(name string) string {
	resolved := BlockItemName(itemupgrader.Upgrade(itemupgrader.ItemMeta{Name: name}).Name)
	switch resolved {
	case vanilla.Reeds:
		return vanilla.SugarCane
	case vanilla.Chain:
		// The item itself is renamed by the upgrade above; this is the chain's block item.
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
