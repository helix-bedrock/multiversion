package v1_21_130

import (
	v898 "github.com/helix-bedrock/multiversion/data/v898"
	"github.com/helix-bedrock/multiversion/internal/packetio"
	"github.com/helix-bedrock/protocol/packet"
)

// levelSounds is how the version sends LevelSoundEvent.
var levelSounds = packetio.LevelSoundLayout{Sounds: v898.SoundEvents(), EntityUniqueID: true}

func marshalLevelSoundEvent(io *wireIO, raw packet.Packet) {
	levelSounds.Marshal(io.directional(), raw.(*packet.LevelSoundEvent))
}
