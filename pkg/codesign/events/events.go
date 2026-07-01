package events

import (
	"math"
	"sort"
)

type Event struct {
	RunID     string         `json:"runId" yaml:"runId"`
	EventID   string         `json:"eventId" yaml:"eventId"`
	EventType string         `json:"eventType" yaml:"eventType"`
	TsNS      int64          `json:"tsNs" yaml:"tsNs"`
	RequestID string         `json:"requestId,omitempty" yaml:"requestId,omitempty"`
	TaskID    string         `json:"taskId,omitempty" yaml:"taskId,omitempty"`
	DeviceID  string         `json:"deviceId,omitempty" yaml:"deviceId,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type Stream []Event

type GroupedStream map[string]Stream

func (s Stream) OfType(eventType string) Stream {
	return s.Where(func(e Event) bool { return e.EventType == eventType })
}

func (s Stream) Where(pred func(Event) bool) Stream {
	out := make(Stream, 0, len(s))
	for _, e := range s {
		if pred(e) {
			out = append(out, e)
		}
	}
	return out
}

func (s Stream) Count() int { return len(s) }

func (s Stream) Sum(sel func(Event) float64) float64 {
	var total float64
	for _, e := range s {
		total += sel(e)
	}
	return total
}

func (s Stream) Mean(sel func(Event) float64) float64 {
	if len(s) == 0 {
		return 0
	}
	return s.Sum(sel) / float64(len(s))
}

func (s Stream) Percentile(sel func(Event) float64, p float64) float64 {
	if len(s) == 0 {
		return 0
	}
	values := make([]float64, 0, len(s))
	for _, e := range s {
		values = append(values, sel(e))
	}
	sort.Float64s(values)
	if p <= 0 {
		return values[0]
	}
	if p >= 100 {
		return values[len(values)-1]
	}
	idx := int(math.Ceil((p/100)*float64(len(values)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(values) {
		idx = len(values) - 1
	}
	return values[idx]
}

func (s Stream) GroupBy(key func(Event) string) GroupedStream {
	groups := GroupedStream{}
	for _, e := range s {
		k := key(e)
		groups[k] = append(groups[k], e)
	}
	return groups
}

func (g GroupedStream) Count() map[string]int {
	out := map[string]int{}
	for k, events := range g {
		out[k] = len(events)
	}
	return out
}

func (g GroupedStream) Mean(sel func(Event) float64) map[string]float64 {
	out := map[string]float64{}
	for k, events := range g {
		out[k] = events.Mean(sel)
	}
	return out
}
