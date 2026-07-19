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

	// Select exactly docLimit source records by deterministic maximum coverage of
	// complete relevance judgments, then retain the first queryLimit catalog-order
	// queries whose full judgments are contained in that corpus. This preserves
	// catalog provenance while creating an exact, reproducible bounded workload.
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
	chosen := map[string]bool{}
	for len(chosen) < *docLimit {
		bestID, bestCoverage := "", -1
		for _, candidate := range corpusIn.Corpus.Records {
			if chosen[candidate.ID] {
				continue
			}
			after := make(map[string]bool, len(chosen)+1)
			for id := range chosen {
				after[id] = true
			}
			after[candidate.ID] = true
			coverage := 0
			for _, q := range evalIn.Dataset.Queries {
				ok := len(q.RelevantIDs) > 0
				for _, id := range q.RelevantIDs {
					ok = ok && after[unitToRecord[id]]
				}
				if ok {
					coverage++
				}
			}
			if coverage > bestCoverage || (coverage == bestCoverage && (bestID == "" || candidate.ID < bestID)) {
				bestID, bestCoverage = candidate.ID, coverage
			}
		}
		if bestID == "" {
			panic("unable to select document")
		}
		chosen[bestID] = true
	}
	corpus := ragoperators.Corpus{SchemaVersion: corpusIn.Corpus.SchemaVersion}
	for _, r := range corpusIn.Corpus.Records {
		if chosen[r.ID] {
			corpus.Records = append(corpus.Records, r)
		}
	}
	dataset := ragoperators.EvaluationDataset{SchemaVersion: evalIn.Dataset.SchemaVersion}
	for _, q := range evalIn.Dataset.Queries {
		ok := len(q.RelevantIDs) > 0
		for _, id := range q.RelevantIDs {
			ok = ok && chosen[unitToRecord[id]]
		}
		if ok && len(dataset.Queries) < *queryLimit {
			dataset.Queries = append(dataset.Queries, q)
		}
	}
	if len(dataset.Queries) != *queryLimit {
		panic(fmt.Sprintf("selection produced %d queries, need %d", len(dataset.Queries), *queryLimit))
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
