package platform

import (
	"sort"
	"strconv"
	"strings"
)

// Rechtgezet: CounterAdd, SetGauge, HistogramObserve en Render zijn volledig uitgewerkt (waren vastgelopen); NewRegistry kopieert de grenzen.

// NewRegistry maakt een lege registry; bounds zijn de histogramgrenzen (oplopend; leeg = DefaultBuckets).
func NewRegistry(bounds []float64) *Registry {
	if len(bounds) == 0 {
		bounds = DefaultBuckets
	}
	cp := append([]float64(nil), bounds...)
	return &Registry{
		bounds: cp,
		meta:   map[string]metricMeta{},
		data:   map[string]map[string]*series{},
	}
}

// Describe legt help-tekst en soort ("counter", "gauge" of "histogram") van een metric vast.
func (r *Registry) Describe(name, help, kind string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.meta[name] = metricMeta{help: help, kind: kind}
}

// sortedLabels geeft de labels op naam gesorteerd.
func sortedLabels(l Labels) [][2]string {
	out := make([][2]string, 0, len(l))
	for k, v := range l {
		out = append(out, [2]string{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

// labelKey is de sleutel van een reeks binnen een metric: gesorteerde naam=waarde, gescheiden door \xff.
func labelKey(l Labels) string {
	parts := make([]string, 0, len(l))
	for _, kv := range sortedLabels(l) {
		parts = append(parts, kv[0]+"="+kv[1])
	}
	return strings.Join(parts, "\xff")
}

// seriesFor geeft (en maakt zo nodig) de reeks. Aanroeper houdt r.mu vast.
func (r *Registry) seriesFor(name string, l Labels) *series {
	m := r.data[name]
	if m == nil {
		m = map[string]*series{}
		r.data[name] = m
	}
	key := labelKey(l)
	s := m[key]
	if s == nil {
		cp := Labels{}
		for k, v := range l {
			cp[k] = v
		}
		s = &series{labels: cp}
		if r.meta[name].kind == "histogram" {
			s.buckets = make([]uint64, len(r.bounds)+1)
		}
		m[key] = s
	}
	return s
}

// CounterAdd telt v op bij de reeks (name, labels).
func (r *Registry) CounterAdd(name string, labels Labels, v float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seriesFor(name, labels).value += v
}

// SetGauge zet de reeks (name, labels) op v.
func (r *Registry) SetGauge(name string, labels Labels, v float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seriesFor(name, labels).value = v
}

// HistogramObserve legt een waarneming vast in de eerste bucket met seconds <= grens (anders +Inf).
func (r *Registry) HistogramObserve(name string, labels Labels, seconds float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.seriesFor(name, labels)
	if s.buckets == nil {
		s.buckets = make([]uint64, len(r.bounds)+1)
	}
	idx := len(r.bounds)
	for i, b := range r.bounds {
		if seconds <= b {
			idx = i
			break
		}
	}
	s.buckets[idx]++
	s.count++
	s.sum += seconds
}

// Render schrijft alle metrics in Prometheus-tekstformaat 0.0.4, deterministisch gesorteerd.
func (r *Registry) Render() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	names := make([]string, 0, len(r.data))
	for n := range r.data {
		names = append(names, n)
	}
	sort.Strings(names)
	var sb strings.Builder
	for _, name := range names {
		meta, described := r.meta[name]
		if described {
			sb.WriteString("# HELP " + name + " " + meta.help + "\n")
			sb.WriteString("# TYPE " + name + " " + meta.kind + "\n")
		}
		keys := make([]string, 0, len(r.data[name]))
		for k := range r.data[name] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			s := r.data[name][k]
			if meta.kind == "histogram" {
				r.renderHistogram(&sb, name, s)
				continue
			}
			sb.WriteString(FormatSample(name, sortedLabels(s.labels), s.value) + "\n")
		}
	}
	return sb.String()
}

// renderHistogram schrijft één histogramreeks (aanroeper houdt r.mu vast).
func (r *Registry) renderHistogram(sb *strings.Builder, name string, s *series) {
	base := sortedLabels(s.labels)
	with := func(le string) [][2]string {
		return append(append([][2]string{}, base...), [2]string{"le", le})
	}
	var cum uint64
	for i, b := range r.bounds {
		if i < len(s.buckets) {
			cum += s.buckets[i]
		}
		le := strconv.FormatFloat(b, 'g', -1, 64)
		sb.WriteString(FormatSample(name+"_bucket", with(le), float64(cum)) + "\n")
	}
	sb.WriteString(FormatSample(name+"_bucket", with("+Inf"), float64(s.count)) + "\n")
	sb.WriteString(FormatSample(name+"_sum", base, s.sum) + "\n")
	sb.WriteString(FormatSample(name+"_count", base, float64(s.count)) + "\n")
}
