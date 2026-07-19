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
	docLimit := flag.Int("documents", 1, "maximum documents")
	flag.Parse()
	if *corpusPath == "" || *evaluationPath == "" || *out == "" || *docLimit < 1 { panic("corpus, evaluation, out, and positive documents are required") }
	var corpusIn ragoperators.CorpusArtifact
	var evalIn ragoperators.EvaluationArtifact
	mustJSON(*corpusPath, &corpusIn); mustJSON(*evaluationPath, &evalIn)

	// Greedily select cards in catalog order while retaining every judged relevant
	// document. Fill remaining slots in immutable corpus order. Only cards whose
	// full judgment set is present are retained.
	unitToRecord := map[string]string{}
	for _, r := range corpusIn.Corpus.Records {
		contentDigest, _ := ragcontract.Digest(r.Text)
		identity, _ := ragcontract.Digest(struct { Kind string; IDs []string; Digest string }{"units.identity", []string{r.ID}, contentDigest})
		unitToRecord["unit:"+identity[7:23]] = r.ID
	}
	chosen := map[string]bool{}
	for _, q := range evalIn.Dataset.Queries {
		add := 0
		for _, id := range q.RelevantIDs { if !chosen[unitToRecord[id]] { add++ } }
		if len(chosen)+add > *docLimit { continue }
		for _, id := range q.RelevantIDs { chosen[unitToRecord[id]] = true }
	}
	for _, r := range corpusIn.Corpus.Records {
		if len(chosen) == *docLimit { break }
		chosen[r.ID] = true
	}
	corpus := ragoperators.Corpus{SchemaVersion: corpusIn.Corpus.SchemaVersion}
	for _, r := range corpusIn.Corpus.Records { if chosen[r.ID] { corpus.Records = append(corpus.Records, r) } }
	dataset := ragoperators.EvaluationDataset{SchemaVersion: evalIn.Dataset.SchemaVersion}
	for _, q := range evalIn.Dataset.Queries {
		ok := len(q.RelevantIDs) > 0
		for _, id := range q.RelevantIDs { ok = ok && chosen[unitToRecord[id]] }
		if ok { dataset.Queries = append(dataset.Queries, q) }
	}
	if len(dataset.Queries) == 0 { panic("selection produced no judged queries") }
	corpusOut := ragoperators.NewCorpusArtifact(corpus, "rag-eval-ttc:canonical-bounded")
	evalOut := ragoperators.NewEvaluationArtifact(dataset, fmt.Sprintf("canonical-ttc-%ddoc", *docLimit), evalIn.Manifest.Split, evalIn.Manifest.Status, evalIn.Manifest.RelevanceTarget, corpusOut.Manifest.Digest)
	mustMkdir(*out)
	mustWrite(filepath.Join(*out, "corpus.json"), corpusOut)
	mustWrite(filepath.Join(*out, "evaluation.json"), evalOut)
	ids := make([]string, 0, len(dataset.Queries)); for _, q := range dataset.Queries { ids = append(ids, q.ID) }; sort.Strings(ids)
	mustWrite(filepath.Join(*out, "selection.json"), map[string]any{"schemaVersion":"rag-canonical-bounded-subset/v1", "documentLimit":*docLimit, "documentCount":len(corpus.Records), "queryCount":len(dataset.Queries), "queryIDs":ids, "corpusDigest":corpusOut.Manifest.Digest, "evaluationDigest":evalOut.Manifest.Digest, "sourceCorpusDigest":corpusIn.Manifest.Digest, "sourceEvaluationDigest":evalIn.Manifest.Digest})
}
func mustJSON(path string, into any) { b,e:=os.ReadFile(path); if e!=nil { panic(e) }; if e=json.Unmarshal(b,into); e!=nil { panic(e) } }
func mustWrite(path string, v any) { b,e:=json.MarshalIndent(v,"","  "); if e!=nil { panic(e) }; if e=os.WriteFile(path, append(b,'\n'),0o644); e!=nil { panic(e) } }
func mustMkdir(path string) { if e:=os.MkdirAll(path,0o755); e!=nil { panic(e) } }
