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
	Labels      Labels
}
