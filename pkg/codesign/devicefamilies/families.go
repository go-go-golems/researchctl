package devicefamilies

import codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"

func CPU(id string, opts codesignspec.JsonObject) codesignspec.DeviceSpec {
	return codesignspec.DeviceSpec{ID: id, Type: "simple_device", Config: merge(codesignspec.JsonObject{"speed": float64(1), "lanes": float64(1), "family": "cpu"}, opts)}
}

func GPU(id string, opts codesignspec.JsonObject) codesignspec.DeviceSpec {
	return codesignspec.DeviceSpec{ID: id, Type: "bandwidth_device", Config: merge(codesignspec.JsonObject{"speed": float64(10), "bandwidthBytesPerNs": float64(1024), "setupNs": float64(500), "family": "gpu"}, opts)}
}

func AppleMSeries(id string, opts codesignspec.JsonObject) codesignspec.DeviceSpec {
	return codesignspec.DeviceSpec{ID: id, Type: "bandwidth_device", Config: merge(codesignspec.JsonObject{"speed": float64(12), "bandwidthBytesPerNs": float64(4096), "setupNs": float64(100), "unifiedMemory": true, "family": "apple_m_series"}, opts)}
}

func NvidiaBlackwell(id string, opts codesignspec.JsonObject) codesignspec.DeviceSpec {
	return codesignspec.DeviceSpec{ID: id, Type: "bandwidth_device", Config: merge(codesignspec.JsonObject{"speed": float64(80), "bandwidthBytesPerNs": float64(8192), "setupNs": float64(800), "tensorCores": true, "family": "nvidia_blackwell"}, opts)}
}

func DisaggregatedMemory(id string, opts codesignspec.JsonObject) codesignspec.DeviceSpec {
	return codesignspec.DeviceSpec{ID: id, Type: "bandwidth_device", Config: merge(codesignspec.JsonObject{"speed": float64(2), "bandwidthBytesPerNs": float64(256), "setupNs": float64(1000), "family": "disaggregated_memory"}, opts)}
}

func merge(base, overrides codesignspec.JsonObject) codesignspec.JsonObject {
	out := codesignspec.JsonObject{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overrides {
		out[k] = v
	}
	return out
}
