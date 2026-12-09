package report

import (
	"fmt"
	"io"
	"strings"
)

// WriteText renders brief as plain text.
func WriteText(out io.Writer, brief Brief) {
	fmt.Fprintf(out, "Range: %s\n", brief.Range)
	fmt.Fprintln(out, brief.Totals.summaryLine())
	for i, group := range brief.Clusters {
		fmt.Fprintf(out, "\nCluster %d: %s (+%d -%d)\n", i+1, group.Label, group.Added, group.Deleted)
		for _, file := range group.Files {
			path := file.Path
			if file.OldPath != "" {
				path = file.OldPath + " -> " + file.Path
			}
			counts := fmt.Sprintf("+%d -%d", file.Added, file.Deleted)
			if file.Binary {
				counts = "binary"
			}
			fmt.Fprintf(out, "  %s  %s  %s\n", file.Status, path, counts)
		}
		for _, link := range group.Links {
			fmt.Fprintf(out, "  linked: %s <-> %s (co-changed in %d of %d commits)\n", link.A, link.B, link.Shared, link.Commits)
		}
	}
	if len(brief.Flags) > 0 {
		fmt.Fprintf(out, "\nRisk flags\n")
		for _, flag := range brief.Flags {
			fmt.Fprintf(out, "RISK %s %s: %s\n", flag.Rule, flag.Path, flag.Reason)
		}
	}
	if notes := strings.TrimSpace(brief.HookOutput); notes != "" {
		fmt.Fprintf(out, "\nNotes from hook\n%s\n", notes)
	}
}
