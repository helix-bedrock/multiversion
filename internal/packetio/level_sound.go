package packetio

import (
	"github.com/go-gl/mathgl/mgl32"

	"github.com/helix-bedrock/multiversion/mapping"
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

// levelSoundField is how errors call the sound of a LevelSoundEvent.
const levelSoundField = "level sound event"

// LevelSoundLayout is how a version that sends sounds as numbers lays out LevelSoundEvent.
type LevelSoundLayout struct {
	// Sounds are the version's sounds.
	Sounds *mapping.SoundTable
	// Unknown is the sound written for one the version does not have. Empty refuses such a packet.
	Unknown string
	// Unset is the sound written for a packet that names none. Empty treats it as an unknown sound.
	Unset string
	// EntityUniqueID says whether the packet ends with the unique ID of the entity making the sound.
	EntityUniqueID bool
	// FireAtPosition says whether the packet ends with the optional position the sound is fired at.
	FireAtPosition bool
}

// Marshal reads or writes pk. Fields that the version does not have are emptied by reading.
func (l LevelSoundLayout) Marshal(io protocol.IO, pk *packet.LevelSoundEvent) {
	if err := l.Sounds.Err(); err != nil {
		io.InvalidValue(pk.SoundType, levelSoundField, err.Error())
		return
	}
	_, reading := io.(sliceReader)
	var id uint32
	if !reading {
		var ok bool
		if id, ok = l.id(pk.SoundType); !ok {
			io.InvalidValue(pk.SoundType, levelSoundField, "sound is absent from this version")
			return
		}
	}
	io.Varuint32(&id)
	if reading {
		name, ok := l.Sounds.Name(id)
		if !ok {
			io.UnknownEnumOption(id, levelSoundField)
			return
		}
		pk.SoundType = name
	}
	io.Vec3(&pk.Position)
	io.Varint32(&pk.ExtraData)
	io.String(&pk.EntityType)
	io.Bool(&pk.BabyMob)
	io.Bool(&pk.DisableRelativeVolume)
	if l.EntityUniqueID {
		io.Int64(&pk.EntityUniqueID)
	} else if reading {
		pk.EntityUniqueID = 0
	}
	if l.FireAtPosition {
		protocol.OptionalFunc(io, &pk.FireAtPosition, io.Vec3)
	} else if reading {
		pk.FireAtPosition = protocol.Optional[mgl32.Vec3]{}
	}
}

// id returns the number written for the sound called name, and false if the packet is refused.
func (l LevelSoundLayout) id(name string) (uint32, bool) {
	if name == "" && l.Unset != "" {
		name = l.Unset
	}
	id, ok := l.Sounds.ID(name)
	if !ok && l.Unknown != "" {
		return l.Sounds.ID(l.Unknown)
	}
	return id, ok
}
