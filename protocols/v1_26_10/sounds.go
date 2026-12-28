package v1_26_10

import (
	v944 "github.com/helix-bedrock/multiversion/data/v944"
	"github.com/helix-bedrock/multiversion/internal/packetio"
	"github.com/helix-bedrock/protocol/packet"
)

// levelSounds is how the version sends LevelSoundEvent.
var levelSounds = packetio.LevelSoundLayout{Sounds: v944.SoundEvents(), EntityUniqueID: true}

func marshalLevelSoundEvent(io *wireIO, raw packet.Packet) {
	levelSounds.Marshal(io.directional(), raw.(*packet.LevelSoundEvent))
}
