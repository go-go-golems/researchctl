package graph

import (
	"fmt"
	"sort"

	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

type NodeKind string

const (
	KindGoal        NodeKind = "goal"
	KindQuestion    NodeKind = "question"
	KindHypothesis  NodeKind = "hypothesis"
	KindWorkPackage NodeKind = "workPackage"
	KindExperiment  NodeKind = "experiment"
	KindSource      NodeKind = "source"
	KindEvidence    NodeKind = "evidence"
	KindDecision    NodeKind = "decision"
	KindReport      NodeKind = "report"
	KindReviewRule  NodeKind = "reviewRule"
	KindView        NodeKind = "view"
)

type Node struct {
	ID     spec.ID
	Kind   NodeKind
	Title  string
	Path   string
	Source any
}

type Reference struct {
	From spec.ID
	To   spec.ID
	Kind string
	Path string
}

type DuplicateID struct {
	ID    spec.ID
	First Node
	Next  Node
}

type Index struct {
	ByID       map[spec.ID]Node
	Nodes      []Node
	Refs       []Reference
	Duplicates []DuplicateID
}

func NewIndex(project *spec.ResearchProjectSpec) *Index {
	idx := &Index{ByID: map[spec.ID]Node{}}
	if project == nil {
		return idx
	}
	for i := range project.Goals {
		g := &project.Goals[i]
		idx.add(Node{ID: g.ID, Kind: KindGoal, Title: g.Title, Path: fmt.Sprintf("goals[%d]", i), Source: g})
		idx.refs(g.ID, "asks", fmt.Sprintf("goals[%d].asks", i), g.Asks)
	}
	for i := range project.Questions {
		q := &project.Questions[i]
		idx.add(Node{ID: q.ID, Kind: KindQuestion, Title: q.Text, Path: fmt.Sprintf("questions[%d]", i), Source: q})
		idx.refs(q.ID, "hypotheses", fmt.Sprintf("questions[%d].hypotheses", i), q.Hypotheses)
		idx.refs(q.ID, "sourceRefs", fmt.Sprintf("questions[%d].sourceRefs", i), q.SourceRefs)
	}
	for i := range project.Hypotheses {
		h := &project.Hypotheses[i]
		idx.add(Node{ID: h.ID, Kind: KindHypothesis, Title: h.Claim, Path: fmt.Sprintf("hypotheses[%d]", i), Source: h})
		idx.refs(h.ID, "testedBy", fmt.Sprintf("hypotheses[%d].testedBy", i), h.TestedBy)
		idx.refs(h.ID, "evidence", fmt.Sprintf("hypotheses[%d].evidence", i), h.Evidence)
		idx.refs(h.ID, "decisions", fmt.Sprintf("hypotheses[%d].decisions", i), h.Decisions)
	}
	for i := range project.WorkPackages {
		wp := &project.WorkPackages[i]
		idx.add(Node{ID: wp.ID, Kind: KindWorkPackage, Title: wp.Title, Path: fmt.Sprintf("workPackages[%d]", i), Source: wp})
		idx.refs(wp.ID, "dependsOn", fmt.Sprintf("workPackages[%d].dependsOn", i), wp.DependsOn)
		idx.refs(wp.ID, "blocks", fmt.Sprintf("workPackages[%d].blocks", i), wp.Blocks)
		idx.refs(wp.ID, "inputs", fmt.Sprintf("workPackages[%d].inputs", i), wp.Inputs)
		idx.refs(wp.ID, "outputs", fmt.Sprintf("workPackages[%d].outputs", i), wp.Outputs)
	}
	for i := range project.Experiments {
		e := &project.Experiments[i]
		idx.add(Node{ID: e.ID, Kind: KindExperiment, Title: e.Title, Path: fmt.Sprintf("experiments[%d]", i), Source: e})
		idx.refs(e.ID, "hypotheses", fmt.Sprintf("experiments[%d].hypotheses", i), e.Hypotheses)
		idx.refs(e.ID, "workPackages", fmt.Sprintf("experiments[%d].workPackages", i), e.WorkPackages)
	}
	for i := range project.Sources {
		s := &project.Sources[i]
		idx.add(Node{ID: s.ID, Kind: KindSource, Title: s.Title, Path: fmt.Sprintf("sources[%d]", i), Source: s})
		idx.refs(s.ID, "linkedHypotheses", fmt.Sprintf("sources[%d].linkedHypotheses", i), s.LinkedHypotheses)
		idx.refs(s.ID, "linkedExperiments", fmt.Sprintf("sources[%d].linkedExperiments", i), s.LinkedExperiments)
	}
	for i := range project.Evidence {
		e := &project.Evidence[i]
		idx.add(Node{ID: e.ID, Kind: KindEvidence, Title: e.Summary, Path: fmt.Sprintf("evidence[%d]", i), Source: e})
		idx.refs(e.ID, "supports", fmt.Sprintf("evidence[%d].supports", i), e.Supports)
		idx.refs(e.ID, "rejects", fmt.Sprintf("evidence[%d].rejects", i), e.Rejects)
		idx.refs(e.ID, "inconclusiveFor", fmt.Sprintf("evidence[%d].inconclusiveFor", i), e.InconclusiveFor)
		idx.refs(e.ID, "sourceRefs", fmt.Sprintf("evidence[%d].sourceRefs", i), e.SourceRefs)
	}
	for i := range project.Decisions {
		d := &project.Decisions[i]
		idx.add(Node{ID: d.ID, Kind: KindDecision, Title: d.Title, Path: fmt.Sprintf("decisions[%d]", i), Source: d})
		idx.refs(d.ID, "evidence", fmt.Sprintf("decisions[%d].evidence", i), d.Evidence)
		idx.refs(d.ID, "supersedes", fmt.Sprintf("decisions[%d].supersedes", i), d.Supersedes)
		idx.refs(d.ID, "followUps", fmt.Sprintf("decisions[%d].followUps", i), d.FollowUps)
	}
	for i := range project.Reports {
		r := &project.Reports[i]
		idx.add(Node{ID: r.ID, Kind: KindReport, Title: r.Title, Path: fmt.Sprintf("reports[%d]", i), Source: r})
		idx.refs(r.ID, "includes", fmt.Sprintf("reports[%d].includes", i), r.Includes)
		for j, block := range r.Blocks {
			idx.refs(r.ID, "blocks.refs", fmt.Sprintf("reports[%d].blocks[%d].refs", i, j), block.Refs)
		}
	}
	for i := range project.ReviewRules {
		r := &project.ReviewRules[i]
		idx.add(Node{ID: r.ID, Kind: KindReviewRule, Title: r.Name, Path: fmt.Sprintf("reviewRules[%d]", i), Source: r})
	}
	for i := range project.Views {
		v := &project.Views[i]
		idx.add(Node{ID: v.ID, Kind: KindView, Title: v.Title, Path: fmt.Sprintf("views[%d]", i), Source: v})
		idx.refs(v.ID, "refs", fmt.Sprintf("views[%d].refs", i), v.Refs)
	}
	return idx
}

func (idx *Index) add(n Node) {
	idx.Nodes = append(idx.Nodes, n)
	if n.ID == "" {
		return
	}
	if first, ok := idx.ByID[n.ID]; ok {
		idx.Duplicates = append(idx.Duplicates, DuplicateID{ID: n.ID, First: first, Next: n})
		return
	}
	idx.ByID[n.ID] = n
}

func (idx *Index) refs(from spec.ID, kind, basePath string, ids []spec.ID) {
	for i, id := range ids {
		idx.Refs = append(idx.Refs, Reference{From: from, To: id, Kind: kind, Path: fmt.Sprintf("%s[%d]", basePath, i)})
	}
}

func (idx *Index) Find(id spec.ID) (Node, bool) {
	if idx == nil {
		return Node{}, false
	}
	n, ok := idx.ByID[id]
	return n, ok
}

func (idx *Index) NodesByKind(kind NodeKind) []Node {
	if idx == nil {
		return nil
	}
	ret := []Node{}
	for _, n := range idx.Nodes {
		if n.Kind == kind {
			ret = append(ret, n)
		}
	}
	return ret
}

func (idx *Index) SortedIDs() []spec.ID {
	ids := make([]spec.ID, 0, len(idx.ByID))
	for id := range idx.ByID {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
