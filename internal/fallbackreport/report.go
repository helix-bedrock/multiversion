// Package fallbackreport writes what a version cannot show as JSON, for audits and release manifests
// (data/v<protocol>/fallbacks.json).
package fallbackreport

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/helix-bedrock/multiversion/mapping"
)

// schemaVersion is the version of the JSON's layout.
const schemaVersion = 1

// What is done with a block or an item the version does not have, as the report says it.
const (
	blockPolicy = "substitute minecraft:air"
	itemPolicy  = "hide clientbound and reject serverbound"
)

// Report is what a version's mapping of blocks and items cannot show.
type Report struct {
	// NativeCommit and TargetCommit are the commits the data of today's version and of the older one
	// was taken from.
	NativeCommit, TargetCommit string
	// Blocks are the block states the version does not have.
	Blocks []mapping.BlockFallback
	// Items are the items the version does not have.
	Items []mapping.ItemFallback
	// TargetItems are the version's items that today's game does not have. Nil leaves them out of the
	// report, for versions whose mapping does not look for them.
	TargetItems *[]mapping.TargetItemFallback
}

// document is the JSON of a report. Its fields are in the order of their names.
type document struct {
	Blocks        []block                       `json:"block_fallbacks"`
	BlockPolicy   string                        `json:"block_policy"`
	Items         []mapping.ItemFallback        `json:"item_fallbacks"`
	ItemPolicy    string                        `json:"item_policy"`
	NativeCommit  string                        `json:"native_dragonfly_commit"`
	SchemaVersion int                           `json:"schema_version"`
	TargetCommit  string                        `json:"target_dragonfly_commit"`
	TargetItems   *[]mapping.TargetItemFallback `json:"target_item_fallbacks,omitempty"`
}

// block is a block state the version does not have.
type block struct {
	NativeRuntimeID uint32     `json:"native_runtime_id"`
	Name            string     `json:"name"`
	Properties      []property `json:"properties"`
	TargetRuntimeID uint32     `json:"target_runtime_id"`
}

// property is one state of a block, with its Go type and value as text.
type property struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// JSON writes the report, the same for the same report every time.
func (r Report) JSON() ([]byte, error) {
	blocks := make([]block, len(r.Blocks))
	for i, fallback := range r.Blocks {
		properties := make([]property, 0, len(fallback.Properties))
		for _, name := range slices.Sorted(maps.Keys(fallback.Properties)) {
			value := fallback.Properties[name]
			properties = append(properties, property{Name: name, Type: fmt.Sprintf("%T", value), Value: fmt.Sprint(value)})
		}
		blocks[i] = block{NativeRuntimeID: fallback.NativeRuntimeID, Name: fallback.Name, Properties: properties, TargetRuntimeID: fallback.TargetRuntimeID}
	}
	encoded, err := json.MarshalIndent(document{
		Blocks:        blocks,
		BlockPolicy:   blockPolicy,
		Items:         r.Items,
		ItemPolicy:    itemPolicy,
		NativeCommit:  r.NativeCommit,
		SchemaVersion: schemaVersion,
		TargetCommit:  r.TargetCommit,
		TargetItems:   r.TargetItems,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(encoded, '\n'), nil
}
