package v1_26_20

import (
	v975 "github.com/helix-bedrock/multiversion/data/v975"
	"github.com/helix-bedrock/multiversion/internal/packetio"
	"github.com/helix-bedrock/protocol/packet"
)

// levelSounds is how the version sends LevelSoundEvent.
var levelSounds = packetio.LevelSoundLayout{Sounds: v975.SoundEvents(), Unknown: packet.SoundEventUndefined, EntityUniqueID: true, FireAtPosition: true}

func marshalLevelSoundEvent(io *wireIO, raw packet.Packet) {
	levelSounds.Marshal(io.directional(), raw.(*packet.LevelSoundEvent))
}
