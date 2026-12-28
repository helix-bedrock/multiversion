package itemconv

import (
	"testing"

	"github.com/helix-bedrock/multiversion/internal/vanilla"
	"github.com/helix-bedrock/multiversion/mapping"
	"github.com/helix-bedrock/protocol"
)

// TestChainBothWays checks that both items an old version has for a chain are taken from its clients,
// and that they are sent the one a player holds, not the block item with the lower network ID.
func TestChainBothWays(t *testing.T) {
	const ironChain, chain, chainBlockItem = 758, 607, -286
	mapper, err := mapping.NewItemMapperWithResolver(
		[]protocol.ItemEntry{{Name: vanilla.IronChain, RuntimeID: ironChain}},
		map[string]mapping.TargetItem{
			"minecraft:chain":      {RuntimeID: chain},
			"minecraft:item.chain": {RuntimeID: chainBlockItem},
		},
		CurrentName,
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int32{chain, chainBlockItem} {
		if got, ok := mapper.TargetToNative(id); !ok || got != ironChain {
			t.Errorf("item %d from an old client is %d (%v), want %d", id, got, ok, ironChain)
		}
	}
	if got, ok := mapper.NativeToTarget(ironChain); !ok || got != chain {
		t.Errorf("an old client is sent item %d (%v), want %d", got, ok, chain)
	}
}
