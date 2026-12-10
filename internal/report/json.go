package report

import (
	"encoding/json"
	"io"
)

// jsonVersion is bumped on any incompatible change to the JSON schema.
const jsonVersion = 1

type jsonBrief struct {
	Version  int           `json:"version"`
	Range    string        `json:"range"`
	Totals   jsonTotals    `json:"totals"`
	Clusters []jsonCluster `json:"clusters"`
	Flags    []jsonFlag    `json:"flags"`
	// HookOutput is always written, as "" when no hook ran, so consumers can rely on the key.
	HookOutput string `json:"hook_output"`
}

type jsonTotals struct {
	Files   int `json:"files"`
	Added   int `json:"added"`
	Deleted int `json:"deleted"`
	// Ignored is omitted when zero so briefs without ignore rules keep their shape.
	Ignored int `json:"ignored,omitempty"`
}

type jsonCluster struct {
	Label   string     `json:"label"`
	Added   int        `json:"added"`
	Deleted int        `json:"deleted"`
	Files   []jsonFile `json:"files"`
	Links   []jsonLink `json:"links"`
}

type jsonFile struct {
	Status  string `json:"status"`
	Path    string `json:"path"`
	OldPath string `json:"old_path,omitempty"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Binary  bool   `json:"binary"`
}

type jsonLink struct {
	A       string `json:"a"`
	B       string `json:"b"`
	Shared  int    `json:"shared"`
	Commits int    `json:"commits"`
}

type jsonFlag struct {
	Rule   string `json:"rule"`
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// WriteJSON renders brief as indented JSON with a fixed key order.
// Empty lists are written as [] rather than null.
func WriteJSON(out io.Writer, brief Brief) error {
	doc := jsonBrief{
		Version:    jsonVersion,
		Range:      brief.Range,
		Totals:     jsonTotals(brief.Totals),
		Clusters:   make([]jsonCluster, 0, len(brief.Clusters)),
		Flags:      make([]jsonFlag, 0, len(brief.Flags)),
		HookOutput: brief.HookOutput,
	}
	for _, group := range brief.Clusters {
		entry := jsonCluster{
			Label:   group.Label,
			Added:   group.Added,
			Deleted: group.Deleted,
			Files:   make([]jsonFile, 0, len(group.Files)),
			Links:   make([]jsonLink, 0, len(group.Links)),
		}
		for _, file := range group.Files {
			entry.Files = append(entry.Files, jsonFile{
				Status: file.Status, Path: file.Path, OldPath: file.OldPath,
				Added: file.Added, Deleted: file.Deleted, Binary: file.Binary,
			})
		}
		for _, link := range group.Links {
			entry.Links = append(entry.Links, jsonLink(link))
		}
		doc.Clusters = append(doc.Clusters, entry)
	}
	for _, flag := range brief.Flags {
		doc.Flags = append(doc.Flags, jsonFlag(flag))
	}

	encoder := json.NewEncoder(out)
	// Paths with <, > or & stay readable instead of becoming <, > and & escapes.
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}
