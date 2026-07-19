package filesystem

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

type Action string

const (
	ActionCreate          Action = "create"
	ActionUpdateGenerated Action = "update-generated"
	ActionUpdateForced    Action = "update-forced"
	ActionSkipExisting    Action = "skip-existing"
	ActionConflict        Action = "conflict"
)

type Options struct {
	RootDir string
	Force   bool
}

type Plan struct {
	RootDir string     `json:"rootDir" yaml:"rootDir"`
	Files   []FilePlan `json:"files" yaml:"files"`
}

type FilePlan struct {
	Path      string `json:"path" yaml:"path"`
	Action    Action `json:"action" yaml:"action"`
	Generated bool   `json:"generated" yaml:"generated"`
	Reason    string `json:"reason,omitempty" yaml:"reason,omitempty"`
	Content   []byte `json:"-" yaml:"-"`
}

func BuildPlan(project *spec.ResearchProjectSpec, opts Options) (Plan, error) {
	root := opts.RootDir
	if root == "" {
		root = "."
	}
	p := Plan{RootDir: root}
	seen := map[string]bool{}
	add := func(rel string, content []byte, generated bool) error {
		if seen[rel] {
			return fmt.Errorf("duplicate generated path %q: distinct entity IDs collapsed to the same filename segment; rename one of the colliding entities", rel)
		}
		fp, err := classify(root, rel, content, generated, opts.Force)
		if err != nil {
			return err
		}
		seen[rel] = true
		p.Files = append(p.Files, fp)
		return nil
	}
	content, err := projectYAML(project)
	if err != nil {
		return p, err
	}
	if err := add("research/project.yaml", content, true); err != nil {
		return p, err
	}
	hyp, err := hypothesesYAML(project)
	if err != nil {
		return p, err
	}
	if err := add("research/hypotheses.yaml", hyp, true); err != nil {
		return p, err
	}
	for _, e := range project.Experiments {
		dir := filepath.ToSlash(filepath.Join("experiments", entityFilename(string(e.ID), e.Title, "")))
		y, err := experimentYAML(e)
		if err != nil {
			return p, err
		}
		if err := add(filepath.ToSlash(filepath.Join(dir, "experiment.yaml")), y, true); err != nil {
			return p, err
		}
		if err := add(filepath.ToSlash(filepath.Join(dir, "runbook.md")), experimentRunbook(e), true); err != nil {
			return p, err
		}
	}
	for _, d := range project.Decisions {
		if err := add(filepath.ToSlash(filepath.Join("research/decisions", entityFilename(string(d.ID), d.Title, ".md"))), decisionMarkdown(d), true); err != nil {
			return p, err
		}
	}
	for _, s := range project.Sources {
		if err := add(filepath.ToSlash(filepath.Join("research/sources", entityFilename(string(s.ID), s.Title, ".md"))), sourceMarkdown(s), true); err != nil {
			return p, err
		}
	}
	for _, r := range project.Reports {
		if err := add(filepath.ToSlash(filepath.Join("research/reports", entityFilename(string(r.ID), r.Title, ".md"))), reportMarkdown(r), true); err != nil {
			return p, err
		}
	}
	for _, v := range project.Views {
		if err := add(filepath.ToSlash(filepath.Join("research/views", entityFilename(string(v.ID), v.Title, ".md"))), viewMarkdown(v), true); err != nil {
			return p, err
		}
	}
	return p, nil
}

func classify(root, rel string, content []byte, generated bool, force bool) (FilePlan, error) {
	path := filepath.Join(root, filepath.FromSlash(rel))
	fp := FilePlan{Path: rel, Content: append([]byte(nil), content...), Generated: generated}
	existing, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			fp.Action = ActionCreate
			return fp, nil
		}
		return fp, err
	}
	if bytes.Equal(existing, content) {
		fp.Action = ActionSkipExisting
		fp.Reason = "content already up to date"
		return fp, nil
	}
	if strings.Contains(string(existing), GeneratedMarker) {
		fp.Action = ActionUpdateGenerated
		return fp, nil
	}
	if force {
		fp.Action = ActionUpdateForced
		fp.Reason = "force enabled"
		return fp, nil
	}
	fp.Action = ActionConflict
	fp.Reason = fmt.Sprintf("existing file is not marked with %q", GeneratedMarker)
	return fp, nil
}
