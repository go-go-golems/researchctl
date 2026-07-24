package experimentanalysis

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func Publish(root string, dataset Dataset, result Result) (Result, string, error) {
	if root == "" {
		return Result{}, "", fmt.Errorf("analysis output root is required")
	}
	id := strings.TrimPrefix(result.Digest, "sha256:")
	dir := filepath.Join(root, result.ID, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Result{}, "", err
	}
	files := map[string]struct {
		body  []byte
		media string
	}{}
	datasetBody, err := lab.CanonicalJSON(dataset)
	if err != nil {
		return Result{}, "", err
	}
	files["dataset.json"] = struct {
		body  []byte
		media string
	}{append(datasetBody, '\n'), "application/json"}
	tableBody, err := lab.CanonicalJSON(result.Rows)
	if err != nil {
		return Result{}, "", err
	}
	files["table.json"] = struct {
		body  []byte
		media string
	}{append(tableBody, '\n'), "application/json"}
	csvBody, err := renderCSV(result.Rows)
	if err != nil {
		return Result{}, "", err
	}
	files["table.csv"] = struct {
		body  []byte
		media string
	}{csvBody, "text/csv"}
	for _, chart := range result.Spec.Charts {
		body, err := renderSVG(chart, result.Rows)
		if err != nil {
			return Result{}, "", err
		}
		files["chart-"+safeName(chart.ID)+".svg"] = struct {
			body  []byte
			media string
		}{body, "image/svg+xml"}
	}
	files["report.md"] = struct {
		body  []byte
		media string
	}{renderReport(dataset, result), "text/markdown"}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	result.Files = []OutputFile{}
	for _, path := range paths {
		current := files[path]
		if err := writeImmutable(filepath.Join(dir, path), current.body); err != nil {
			return Result{}, "", err
		}
		sum := sha256.Sum256(current.body)
		result.Files = append(result.Files, OutputFile{Path: path, Digest: "sha256:" + hex.EncodeToString(sum[:]), SizeBytes: int64(len(current.body)), MediaType: current.media})
	}
	result.Digest = ""
	digest, _, err := lab.ContentDigestJSON(result)
	if err != nil {
		return Result{}, "", err
	}
	result.Digest = digest
	manifest, err := lab.CanonicalJSON(result)
	if err != nil {
		return Result{}, "", err
	}
	if err := writeImmutable(filepath.Join(dir, "result.json"), append(manifest, '\n')); err != nil {
		return Result{}, "", err
	}
	return result, dir, nil
}

func writeImmutable(path string, body []byte) error {
	existing, err := os.ReadFile(path)
	if err == nil {
		if bytes.Equal(existing, body) {
			return nil
		}
		return fmt.Errorf("analysis artifact conflict at %s", path)
	}
	if !os.IsNotExist(err) {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err = file.Write(body); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
func renderCSV(rows []map[string]any) ([]byte, error) {
	columns := []string{}
	seen := map[string]bool{}
	for _, row := range rows {
		for key := range row {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}
	sort.Strings(columns)
	var out bytes.Buffer
	writer := csv.NewWriter(&out)
	if err := writer.Write(columns); err != nil {
		return nil, err
	}
	for _, row := range rows {
		record := make([]string, len(columns))
		for i, key := range columns {
			raw, err := json.Marshal(row[key])
			if err != nil {
				return nil, err
			}
			record[i] = string(raw)
		}
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return out.Bytes(), writer.Error()
}
func renderReport(dataset Dataset, result Result) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "# %s\n\n", first(result.Spec.Title, result.ID))
	fmt.Fprintf(&out, "- Dataset: `%s`\n- Analysis source: `%s`\n- Runs: %d\n- Groups: %d\n\n", dataset.Digest, result.SourceDigest, len(dataset.Runs), len(result.Rows))
	out.WriteString("## Completeness and results\n\n")
	for _, row := range result.Rows {
		raw, _ := json.Marshal(row)
		fmt.Fprintf(&out, "- `%s`\n", raw)
	}
	if result.Spec.Interpretation != "" {
		out.WriteString("\n## Interpretation\n\n")
		out.WriteString(result.Spec.Interpretation)
		out.WriteString("\n")
	}
	out.WriteString("\n## Reproduction\n\nRegenerate with the exact checked-in analysis source and immutable laboratory database recorded by the invoking command. Missing measurements are not coerced to zero; confidence intervals use runs as the sampling unit.\n")
	return []byte(out.String())
}
func renderSVG(chart Chart, rows []map[string]any) ([]byte, error) {
	const width, height = 800, 420
	type point struct {
		x  string
		y  float64
		ok bool
	}
	points := make([]point, len(rows))
	minimum, maximum := 0., 0.
	have := false
	for i, row := range rows {
		x := fmt.Sprint(row[chart.X])
		value, ok := numericPath(row, chart.Y)
		points[i] = point{x: x, y: value, ok: ok}
		if ok {
			if !have || value < minimum {
				minimum = value
			}
			if !have || value > maximum {
				maximum = value
			}
			have = true
		}
	}
	if !have {
		return nil, fmt.Errorf("chart %s has no numeric y values at %s", chart.ID, chart.Y)
	}
	if minimum == maximum {
		minimum = 0
		if maximum == 0 {
			maximum = 1
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\" role=\"img\" aria-labelledby=\"title\">\n<title id=\"title\">%s</title>\n", width, height, width, height, html.EscapeString(chart.Title))
	out.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"white\"/>")
	fmt.Fprintf(&out, "<text x=\"400\" y=\"24\" text-anchor=\"middle\" font-size=\"16\" font-weight=\"bold\">%s</text>", html.EscapeString(chart.Title))
	out.WriteString("<line x1=\"80\" y1=\"350\" x2=\"720\" y2=\"350\" stroke=\"black\"/><line x1=\"80\" y1=\"45\" x2=\"80\" y2=\"350\" stroke=\"black\"/>\n")
	for i, p := range points {
		if !p.ok {
			continue
		}
		x := 400.
		if len(points) > 1 {
			x = 110 + 580*float64(i)/float64(len(points)-1)
		}
		y := 350 - 300*(p.y-minimum)/(maximum-minimum)
		fmt.Fprintf(&out, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"5\" fill=\"#174ea6\"/><text x=\"%.1f\" y=\"375\" text-anchor=\"middle\" font-size=\"12\">%s</text>\n", x, y, x, html.EscapeString(p.x))
	}
	fmt.Fprintf(&out, "<text x=\"35\" y=\"50\" font-size=\"12\">%s</text><text x=\"35\" y=\"350\" font-size=\"12\">%s</text><text x=\"400\" y=\"410\" text-anchor=\"middle\" font-size=\"12\">%s</text></svg>\n", strconv.FormatFloat(maximum, 'g', 5, 64), strconv.FormatFloat(minimum, 'g', 5, 64), html.EscapeString(chart.X))
	return []byte(out.String()), nil
}
func numericPath(row map[string]any, path string) (float64, bool) {
	var current any = row
	for _, part := range strings.Split(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return 0, false
		}
		current, ok = object[part]
		if !ok {
			return 0, false
		}
	}
	switch value := current.(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	case int64:
		return float64(value), true
	default:
		return 0, false
	}
}
func safeName(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, value)
}
func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
