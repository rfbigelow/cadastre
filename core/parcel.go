package core

// Parcel is a GCP resource as a domain entity: stable identity, membership
// in exactly one estate as the register determines (the commons by default),
// its title and effective environment, and its currently valid observed
// facts (S2.1, S2.2).
type Parcel struct {
	Identity    ParcelIdentity
	Estate      EstateName
	Title       Title
	Environment Environment
	AssetType   AssetType
	Location    Location
	Name        Name
	DisplayName DisplayName // "" when not observed
	KeyType     KeyType     // "" when not observed
	Labels      Labels
}

// ParcelFilter narrows the parcel query (S2.14). Criteria combine
// conjunctively. Asset type and location match the observed value exactly.
// Estate is a pointer so that "no filter" and "the commons" stay distinct.
type ParcelFilter struct {
	AssetType AssetType   // "" does not filter
	Location  Location    // "" does not filter
	Estate    *EstateName // nil does not filter; the commons is a valid value
}

// IsZero reports whether the filter has no criterion.
func (f ParcelFilter) IsZero() bool {
	return f.AssetType == "" && f.Location == "" && f.Estate == nil
}

// Matches reports whether the parcel satisfies every criterion. It is pure:
// the estate is compared as given, so callers normalize it first.
func (f ParcelFilter) Matches(p Parcel) bool {
	switch {
	case f.AssetType != "" && p.AssetType != f.AssetType:
		return false
	case f.Location != "" && p.Location != f.Location:
		return false
	case f.Estate != nil && p.Estate != *f.Estate:
		return false
	}
	return true
}
