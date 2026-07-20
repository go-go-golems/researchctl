// Build canonical bounded TTC artifacts from envelopes resolved by the RAG TTC
// catalog. It never hand-authors source records or judgments.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/go-go-golems/rag-evaluation-system/pkg/ragcontract"
	"github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators"
)

func main() {
	corpusPath := flag.String("corpus", "", "resolved corpus envelope")
	evaluationPath := flag.String("evaluation", "", "resolved evaluation envelope")
	out := flag.String("out", "", "output directory")
	docLimit := flag.Int("documents", 1, "exact document count")
	queryLimit := flag.Int("queries", 1, "exact judged query count")
	flag.Parse()
	if *corpusPath == "" || *evaluationPath == "" || *out == "" || *docLimit < 1 || *queryLimit < 1 {
		panic("corpus, evaluation, out, and positive documents/queries are required")
	}
	var corpusIn ragoperators.CorpusArtifact
	var evalIn ragoperators.EvaluationArtifact
	mustJSON(*corpusPath, &corpusIn)
	mustJSON(*evaluationPath, &evalIn)

	// Select exact cardinalities from catalog-resolved judgments. At each step,
	// choose the query with the smallest additional source-text footprint that
	// still fits the document limit; ties use query ID. This makes the bounded
	// benchmark operationally meaningful rather than accidentally dominated by
	// a few huge source records.
	unitToRecord := map[string]string{}
	for _, r := range corpusIn.Corpus.Records {
		contentDigest, _ := ragcontract.Digest(r.Text)
		identity, _ := ragcontract.Digest(struct {
			Kind   string
			IDs    []string
			Digest string
		}{"units.identity", []string{r.ID}, contentDigest})
		unitToRecord["unit:"+identity[7:23]] = r.ID
	}
	records := map[string]ragoperators.SourceRecord{}
	for _, r := range corpusIn.Corpus.Records {
		records[r.ID] = r
	}
	chosen := map[string]bool{}
	dataset := ragoperators.EvaluationDataset{SchemaVersion: evalIn.Dataset.SchemaVersion}
	for len(dataset.Queries) < *queryLimit {
		bestIndex, bestBytes, bestID := -1, -1, ""
		for index, q := range evalIn.Dataset.Queries {
			already := false
			for _, selected := range dataset.Queries {
				if selected.ID == q.ID {
					already = true
					break
				}
			}
			if already || len(q.RelevantIDs) == 0 {
				continue
			}
			after := map[string]bool{}
			for id := range chosen {
				after[id] = true
			}
			bytes := 0
			for _, unitID := range q.RelevantIDs {
				recordID := unitToRecord[unitID]
				if recordID == "" {
					after = nil
					break
				}
				if !after[recordID] {
					after[recordID] = true
					bytes += len(records[recordID].Text)
				}
			}
			if after == nil || len(after) > *docLimit {
				continue
			}
			if bestIndex < 0 || bytes < bestBytes || (bytes == bestBytes && q.ID < bestID) {
				bestIndex, bestBytes, bestID = index, bytes, q.ID
			}
		}
		if bestIndex < 0 {
			panic(fmt.Sprintf("selection produced %d queries, need %d", len(dataset.Queries), *queryLimit))
		}
		q := evalIn.Dataset.Queries[bestIndex]
		dataset.Queries = append(dataset.Queries, q)
		for _, unitID := range q.RelevantIDs {
			chosen[unitToRecord[unitID]] = true
		}
	}
	if len(chosen) > *docLimit {
		panic("selected documents exceed limit")
	}
	fillers := make([]ragoperators.SourceRecord, 0)
	for _, r := range corpusIn.Corpus.Records {
		if !chosen[r.ID] {
			fillers = append(fillers, r)
		}
	}
	sort.Slice(fillers, func(i, j int) bool {
		if len(fillers[i].Text) != len(fillers[j].Text) {
			return len(fillers[i].Text) < len(fillers[j].Text)
		}
		return fillers[i].ID < fillers[j].ID
	})
	for _, r := range fillers {
		if len(chosen) == *docLimit {
			break
		}
		chosen[r.ID] = true
	}
	corpus := ragoperators.Corpus{SchemaVersion: corpusIn.Corpus.SchemaVersion}
	for _, r := range corpusIn.Corpus.Records {
		if chosen[r.ID] {
			corpus.Records = append(corpus.Records, r)
		}
	}
	corpusOut := ragoperators.NewCorpusArtifact(corpus, "rag-eval-ttc:canonical-bounded")
	evalOut := ragoperators.NewEvaluationArtifact(dataset, fmt.Sprintf("canonical-ttc-%ddoc", *docLimit), evalIn.Manifest.Split, evalIn.Manifest.Status, evalIn.Manifest.RelevanceTarget, corpusOut.Manifest.Digest)
	mustMkdir(*out)
	mustWrite(filepath.Join(*out, "corpus.json"), corpusOut)
	mustWrite(filepath.Join(*out, "evaluation.json"), evalOut)
	ids := make([]string, 0, len(dataset.Queries))
	for _, q := range dataset.Queries {
		ids = append(ids, q.ID)
	}
	sort.Strings(ids)
	mustWrite(filepath.Join(*out, "selection.json"), map[string]any{"schemaVersion": "rag-canonical-bounded-subset/v1", "documentLimit": *docLimit, "queryLimit": *queryLimit, "documentCount": len(corpus.Records), "queryCount": len(dataset.Queries), "queryIDs": ids, "corpusDigest": corpusOut.Manifest.Digest, "evaluationDigest": evalOut.Manifest.Digest, "sourceCorpusDigest": corpusIn.Manifest.Digest, "sourceEvaluationDigest": evalIn.Manifest.Digest})
}
func mustJSON(path string, into any) {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	if e = json.Unmarshal(b, into); e != nil {
		panic(e)
	}
}
func mustWrite(path string, v any) {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		panic(e)
	}
	if e = os.WriteFile(path, append(b, '\n'), 0o644); e != nil {
		panic(e)
	}
}
func mustMkdir(path string) {
	if e := os.MkdirAll(path, 0o755); e != nil {
		panic(e)
	}
}
