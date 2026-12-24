package core

import (
	"fmt"
	"strings"
)

// ParcelIdentity is the stable identity of a parcel: the full CAI asset name
// (e.g. //compute.googleapis.com/projects/p/zones/z/instances/i). It is
// canonical as issued by CAI and survives across surveys (S2.1).
type ParcelIdentity struct {
	name string
}

// NewParcelIdentity validates and wraps a CAI full resource name.
func NewParcelIdentity(name string) (ParcelIdentity, error) {
	if !strings.HasPrefix(name, "//") || len(name) < 3 {
		return ParcelIdentity{}, fmt.Errorf("parcel identity %q is not a full resource name", name)
	}
	return ParcelIdentity{name: name}, nil
}

func (id ParcelIdentity) String() string { return id.name }

// Canonical lets an identity be a fact's value, as in FactPartOf.
func (id ParcelIdentity) Canonical() string { return id.name }

// IsZero reports whether the identity is the zero value (no parcel).
func (id ParcelIdentity) IsZero() bool { return id.name == "" }
