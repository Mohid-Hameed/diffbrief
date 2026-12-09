// Package cluster groups changed files that a reviewer should read together.
package cluster

import (
	"path"
	"sort"
	"strings"

	"diffbrief/internal/gitx"
)

// MinSharedCommits keeps a pair that changed together once from counting as related.
const MinSharedCommits = 2

const rootLabel = "(root)"

// Link records a co-change edge between two files of a cluster.
type Link struct {
	A, B    string
	Shared  int // commits touching both files
	Commits int // commits touching either file
}

type Cluster struct {
	Label   string
	Files   []gitx.ChangedFile
	Added   int
	Deleted int
	Links   []Link
}

// Build joins files sharing a parent directory, or whose co-change Jaccard
// score over history is at least minJaccard, and returns the connected
// components, largest change first.
func Build(files []gitx.ChangedFile, history []gitx.Commit, minJaccard float64) []Cluster {
	if len(files) == 0 {
		return nil
	}
	index := make(map[string]int, len(files))
	for i, file := range files {
		index[file.Path] = i
	}

	sets := newDisjointSets(len(files))
	firstInDir := make(map[string]int)
	for i, file := range files {
		dir := path.Dir(file.Path)
		if first, ok := firstInDir[dir]; ok {
			sets.union(first, i)
		} else {
			firstInDir[dir] = i
		}
	}

	links := coChangeLinks(files, index, history, minJaccard)
	for _, link := range links {
		sets.union(index[link.A], index[link.B])
	}

	byRoot := make(map[int]*Cluster)
	for i, file := range files {
		root := sets.find(i)
		c, ok := byRoot[root]
		if !ok {
			c = &Cluster{}
			byRoot[root] = c
		}
		c.Files = append(c.Files, file)
		c.Added += file.Added
		c.Deleted += file.Deleted
	}
	for _, link := range links {
		c := byRoot[sets.find(index[link.A])]
		c.Links = append(c.Links, link)
	}

	clusters := make([]Cluster, 0, len(byRoot))
	for _, c := range byRoot {
		sort.Slice(c.Files, func(i, j int) bool { return c.Files[i].Path < c.Files[j].Path })
		c.Label = commonDirPrefix(c.Files)
		clusters = append(clusters, *c)
	}
	sort.Slice(clusters, func(i, j int) bool {
		a, b := clusters[i], clusters[j]
		if la, lb := a.Added+a.Deleted, b.Added+b.Deleted; la != lb {
			return la > lb
		}
		if a.Label != b.Label {
			return a.Label < b.Label
		}
		return a.Files[0].Path < b.Files[0].Path
	})
	return clusters
}

func coChangeLinks(files []gitx.ChangedFile, index map[string]int, history []gitx.Commit, minJaccard float64) []Link {
	touches := make([]int, len(files))
	shared := make(map[[2]int]int)
	for _, commit := range history {
		seen := make(map[int]bool)
		for _, name := range commit.Files {
			if i, ok := index[name]; ok {
				seen[i] = true
			}
		}
		present := make([]int, 0, len(seen))
		for i := range seen {
			touches[i]++
			present = append(present, i)
		}
		sort.Ints(present)
		for x := range present {
			for y := x + 1; y < len(present); y++ {
				shared[[2]int{present[x], present[y]}]++
			}
		}
	}

	var links []Link
	for pair, both := range shared {
		if both < MinSharedCommits {
			continue
		}
		either := touches[pair[0]] + touches[pair[1]] - both
		if float64(both)/float64(either) < minJaccard {
			continue
		}
		links = append(links, Link{A: files[pair[0]].Path, B: files[pair[1]].Path, Shared: both, Commits: either})
	}
	sort.Slice(links, func(i, j int) bool {
		if links[i].A != links[j].A {
			return links[i].A < links[j].A
		}
		return links[i].B < links[j].B
	})
	return links
}

// commonDirPrefix compares whole directory components so "api" and "apix"
// do not share the prefix "api".
func commonDirPrefix(files []gitx.ChangedFile) string {
	prefix := dirParts(files[0].Path)
	for _, file := range files[1:] {
		parts := dirParts(file.Path)
		n := 0
		for n < len(prefix) && n < len(parts) && prefix[n] == parts[n] {
			n++
		}
		prefix = prefix[:n]
	}
	if len(prefix) == 0 {
		return rootLabel
	}
	return strings.Join(prefix, "/")
}

func dirParts(filePath string) []string {
	dir := path.Dir(filePath)
	if dir == "." {
		return nil
	}
	return strings.Split(dir, "/")
}

type disjointSets struct{ parent []int }

func newDisjointSets(n int) *disjointSets {
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	return &disjointSets{parent: parent}
}

func (s *disjointSets) find(i int) int {
	for s.parent[i] != i {
		s.parent[i] = s.parent[s.parent[i]]
		i = s.parent[i]
	}
	return i
}

func (s *disjointSets) union(a, b int) {
	ra, rb := s.find(a), s.find(b)
	if ra == rb {
		return
	}
	if ra > rb {
		ra, rb = rb, ra
	}
	s.parent[rb] = ra
}
