// Package doc embeds xgoja provider help pages for the researchctl runtime modules.
package doc

import "embed"

//go:embed *.md
var docFS embed.FS

func FS() embed.FS { return docFS }
