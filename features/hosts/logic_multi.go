package hosts

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// InUseError is de fout van DeleteHost als er nog applicaties op de host staan: 409 met code host_in_gebruik.
type InUseError struct{ Apps []string }

// Error bevat de code en de lijst van applicaties (de GUI toont deze tekst).
func (e InUseError) Error() string {
	return "host_in_gebruik: De host draait nog applicaties: " + strings.Join(e.Apps, ", ") +
		". Verwijder of verplaats ze eerst."
}

// Is laat errors.Is(e, ErrHostInUse) slagen.
func (e InUseError) Is(target error) bool { return target == ErrHostInUse }

// ToHostViewFull is ToHostView plus label, node en capaciteit (CapacityOf van de laatst bekende gegevens).
func ToHostViewFull(h Host) HostView {
	d := ToDetail(h)
	v := d.HostView
	v.Label = h.Label
	v.Node = h.Node
	v.Capaciteit = CapacityOf(Snapshot{CPU: d.CPU, Memory: d.Memory, Storage: d.Storage, Network: d.Network})
	return v
}

// ValidateNewHost: ValidateHostInput plus label-lengte en dubbele naam (hoofdletterongevoelig).
func ValidateNewHost(in HostInput, existing []Host) map[string]string {
	fields := ValidateHostInput(in)
	if utf8.RuneCountInString(strings.TrimSpace(in.Label)) > MaxLabelLen {
		fields["label"] = "is te lang (maximaal 50 tekens)"
	}
	name := strings.TrimSpace(in.Naam)
	if name != "" && fields["naam"] == "" {
		for _, h := range existing {
			if strings.EqualFold(h.Name, name) {
				fields["naam"] = "bestaat al"
				break
			}
		}
	}
	return fields
}

// ResolveNode kiest de node; zie de eerdere beschrijving: lege nodes geeft (wanted, "").
func ResolveNode(nodes []string, wanted string) (node, msg string) {
	wanted = strings.TrimSpace(wanted)
	if len(nodes) == 0 {
		return wanted, ""
	}
	if wanted == "" {
		return nodes[0], ""
	}
	for _, n := range nodes {
		if n == wanted {
			return wanted, ""
		}
	}
	return "", "bestaat niet op deze host; beschikbaar: " + strings.Join(nodes, ", ")
}

func resourceOf(total, used float64) Resource {
	free := total - used
	if free < 0 {
		free = 0
	}
	return Resource{Totaal: total, Gebruikt: used, Vrij: free}
}

// CapacityOf zet een Snapshot om naar Capaciteit.
func CapacityOf(s Snapshot) Capaciteit {
	cores := float64(s.CPU.Cores)
	var st, su float64
	for _, x := range s.Storage {
		st += float64(x.Total)
		su += float64(x.Used)
	}
	return Capaciteit{
		CPU:      Resource{Totaal: cores, Gebruikt: cores * s.CPU.UsagePct / 100, Vrij: cores - cores*s.CPU.UsagePct/100},
		Geheugen: resourceOf(float64(s.Memory.Total), float64(s.Memory.Used)),
		Schijf:   resourceOf(st, su),
	}
}

func addResource(a *Resource, b Resource) {
	a.Totaal += b.Totaal
	a.Gebruikt += b.Gebruikt
	a.Vrij += b.Vrij
}

// BuildOverview maakt HostOverview (gesorteerd, totalen van online hosts, aantallen).
func BuildOverview(views []HostView) HostOverview {
	hosts := make([]HostView, len(views))
	copy(hosts, views)
	sort.SliceStable(hosts, func(i, j int) bool {
		a, b := hosts[i], hosts[j]
		ao, bo := a.Status != StatusOnline, b.Status != StatusOnline
		if ao != bo {
			return ao
		}
		an, bn := strings.ToLower(a.Naam), strings.ToLower(b.Naam)
		if an != bn {
			return an < bn
		}
		return a.ID < b.ID
	})
	o := HostOverview{Hosts: hosts}
	for _, h := range hosts {
		if h.Status != StatusOnline {
			o.Offline++
			continue
		}
		o.Online++
		addResource(&o.Totalen.CPU, h.Capaciteit.CPU)
		addResource(&o.Totalen.Geheugen, h.Capaciteit.Geheugen)
		addResource(&o.Totalen.Schijf, h.Capaciteit.Schijf)
	}
	return o
}

func pct(used, total *float64) float64 {
	if used == nil || total == nil || *total <= 0 {
		return 0
	}
	return clampPct(*used / *total * 100)
}

func clampPct(v float64) float64 {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	return math.Round(v*10) / 10
}

// HistoryFromRRD zet rrddata-rijen om naar meetpunten (oplopend op tijd, nooit nil).
func HistoryFromRRD(raw []RRDPoint) []HistoryPoint {
	out := make([]HistoryPoint, 0, len(raw))
	for _, r := range raw {
		if r.Time <= 0 {
			continue
		}
		p := HistoryPoint{Tijd: r.Time, Geheugen: pct(r.MemUsed, r.MemTotal), Schijf: pct(r.RootUsed, r.RootTotal)}
		if r.CPU != nil {
			p.CPU = clampPct(*r.CPU * 100)
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tijd < out[j].Tijd })
	return out
}
