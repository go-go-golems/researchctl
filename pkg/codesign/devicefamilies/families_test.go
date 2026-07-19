package devicefamilies_test

import (
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/devicefamilies"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func TestFamilyPresets(t *testing.T) {
	gpu := devicefamilies.NvidiaBlackwell("gpu0", codesignspec.JsonObject{"speed": float64(100)})
	if gpu.Type != "bandwidth_device" || gpu.Config["family"] != "nvidia_blackwell" || gpu.Config["speed"] != float64(100) {
		t.Fatalf("bad preset: %#v", gpu)
	}
}
