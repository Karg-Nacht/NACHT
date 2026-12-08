// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	BaselineVersion = 1
	maxSeries       = 96
	maxSamples      = 64
	warmSamples     = 8
	minInterval     = 30 * time.Second
	maxInterval     = 2 * time.Hour
	baselineAge     = 7 * 24 * time.Hour
)

type metricSpec struct {
	floor, ceiling float64
	warmCeiling    float64
}

var baselineMetrics = map[string]metricSpec{
	"baseline.cpu":                  {5, 100, 90},
	"baseline.memory":               {3, 100, 95},
	"baseline.commit":               {3, 100, 95},
	"baseline.disk_read":            {1 << 20, 1 << 52, 1 << 52},
	"baseline.disk_write":           {1 << 20, 1 << 52, 1 << 52},
	"baseline.handles":              {16, 1 << 32, 1 << 32},
	"baseline.cpu_frequency":        {300, 15000, 15000},
	"baseline.cpu_temperature":      {10, 105, 85},
	"baseline.gpu.temperature":      {10, 105, 85},
	"baseline.gpu.busy":             {10, 100, 90},
	"baseline.gpu.power":            {15, 10000, 10000},
	"baseline.gpu.graphics_clock":   {200, 100000, 100000},
	"baseline.gpu.memory_clock":     {200, 100000, 100000},
	"baseline.gpu.framebuffer_used": {256 << 20, 1 << 52, 1 << 52},
}

type BaselineInput struct {
	// All samples must come from the supplied graph. The regime describes
	// proven boot, power and sampling conditions for these observations.
	Boot, Power, Regime string
}

type Sample struct {
	At    time.Time `json:"at"`
	Value float64   `json:"value"`
}

type Series struct {
	Key            string    `json:"key"`
	Samples        []Sample  `json:"samples"`
	Last           time.Time `json:"last"`
	EWMA           float64   `json:"ewma"`
	Streak         int       `json:"streak"`
	Direction      int       `json:"direction"`
	StreakStart    time.Time `json:"streak_start,omitempty"`
	Anchor         float64   `json:"anchor"`
	DriftRun       int       `json:"drift_run"`
	DriftDirection int       `json:"drift_direction"`
}

type Baseline struct {
	Version int      `json:"version"`
	Series  []Series `json:"series"`
}

type BaselineStatus struct {
	Field   string   `json:"field"`
	Entity  Entity   `json:"entity"`
	State   string   `json:"state"`
	Samples int      `json:"sample_count"`
	Median  *float64 `json:"median,omitempty"`
	MAD     *float64 `json:"mad,omitempty"`
	Trend   *float64 `json:"ewma_minus_median,omitempty"`
	Detail  string   `json:"detail"`
}

func median(values []float64) float64 {
	slices.Sort(values)
	n := len(values)
	if n%2 == 1 {
		return values[n/2]
	}
	return values[n/2-1]/2 + values[n/2]/2
}

func robust(samples []Sample) (float64, float64) {
	values := make([]float64, len(samples))
	for i, s := range samples {
		values[i] = s.Value
	}
	m := median(values)
	for i, v := range values {
		values[i] = math.Abs(v - m)
	}
	return m, median(values)
}

func acceptedEWMA(samples []Sample) float64 {
	var value float64
	var last time.Time
	for _, s := range samples {
		if last.IsZero() || s.At.Sub(last) > maxInterval {
			value = s.Value
		} else {
			value = 0.25*s.Value + 0.75*value
		}
		last = s.At
	}
	return value
}

