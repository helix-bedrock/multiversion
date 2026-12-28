package v1_26_45

import (
	"github.com/helix-bedrock/multiversion/internal/fallbackreport"
	"github.com/helix-bedrock/multiversion/mapping"
)

func (p Protocol) FallbackReportJSON(nativeDragonflyCommit, targetDragonflyCommit string) ([]byte, error) {
	report := p.MappingReport()
	return fallbackreport.Report{
		NativeCommit: nativeDragonflyCommit,
		TargetCommit: targetDragonflyCommit,
		Blocks:       report.BlockFallbacks,
		Items:        append([]mapping.ItemFallback(nil), report.ItemFallbacks...),
	}.JSON()
}
