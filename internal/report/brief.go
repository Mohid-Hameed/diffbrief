// Package report renders a review brief.
package report

import (
	"fmt"

	"diffbrief/internal/cluster"
	"diffbrief/internal/gitx"
	"diffbrief/internal/risk"
)

// Totals sums the changed files of a range.
type Totals struct {
	Files   int
	Added   int
	Deleted int
	// Ignored counts changed files left out by the config's ignore patterns.
	Ignored int
}

// Brief is everything a renderer needs to describe one git range.
type Brief struct {
	Range    string
	Totals   Totals
	Clusters []cluster.Cluster
	Flags    []risk.Flag
	// HookOutput is the stdout of the optional hook command; empty when no hook ran or it failed.
	HookOutput string
}

// NewBrief builds a Brief and computes its totals from files.
func NewBrief(rangeSpec string, files []gitx.ChangedFile, clusters []cluster.Cluster, flags []risk.Flag) Brief {
	totals := Totals{Files: len(files)}
	for _, file := range files {
		totals.Added += file.Added
		totals.Deleted += file.Deleted
	}
	return Brief{Range: rangeSpec, Totals: totals, Clusters: clusters, Flags: flags}
}

// summaryLine is the totals line shared by the text and Markdown renderers.
func (t Totals) summaryLine() string {
	line := fmt.Sprintf("%d files changed (+%d -%d)", t.Files, t.Added, t.Deleted)
	if t.Ignored > 0 {
		line += fmt.Sprintf(" (%d ignored)", t.Ignored)
	}
	return line
}
