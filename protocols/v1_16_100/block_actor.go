package v1_16_100

import "maps"

// Keys of a block actor, and the kind of one that is a flower pot.
const (
	blockActorID        = "id"
	blockActorFlowerPot = "FlowerPot"
	// flowerPotPlant is the block state of the plant in a flower pot.
	flowerPotPlant = "PlantBlock"
)

// ConvertBlockActorNBT removes current block-state documents that protocol
// 419 cannot resolve inside otherwise valid historical block actors.
func (Protocol) ConvertBlockActorNBT(data map[string]any) map[string]any {
	if data[blockActorID] != blockActorFlowerPot {
		return data
	}
	if _, ok := data[flowerPotPlant]; !ok {
		return data
	}
	converted := maps.Clone(data)
	delete(converted, flowerPotPlant)
	return converted
}
