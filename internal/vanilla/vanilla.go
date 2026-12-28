// Package vanilla has the identifiers of the game that conversions look for: those of today and those
// older versions had for the same thing.
package vanilla

const (
	// Namespace comes before the name in every identifier of the game itself.
	Namespace = "minecraft:"
	// BlockItemNamespace comes before a block's name in the old identifier of the item that places it.
	BlockItemNamespace = Namespace + "item."

	// Air is the block of an empty place.
	Air = Namespace + "air"
	// Dropper has a state that some block implementations name differently.
	Dropper = Namespace + "dropper"
	// Dispenser has the same state as Dropper.
	Dispenser = Namespace + "dispenser"

	// SugarCane was Reeds in old versions.
	SugarCane = Namespace + "sugar_cane"
	// Reeds is the old name of SugarCane.
	Reeds = Namespace + "reeds"
	// IronChain was Chain in old versions.
	IronChain = Namespace + "iron_chain"
	// Chain is the old name of IronChain.
	Chain = Namespace + "chain"

	// FallingBlock is the actor of a falling block, whose variant is a block runtime ID.
	FallingBlock = Namespace + "falling_block"
)

// Biomes as the biome definition list names them, without Namespace.
const (
	CrimsonForest  = "crimson_forest"
	WarpedForest   = "warped_forest"
	SoulSandValley = "soulsand_valley"
	BasaltDeltas   = "basalt_deltas"
	DappledForest  = "dappled_forest"
)
