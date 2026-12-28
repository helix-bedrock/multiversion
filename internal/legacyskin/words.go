// Package legacyskin has the words that versions before 1.26.40 send for the arms and the persona
// pieces of a skin, which today are numbers.
package legacyskin

import (
	"slices"

	"github.com/helix-bedrock/protocol"
)

// Words for the width of a skin's arms.
const (
	ArmSlim = "slim"
	ArmWide = "wide"
)

// Words for a persona piece that is none of the known kinds.
const (
	// pieceUnknown is the word for protocol.PieceType 0 and for any number without a word.
	pieceUnknown = "unknown"
	// pieceUnsupported is the word for the last number, and what 1.18 and older send instead of
	// pieceUnknown.
	pieceUnsupported = "unsupported"
)

// pieceNames are the words of the persona piece types, by number.
var pieceNames = [...]string{
	pieceUnknown, "persona_skeleton", "persona_body", "persona_skin", "persona_bottom", "persona_feet",
	"persona_dress", "persona_top", "persona_high_pants", "persona_hands", "persona_outerwear",
	"persona_facial_hair", "persona_mouth", "persona_eyes", "persona_hair", "persona_hood", "persona_back",
	"persona_face_accessory", "persona_head", "persona_legs", "persona_left_leg", "persona_right_leg",
	"persona_arms", "persona_left_arm", "persona_right_arm", "persona_capes", "persona_classic_skin",
	"persona_emote", pieceUnsupported,
}

// PieceName returns the word of a persona piece type.
func PieceName(piece uint32) string {
	if int(piece) >= len(pieceNames) {
		return pieceUnknown
	}
	return pieceNames[piece]
}

// PieceType returns the persona piece type with a word; false when there is none.
func PieceType(name string) (uint32, bool) {
	i := slices.Index(pieceNames[:], name)
	return uint32(max(i, 0)), i >= 0
}

// PieceName118 is PieceName for 1.18 and older.
func PieceName118(piece uint32) string {
	if name := PieceName(piece); name != pieceUnknown {
		return name
	}
	return pieceUnsupported
}

// PieceType118 is PieceType for 1.18 and older. A word they do not have is
// protocol.PieceTypeUnsupported.
func PieceType118(name string) uint32 {
	if name == pieceUnsupported {
		return 0
	}
	if piece, ok := PieceType(name); ok && name != pieceUnknown {
		return piece
	}
	return protocol.PieceTypeUnsupported
}
