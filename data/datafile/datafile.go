// Package datafile names the files of the version snapshots in data/v<protocol>, which each package
// there gives by name (RawSnapshot).
package datafile

const (
	// BiomeDefinitions has the biome definition list.
	BiomeDefinitions = "biome_definitions.nbt"
	// BlockItemMetaJSON has the metadata an item needs for each block state.
	BlockItemMetaJSON = "block_item_meta.json"
	// BlockStates has the version's block states, in the order of its block runtime IDs.
	BlockStates = "block_states.nbt"
	// CraftingData has the crafting recipes.
	CraftingData = "crafting_data.nbt"
	// CreativeItems has the creative inventory.
	CreativeItems = "creative_items.nbt"
	// FurnaceData has the furnace recipes.
	FurnaceData = "furnace_data.nbt"
	// ItemRuntimeIDs has the items' runtime IDs by name.
	ItemRuntimeIDs = "item_runtime_ids.nbt"
	// ItemRuntimeIDsJSON has the items' runtime IDs by name, as JSON.
	ItemRuntimeIDsJSON = "item_runtime_ids.json"
	// ItemTagsJSON has the item tags.
	ItemTagsJSON = "item_tags.json"
	// LegacyStates has the block states by the numeric ID and metadata of before 1.13.
	LegacyStates = "legacy_states.nbt"
	// PotionData has the brewing recipes.
	PotionData = "potion_data.nbt"
	// SmithingData has the smithing recipes.
	SmithingData = "smithing_data.nbt"
	// SoundEvents has the number and name of each level sound, one per line.
	SoundEvents = "sound_events.txt"
	// VanillaItems has the item table: names, runtime IDs and versions.
	VanillaItems = "vanilla_items.nbt"
)
