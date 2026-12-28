package packetconv

import "github.com/helix-bedrock/protocol"

// gameRuleLocatorBar is the game rule that shows players on the locator bar, which clients of
// 1.18 and older do not know.
const gameRuleLocatorBar = "locatorBar"

// WithoutLocatorBar returns rules without the locator bar's, for clients that do not know it.
func WithoutLocatorBar(rules []protocol.GameRule) []protocol.GameRule {
	target := make([]protocol.GameRule, 0, len(rules))
	for _, rule := range rules {
		if rule.Name != gameRuleLocatorBar {
			target = append(target, rule)
		}
	}
	return target
}

// Resource packs that come with the game, by the first version that has them. Clients older than
// that do not have the pack.
const (
	vanillaPack1_26_40 = "d34cfa4b-2ad1-453d-a0db-668b429a3ea0"
	vanillaPack1_21_30 = "b41c2785-c512-4a49-af56-3a87afd47c57"
	vanillaPack1_21_20 = "a4df0cb3-17be-4163-88d7-fcf7002b935d"
	vanillaPack1_21_10 = "d19adffe-a2e1-4b02-8436-ca4583368c89"
	vanillaPack1_21_0  = "85d5603d-2824-4b21-8044-34f441f4fce1"
	vanillaPack1_20_60 = "e977cd13-0a11-4618-96fb-03dfe9c43608"
	vanillaPack1_20_50 = "0674721c-a0aa-41a1-9ba8-1ed33ea3e7ed"
)

// WithoutVanillaPacks returns packs without those that come with a game version newer than 1.18, for
// clients that do not have them.
func WithoutVanillaPacks(packs []protocol.StackResourcePack) []protocol.StackResourcePack {
	target := make([]protocol.StackResourcePack, 0, len(packs))
	for _, pack := range packs {
		switch pack.UUID {
		case vanillaPack1_26_40, vanillaPack1_21_30, vanillaPack1_21_20, vanillaPack1_21_10, vanillaPack1_21_0, vanillaPack1_20_60, vanillaPack1_20_50:
			continue
		}
		target = append(target, pack)
	}
	return target
}