func (b *Baseline) assess(g Graph, regime BaselineInput, conflicts []Conflict) ([]BaselineStatus, []Result) {
	b.Version = BaselineVersion
	b.Series = slices.DeleteFunc(b.Series, func(s Series) bool {
		return g.Window.End.Sub(s.Last) > baselineAge
	})
	series := make(map[string]*Series, len(b.Series))
	for i := range b.Series {
		series[b.Series[i].Key] = &b.Series[i]
	}
	statuses, results := []BaselineStatus{}, []Result{}
	seen := map[string]bool{}
	conflictIDs := map[string]bool{}
	for _, conflict := range conflicts {
		if _, ok := baselineMetrics[conflict.Field]; ok {
			conflictIDs[conflict.First], conflictIDs[conflict.Second] = true, true
		}
	}
	type measurementScope struct{ entity, field, scope, unit string }
	conflicting := map[measurementScope]bool{}
	if len(conflictIDs) != 0 {
		for _, o := range g.Observations {
			if conflictIDs[o.ID] {
				conflicting[measurementScope{o.Entity.key(), o.Field, o.Scope, o.Unit}] = true
			}
		}
	}
	for _, o := range g.Observations {
		spec, ok := baselineMetrics[o.Field]
		if !ok {
			continue
		}
		if len(statuses) >= MaxResults {
			break
		}
		st := BaselineStatus{Field: o.Field, Entity: o.Entity, State: "insufficient_history"}
		profile := regime.Regime
		if strings.HasPrefix(o.Field, "baseline.gpu.") && o.Field != "baseline.gpu.busy" ||
			o.Field == "baseline.cpu_frequency" || o.Field == "baseline.cpu_temperature" {
			profile += "/" + o.Scope
		}
		key := token(o.Entity.key(), o.Field, o.Source, o.Unit, regime.Boot, regime.Power, profile)
		if seen[key] {
			continue
		}
		seen[key] = true
		switch {
		case conflicting[measurementScope{o.Entity.key(), o.Field, o.Scope, o.Unit}]:
			st.State, st.Detail = "conflicting_evidence", "Comparable measurements disagree. This window is excluded from learning."
		case !usable(o) || o.Value.Number == nil || *o.Value.Number < 0 || *o.Value.Number > spec.ceiling || o.Entity.Quality != "exact":
			st.Detail = "A fresh, valid measurement with exact entity identity is required."
		case regime.Boot == "" || (regime.Power != "online" && regime.Power != "offline") || regime.Regime == "" ||
			o.Entity.Boot != "" && o.Entity.Boot != regime.Boot:
			st.State, st.Detail = "incompatible_regime", "Boot, power or sampling regime could not be verified."
		default:
			s := series[key]
			if s == nil {
				s = &Series{Key: key}
				series[key] = s
			}
			if o.Window.Start.Before(s.Last) {
				st.Samples, st.Detail = len(s.Samples), "A distinct, non-overlapping sampling window is required."
				statuses = append(statuses, st)
				continue
			}
			st = advanceBaseline(s, st, o.At, *o.Value.Number, spec)
			if st.State == "sustained_deviation" || st.State == "baseline_drift" {
				incident := s.StreakStart
				if incident.IsZero() {
					incident = s.Samples[0].At
				}
				r := newResult(g, o.Entity, "baseline-v1/"+o.Field, "anomaly", "Resource baseline deviation", BaselineVersion, incident.Format(time.RFC3339Nano))
				r.Status, r.Severity, r.Summary = "WARNING", "low", st.State
				r.Explanation = st.Detail
				r.Next = "Repeat the same observation window and inspect resource consumers."
				r.Confidence, r.Witnesses = assess([]Observation{o}, nil, nil)
				if st.State == "sustained_deviation" {
					r.Window.Start = s.StreakStart
				}
				results = append(results, r)
			}
		}
		statuses = append(statuses, st)
	}
	b.Series = make([]Series, 0, len(series))
	for _, s := range series {
		if !s.Last.IsZero() {
			b.Series = append(b.Series, *s)
		}
	}
	slices.SortFunc(b.Series, func(a, b Series) int { return cmp.Or(b.Last.Compare(a.Last), cmp.Compare(a.Key, b.Key)) })
	b.Series = b.Series[:min(maxSeries, len(b.Series))]
	return statuses, results
}

func advanceBaseline(s *Series, st BaselineStatus, at time.Time, value float64, spec metricSpec) BaselineStatus {
	s.Samples = slices.DeleteFunc(s.Samples, func(x Sample) bool { return at.Sub(x.At) > baselineAge })
	s.EWMA = acceptedEWMA(s.Samples)
	st.Samples = len(s.Samples)
	gap := at.Sub(s.Last)
	if !s.Last.IsZero() && gap < minInterval {
		st.Detail = "A distinct later sampling window is required."
		return st
	}
	if len(s.Samples) == 0 || gap > maxInterval {
		s.Streak, s.Direction, s.DriftRun, s.DriftDirection = 0, 0, 0, 0
		s.StreakStart = time.Time{}
	}
	s.Last = at
	if len(s.Samples) < warmSamples {
		st.Detail = "Eight eligible learning windows are required."
		warmValue := value < spec.warmCeiling
		if len(s.Samples) >= 2 {
			m, mad := robust(s.Samples)
			warmValue = warmValue && math.Abs(value-m) <= max(2*spec.floor, 6*mad)
		}
		if warmValue {
			s.Samples = append(s.Samples, Sample{at, value})
			s.EWMA = acceptedEWMA(s.Samples)
			st.Samples = len(s.Samples)
			if len(s.Samples) == warmSamples {
				s.Anchor, _ = robust(s.Samples)
			}
		}
		return st
	}
	m, mad := robust(s.Samples)
	trend := s.EWMA - m
	st.Median, st.MAD, st.Trend = &m, &mad, &trend
	limit := max(spec.floor, 4*1.4826*mad)
	delta := value - m
	direction := 0
	if delta > 0 {
		direction = 1
	} else if delta < 0 {
		direction = -1
	}
	if math.Abs(delta) > limit {
		if s.Direction != direction || s.Streak == 0 {
			s.Streak, s.StreakStart = 0, at
		}
		s.Streak = min(s.Streak+1, 3)
		s.Direction = direction
		s.DriftRun = 0
		st.State, st.Detail = "elevated", "The observation exceeds the robust tolerance and is excluded from learning."
		if s.Streak == 3 {
			st.State, st.Detail = "sustained_deviation", "Three distinct consecutive windows exceeded the robust tolerance in the same direction. Those samples are excluded from learning."
		}
		return st
	}
	s.Streak, s.Direction = 0, 0
	s.StreakStart = time.Time{}
	proposal := append(slices.Clone(s.Samples), Sample{at, value})
	proposal = proposal[max(0, len(proposal)-maxSamples):]
	next, _ := robust(proposal)
	st.State, st.Detail = "normal", "The observation is inside the learned tolerance."
	if math.Abs(next-s.Anchor) > spec.floor {
		driftDirection := 1
		if next < s.Anchor {
			driftDirection = -1
		}
		if s.DriftDirection != driftDirection {
			s.DriftRun = 0
		}
		s.DriftDirection = driftDirection
		s.DriftRun++
		st.State, st.Detail = "baseline_drift", "The proposed median moved beyond the learned reference. Eight consistent eligible windows are required to update it."
		if s.DriftRun < 8 {
			return st
		}
		s.Anchor, s.DriftRun = next, 0
		st.Detail = "Eight consistent eligible windows supported gradual drift. The reference has advanced."
	} else {
		s.DriftRun = 0
	}
	s.Samples = proposal
	s.EWMA = acceptedEWMA(proposal)
	st.Samples = len(proposal)
	return st
}
