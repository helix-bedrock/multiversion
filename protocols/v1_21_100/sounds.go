package v1_21_100

import (
	v827 "github.com/helix-bedrock/multiversion/data/v827"
	"github.com/helix-bedrock/multiversion/internal/packetio"
	"github.com/helix-bedrock/protocol/packet"
)

// levelSounds is how the version sends LevelSoundEvent.
var levelSounds = packetio.LevelSoundLayout{Sounds: v827.SoundEvents(), Unknown: packet.SoundEventDefault, EntityUniqueID: true}

func marshalLevelSoundEvent(io *wireIO, raw packet.Packet) {
	levelSounds.Marshal(io.directional(), raw.(*packet.LevelSoundEvent))
}
