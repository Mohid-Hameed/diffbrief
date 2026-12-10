package report

import (
	"fmt"
	"io"
	"strings"
)

// WriteMarkdown renders brief as Markdown suitable for a PR description.
func WriteMarkdown(out io.Writer, brief Brief) {
	fmt.Fprintf(out, "# Review brief: %s\n\n", brief.Range)
	fmt.Fprintln(out, brief.Totals.summaryLine())

	fmt.Fprintf(out, "\n## Clusters\n")
	for _, group := range brief.Clusters {
		fmt.Fprintf(out, "\n### %s\n\n", group.Label)
		fmt.Fprintf(out, "| Status | File | + | - |\n| --- | --- | ---: | ---: |\n")
		for _, file := range group.Files {
			path := file.Path
			if file.OldPath != "" {
				path = file.OldPath + " -> " + file.Path
			}
			added, deleted := fmt.Sprint(file.Added), fmt.Sprint(file.Deleted)
			if file.Binary {
				added, deleted = "-", "-"
			}
			fmt.Fprintf(out, "| %s | %s | %s | %s |\n", file.Status, escapeTableCell(path), added, deleted)
		}
		for _, link := range group.Links {
			fmt.Fprintf(out, "\nLinked: `%s` <-> `%s` (co-changed in %d of %d commits)\n", link.A, link.B, link.Shared, link.Commits)
		}
	}

	fmt.Fprintf(out, "\n## Risk flags\n\n")
	if len(brief.Flags) == 0 {
		fmt.Fprintf(out, "None\n")
	}
	for _, flag := range brief.Flags {
		fmt.Fprintf(out, "- `%s` %s: %s\n", flag.Rule, flag.Path, flag.Reason)
	}
	if notes := strings.TrimSpace(brief.HookOutput); notes != "" {
		fmt.Fprintf(out, "\n## Notes from hook\n\n%s\n", notes)
	}
}

// escapeTableCell keeps a path containing "|" or a line break from splitting
// a table row. Line breaks are shown as visible \n and \r so the path stays
// recognizable.
func escapeTableCell(text string) string {
	return strings.NewReplacer("|", `\|`, "\n", `\n`, "\r", `\r`).Replace(text)
}
