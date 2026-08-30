package core

import (
	"encoding/json"
	"sort"
	"strings"
)

// FactKey names one surveyable fact about a parcel. The starter vocabulary
// (S2.19) covers existence, asset type, location, name, and labels; it grows
// in later changes.
type FactKey string

const (
	FactExistence FactKey = "existence"
	FactAssetType FactKey = "asset-type"
	FactLocation  FactKey = "location"
	FactName      FactKey = "name"
	FactLabels    FactKey = "labels"
)

// Value is a fact value in normalized form. Two values are the same fact
// value exactly when their canonical forms are equal, so cosmetic churn in a
// source never registers as change in the change-log (S2.19; groundwork for
// S2.11 normalization).
type Value interface {
	Canonical() string
}

// Existence asserts that a parcel exists (true) or was observed absent
// (false) by a covering survey.
type Existence bool

func (e Existence) Canonical() string {
	if e {
		return "true"
	}
	return "false"
}

// AssetType is the CAI asset type (e.g. compute.googleapis.com/Instance).
type AssetType string

func (t AssetType) Canonical() string { return string(t) }

// Location is a normalized region/zone/location; lowercased and trimmed so
// source casing never reads as drift.
type Location string

// NewLocation normalizes a raw location string.
func NewLocation(raw string) Location {
	return Location(strings.ToLower(strings.TrimSpace(raw)))
}

func (l Location) Canonical() string { return string(l) }

// Name is the parcel's own name as observed.
type Name string

func (n Name) Canonical() string { return string(n) }

// Labels is the observed label map. Its canonical form is key-sorted JSON, so
// map ordering never reads as change.
type Labels map[string]string

func (l Labels) Canonical() string {
	keys := make([]string, 0, len(l))
	for k := range l {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(l[k])
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.String()
}
