package core

// EstateName names an estate. Until estate declaration arrives in a later
// change, the commons is the only estate (S2.1, E6.2).
type EstateName string

// Commons is the default estate holding every parcel not yet adjudicated to
// a specific estate. It preserves the partition: no parcel is estate-less.
const Commons EstateName = "commons"

// Title is the provenance/intentionality of a parcel. Until adjudication
// arrives, every observed parcel is an orphan.
type Title string

// TitleOrphan marks a parcel observed in the estate but not yet claimed.
const TitleOrphan Title = "orphan"

// Parcel is a GCP resource as a domain entity: stable identity, membership
// in exactly one estate, and its currently valid observed facts (S2.1).
type Parcel struct {
	Identity  ParcelIdentity
	Estate    EstateName
	Title     Title
	AssetType AssetType
	Location  Location
	Name      Name
	Labels    Labels
}
