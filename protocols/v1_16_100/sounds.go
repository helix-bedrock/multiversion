package v1_16_100

import (
	v419 "github.com/helix-bedrock/multiversion/data/v419"
	"github.com/helix-bedrock/multiversion/internal/packetio"
	"github.com/helix-bedrock/protocol/packet"
)

// levelSounds is how the version sends LevelSoundEvent.
var levelSounds = packetio.LevelSoundLayout{Sounds: v419.SoundEvents(), Unset: packet.SoundEventItemUseOn}

func marshalLevelSoundEvent(io *wireIO, raw packet.Packet) {
	levelSounds.Marshal(io.directional(), raw.(*packet.LevelSoundEvent))
}
