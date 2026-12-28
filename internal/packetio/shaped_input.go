package packetio

import (
	"math"

	"github.com/helix-bedrock/protocol"
)

// ShapedInput reads or writes the ingredients of a shaped recipe whose width and height are read or
// written before it, each with ingredient. The older versions give no length: the ingredients are
// width times height. A recipe with another number of them, or with a size that no packet can hold,
// leaves an error in io, as today's version does.
func ShapedInput(io protocol.IO, recipe *protocol.ShapedRecipe, ingredient func(*protocol.ItemDescriptorCount)) {
	size := int64(recipe.Width) * int64(recipe.Height)
	if recipe.Width < 0 || recipe.Height < 0 || size > math.MaxInt32 {
		io.InvalidValue(size, "shaped recipe size", "width and height are out of range")
		return
	}
	if _, reading := io.(sliceReader); reading {
		recipe.Input = make([]protocol.ItemDescriptorCount, Count(io, uint32(size)))
	} else if int64(len(recipe.Input)) != size {
		io.InvalidValue(len(recipe.Input), "shaped recipe ingredients", "must equal width multiplied by height")
		return
	}
	for index := range recipe.Input {
		ingredient(&recipe.Input[index])
	}
}
