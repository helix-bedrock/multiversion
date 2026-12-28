package packetconv

import (
	"strings"

	"github.com/helix-bedrock/multiversion/internal/vanilla"
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

// LegacyStartGame excludes native-only world definitions. Historical clients use
// their frozen palettes and derive stairs/connections locally. Biome string
// indices are retained so surviving definitions keep their original references.
func LegacyStartGame(pk packet.Packet) packet.Packet {
	if biomes, ok := pk.(*packet.BiomeDefinitionList); ok {
		cloned := *biomes
		cloned.BiomeDefinitions = make([]protocol.BiomeDefinition, 0, len(biomes.BiomeDefinitions))
		for _, entry := range biomes.BiomeDefinitions {
			if int(entry.NameIndex) < len(biomes.StringList) {
				name := strings.TrimPrefix(biomes.StringList[entry.NameIndex], vanilla.Namespace)
				if name == vanilla.DappledForest {
					continue
				}
			}
			cloned.BiomeDefinitions = append(cloned.BiomeDefinitions, entry)
		}
		return &cloned
	}
	game, ok := pk.(*packet.StartGame)
	if !ok {
		return pk
	}
	cloned := *game
	cloned.Blocks = make([]protocol.BlockEntry, 0, len(game.Blocks))
	for _, entry := range game.Blocks {
		if !strings.HasPrefix(entry.Name, vanilla.Namespace) {
			cloned.Blocks = append(cloned.Blocks, entry)
		}
	}
	return &cloned
}

// StopOnlySoundUpdate reports whether the effective native update is Stop.
// Gophertunnel b8bd735 records the client contract: the variant is repeated seven
// times, but only the final (Resume-named) value is applied by the client.
func StopOnlySoundUpdate(pk *packet.ClientboundUpdateSoundData) bool {
	return pk.Resume.Type == protocol.SoundDataUpdateStop
}

// UnsupportedNativePacket excludes additions and boss membership messages that
// cannot carry their historical player identity in the native packet model.
func UnsupportedNativePacket(pk packet.Packet) bool {
	if pk.ID() > packet.IDPartyDestinationCookieResponse {
		return true
	}
	if boss, ok := pk.(*packet.BossEvent); ok {
		switch boss.EventType {
		case packet.BossEventRegisterPlayer, packet.BossEventUnregisterPlayer, packet.BossEventRequest:
			return true
		}
	}
	return false
}
