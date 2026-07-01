package workloads_test

import (
	"io"
	"testing"

	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/codesign/workloads"
)

func TestFixedWorkload(t *testing.T) {
	wl, err := workloads.NewFixed(codesignspec.WorkloadSpec{Type: "fixed", Count: 3, InterarrivalNS: 10, Stages: []codesignspec.StageSpec{{ID: "s", ComputeUnits: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{0, 10, 20}
	for i, expected := range want {
		req, err := wl.NextRequest()
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		if req.ArrivalNS != expected || req.ID == "" || len(req.Stages) != 1 {
			t.Fatalf("bad request %d: %#v", i, req)
		}
	}
	if _, err := wl.NextRequest(); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestPoissonWorkloadDeterministic(t *testing.T) {
	spec := codesignspec.WorkloadSpec{Type: "poisson", Count: 5, Config: codesignspec.JsonObject{"meanInterarrivalNs": float64(10), "seed": float64(7)}, Stages: []codesignspec.StageSpec{{ID: "s", ComputeUnits: 1}}}
	first, err := workloads.NewPoisson(spec)
	if err != nil {
		t.Fatal(err)
	}
	second, err := workloads.NewPoisson(spec)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		a, err := first.NextRequest()
		if err != nil {
			t.Fatal(err)
		}
		b, err := second.NextRequest()
		if err != nil {
			t.Fatal(err)
		}
		if a.ArrivalNS != b.ArrivalNS {
			t.Fatalf("arrival mismatch at %d: %d != %d", i, a.ArrivalNS, b.ArrivalNS)
		}
	}
}

func TestBurstyWorkload(t *testing.T) {
	wl, err := workloads.NewBursty(codesignspec.WorkloadSpec{Type: "bursty", Config: codesignspec.JsonObject{"bursts": float64(2), "burstSize": float64(3), "intraBurstInterarrivalNs": float64(2), "gapNs": float64(100)}, Stages: []codesignspec.StageSpec{{ID: "s", ComputeUnits: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{0, 2, 4, 100, 102, 104}
	for i, expected := range want {
		req, err := wl.NextRequest()
		if err != nil {
			t.Fatal(err)
		}
		if req.ArrivalNS != expected {
			t.Fatalf("arrival %d: want %d got %d", i, expected, req.ArrivalNS)
		}
	}
}

func TestTraceWorkload(t *testing.T) {
	wl, err := workloads.NewTrace(codesignspec.WorkloadSpec{Type: "trace", Config: codesignspec.JsonObject{"arrivalsNs": []any{float64(0), float64(5), float64(9)}}, Stages: []codesignspec.StageSpec{{ID: "s", ComputeUnits: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	for i, expected := range []int64{0, 5, 9} {
		req, err := wl.NextRequest()
		if err != nil {
			t.Fatal(err)
		}
		if req.ArrivalNS != expected {
			t.Fatalf("arrival %d: want %d got %d", i, expected, req.ArrivalNS)
		}
	}
}
