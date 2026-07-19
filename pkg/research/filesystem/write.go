package filesystem

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type WriteResult struct {
	Written []string `json:"written" yaml:"written"`
	Skipped []string `json:"skipped" yaml:"skipped"`
}

func Execute(ctx context.Context, plan Plan) (WriteResult, error) {
	var res WriteResult
	for _, f := range plan.Files {
		if f.Action == ActionConflict {
			return res, fmt.Errorf("conflict at %s: %s", f.Path, f.Reason)
		}
	}
	for _, f := range plan.Files {
		select {
		case <-ctx.Done():
			return res, ctx.Err()
		default:
		}
		abs := filepath.Join(plan.RootDir, filepath.FromSlash(f.Path))
		switch f.Action {
		case ActionCreate, ActionUpdateGenerated, ActionUpdateForced:
			if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
				return res, err
			}
			if err := os.WriteFile(abs, f.Content, 0o644); err != nil {
				return res, err
			}
			res.Written = append(res.Written, f.Path)
		case ActionSkipExisting:
			res.Skipped = append(res.Skipped, f.Path)
		case ActionConflict:
			return res, fmt.Errorf("conflict at %s: %s", f.Path, f.Reason)
		}
	}
	return res, nil
}
