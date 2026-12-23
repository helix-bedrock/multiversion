package packetio

import (
	"math"

	"github.com/helix-bedrock/protocol"
)

// Count returns how many values to read for a list whose length was read as count. It refuses a length greater than
// the bytes left in the packet, as every value takes at least one byte, and then returns 0 and leaves the error in io.
// Without it a few bytes could ask for gigabytes of memory. A writer gets count back unchanged.
func Count[N ~int32 | ~uint16 | ~uint32](io protocol.IO, count N) N {
	reader, ok := io.(sliceReader)
	if !ok {
		return count
	}
	reader.SliceLength(uint32(count), math.MaxUint32)
	if io.Err() != nil {
		return 0
	}
	return count
}
