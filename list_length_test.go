package multiversion

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"slices"
	"testing"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
	"github.com/helix-bedrock/protocol/version"
)

// TestSkinListLengthsAreBounded puts a length of a million at every place of a small skin packet and checks that no
// version reserves memory for values the packet cannot hold.
func TestSkinListLengthsAreBounded(t *testing.T) {
	const claimed, allowed = 1 << 20, 4 << 20
	for _, p := range []version.Protocol{V1_26_45(), V1_26_44(), V1_26_30(), V1_26_20(), V1_26_10(), V1_26_0(),
		V1_21_130(), V1_21_110(), V1_21_100(), V1_21_50(), V1_21_40(), V1_18_10(), V1_18_0(), V1_16_100()} {
		t.Run(p.Ver(), func(t *testing.T) {
			create := p.Packets(true)[packet.IDPlayerSkin]
			var valid bytes.Buffer
			create().Marshal(p.NewWriter(&valid, 0))
			for offset := range valid.Len() - 3 {
				data := slices.Clone(valid.Bytes())
				binary.LittleEndian.PutUint32(data[offset:], claimed)
				reader := p.NewReader(bytes.NewBuffer(data), 0, true)
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				create().Marshal(reader)
				runtime.ReadMemStats(&after)
				if used := after.TotalAlloc - before.TotalAlloc; used > allowed {
					t.Fatalf("length at byte %d: %d MB reserved for a packet of %d bytes", offset, used>>20, len(data))
				}
			}
		})
	}
}

// TestSkinWithListsIsRead checks that the bound lets through lists that the packet does hold.
func TestSkinWithListsIsRead(t *testing.T) {
	p := V1_21_50()
	sent := &packet.PlayerSkin{Skin: protocol.Skin{PersonaPieces: make([]protocol.PersonaPiece, 30)}}
	var data bytes.Buffer
	p.ConvertFromLatest(sent, nil)[0].Marshal(p.NewWriter(&data, 0))
	reader := p.NewReader(&data, 0, true)
	raw := p.Packets(true)[packet.IDPlayerSkin]()
	raw.Marshal(reader)
	got := p.ConvertToLatest(raw, nil)[0].(*packet.PlayerSkin)
	if reader.Err() != nil || len(got.Skin.PersonaPieces) != len(sent.Skin.PersonaPieces) {
		t.Fatalf("read %d pieces, want %d: %v", len(got.Skin.PersonaPieces), len(sent.Skin.PersonaPieces), reader.Err())
	}
}
