package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/rfbigelow/cadastre/core"
)

// Minimum lengths of the abbreviations the owner may type.
const (
	minHandlePrefix      = 4
	minFingerprintPrefix = 8
)

// Reference resolution failures. Each is rejected before any core command
// runs, so none can leave a decision behind.
var (
	ErrNoMatch     = errors.New("no match")
	ErrAmbiguous   = errors.New("ambiguous reference")
	ErrRefTooShort = errors.New("reference too short")
)

// AmbiguousError reports a reference that several things match, listing them.
type AmbiguousError struct {
	Ref        string
	Candidates []string
}

func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("%q is ambiguous; it matches:\n  %s", e.Ref, strings.Join(e.Candidates, "\n  "))
}

func (e *AmbiguousError) Unwrap() error { return ErrAmbiguous }

// resolveParcel names an existing parcel by its full identity or by a suffix
// of it made of whole path segments (cli spec "Parcels are named by identity
// or unique suffix").
func resolveParcel(ctx context.Context, svc *core.Service, ref string) (core.ParcelIdentity, error) {
	parcels, err := svc.ListParcels(ctx)
	if err != nil {
		return core.ParcelIdentity{}, err
	}
	return matchParcel(parcels, ref)
}

// resolveParcels resolves several references against one listing, with the
// rule resolveParcel applies to one. It fails on the first reference that
// matches nothing or is ambiguous, in argument order, and returns each
// parcel once, in argument order of first mention.
func resolveParcels(ctx context.Context, svc *core.Service, refs []string) ([]core.ParcelIdentity, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	parcels, err := svc.ListParcels(ctx)
	if err != nil {
		return nil, err
	}
	var out []core.ParcelIdentity
	seen := make(map[core.ParcelIdentity]bool)
	for _, ref := range refs {
		id, err := matchParcel(parcels, ref)
		if err != nil {
			return nil, err
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

// matchParcel is the one per-reference rule: a full identity, else a unique
// whole-segment suffix.
func matchParcel(parcels []core.Parcel, ref string) (core.ParcelIdentity, error) {
	if ref == "" {
		return core.ParcelIdentity{}, fmt.Errorf("empty parcel reference: %w", ErrNoMatch)
	}
	var matches []core.ParcelIdentity
	for _, p := range parcels {
		id := p.Identity.String()
		if id == ref {
			return p.Identity, nil
		}
		if strings.HasSuffix(id, "/"+ref) {
			matches = append(matches, p.Identity)
		}
	}
	switch len(matches) {
	case 0:
		return core.ParcelIdentity{}, fmt.Errorf("no parcel matches %q: %w", ref, ErrNoMatch)
	case 1:
		return matches[0], nil
	}
	amb := &AmbiguousError{Ref: ref}
	for _, m := range matches {
		amb.Candidates = append(amb.Candidates, m.String())
	}
	return core.ParcelIdentity{}, amb
}

// resolveFinding names a current finding, resolved ones included, by its
// handle or a prefix of it at least minHandlePrefix characters long (cli spec
// "Findings are named by a handle prefix").
func resolveFinding(ctx context.Context, svc *core.Service, ref string) (core.Finding, error) {
	ref = strings.ToLower(ref)
	if len(ref) < minHandlePrefix {
		return core.Finding{}, fmt.Errorf("finding reference %q: a handle prefix needs at least %d characters: %w",
			ref, minHandlePrefix, ErrRefTooShort)
	}
	findings, err := svc.Findings(ctx, core.FindingFilter{IncludeResolved: true})
	if err != nil {
		return core.Finding{}, err
	}
	var matches []core.Finding
	for _, f := range findings {
		if strings.HasPrefix(f.ID.Handle(), ref) {
			matches = append(matches, f)
		}
	}
	switch len(matches) {
	case 0:
		return core.Finding{}, fmt.Errorf("no current finding matches %q: %w", ref, ErrNoMatch)
	case 1:
		return matches[0], nil
	}
	// Show each handle at the shortest length (at least 8) that tells the
	// candidates apart.
	n := 8
	for i := range matches {
		for j := i + 1; j < len(matches); j++ {
			a, b := matches[i].ID.Handle(), matches[j].ID.Handle()
			for k := 0; k < len(a) && a[k] == b[k]; k++ {
				if k+2 > n {
					n = k + 2
				}
			}
		}
	}
	amb := &AmbiguousError{Ref: ref}
	for _, m := range matches {
		amb.Candidates = append(amb.Candidates,
			fmt.Sprintf("%s  %s  %s", m.ID.Handle()[:n], m.ID.Subject, m.ID.Fact))
	}
	return core.Finding{}, amb
}
