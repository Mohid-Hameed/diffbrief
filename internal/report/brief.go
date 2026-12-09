// Package report renders a review brief.
package report

import (
	"diffbrief/internal/cluster"
	"diffbrief/internal/gitx"
	"diffbrief/internal/risk"
)

// Totals sums the changed files of a range.
type Totals struct {
	Files   int
	Added   int
	Deleted int
}

// Brief is everything a renderer needs to describe one git range.
type Brief struct {
	Range    string
	Totals   Totals
	Clusters []cluster.Cluster
	Flags    []risk.Flag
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
