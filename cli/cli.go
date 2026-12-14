// Package cli is the command-line presentation (S3.1): one-shot, stateless
// commands over the core query/command API. It renders text for humans and
// JSON for scripting, and never touches the database or GCP directly.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/rfbigelow/cadastre/core"
)

// App wires the CLI to its collaborators. Connect and Surveyors are lazy:
// query commands connect to the store but never build surveyors, so queries
// need no GCP credentials (cli spec: "Queries never survey").
type App struct {
	Connect   func(ctx context.Context) (*core.Service, error)
	Surveyors func(ctx context.Context) ([]core.Surveyor, error)
	Out       io.Writer
	Now       func() time.Time
}

// Root builds the cadastre command tree.
func (a *App) Root() *cobra.Command {
	var output string
	root := &cobra.Command{
		Use:           "cadastre",
		Short:         "An opinionated register of your GCP estate",
		SilenceUsage:  true,
		SilenceErrors: false,
	}
	root.PersistentFlags().StringVarP(&output, "output", "o", "text", "output format: text or json")

	root.AddCommand(a.syncCmd(&output))
	parcels := &cobra.Command{Use: "parcels", Short: "Work with parcels"}
	parcels.AddCommand(a.parcelsListCmd(&output))
	root.AddCommand(parcels)
	root.AddCommand(a.freshnessCmd(&output))
	return root
}

// ErrTotalFailure marks a sync in which no scope could be covered.
var ErrTotalFailure = errors.New("survey failed: no scope could be covered")

func (a *App) syncCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Survey the estate and ingest the observations",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			svc, err := a.Connect(ctx)
			if err != nil {
				return err
			}
			surveyors, err := a.Surveyors(ctx)
			if err != nil {
				return err
			}
			s, err := svc.RunSurvey(ctx, a.Now().UTC(), surveyors...)
			if err != nil {
				return err
			}
			return a.renderSyncOutcome(*output, s)
		},
	}
}

// renderSyncOutcome reports complete / partial / failed (runtime spec):
// partial coverage is honest data and exits zero with a warning; a survey in
// which nothing was covered is a failure the scheduler must see.
func (a *App) renderSyncOutcome(output string, s *core.Survey) error {
	covered := s.CoveredScopes()
	failed := s.FailedScopes()
	outcome := "complete"
	switch {
	case len(covered) == 0:
		outcome = "failed"
	case len(failed) > 0:
		outcome = "partial"
	}
	if output == "json" {
		if err := writeJSON(a.Out, map[string]any{
			"outcome":      outcome,
			"surveyedAt":   s.StartedAt().Format(time.RFC3339),
			"observations": len(s.Observations()),
			"failedScopes": scopeDTOs(failed),
		}); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(a.Out, "survey %s: %d observations at %s\n",
			outcome, len(s.Observations()), s.StartedAt().Format(time.RFC3339))
		for _, sc := range failed {
			fmt.Fprintf(a.Out, "WARNING: scope not covered: %s %s\n", sc.Source, sc.Name)
		}
	}
	if outcome == "failed" {
		return ErrTotalFailure
	}
	return nil
}

type parcelDTO struct {
	Identity  string `json:"identity"`
	Name      string `json:"name,omitempty"`
	AssetType string `json:"assetType,omitempty"`
	Location  string `json:"location,omitempty"`
	Estate    string `json:"estate"`
	Title     string `json:"title"`
	// Environment is the effective environment (own, else the estate's);
	// empty when unset. JSON only: the text columns are unchanged.
	Environment string            `json:"environment"`
	Labels      map[string]string `json:"labels,omitempty"`
}

func (a *App) parcelsListCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the estate's parcels",
		RunE: func(cmd *cobra.Command, _ []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			parcels, err := svc.ListParcels(cmd.Context())
			if err != nil {
				return err
			}
			dtos := make([]parcelDTO, 0, len(parcels))
			for _, p := range parcels {
				dtos = append(dtos, parcelDTO{
					Identity:    p.Identity.String(),
					Name:        string(p.Name),
					AssetType:   string(p.AssetType),
					Location:    string(p.Location),
					Estate:      string(p.Estate),
					Title:       string(p.Title),
					Environment: string(p.Environment),
					Labels:      p.Labels,
				})
			}
			if *output == "json" {
				return writeJSON(a.Out, dtos)
			}
			w := tabwriter.NewWriter(a.Out, 2, 4, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tTYPE\tLOCATION\tESTATE\tTITLE\tIDENTITY")
			for _, d := range dtos {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
					d.Name, d.AssetType, d.Location, d.Estate, d.Title, d.Identity)
			}
			return w.Flush()
		},
	}
}

type scopeDTO struct {
	Source string `json:"source"`
	Name   string `json:"name"`
}

func scopeDTOs(scopes []core.Scope) []scopeDTO {
	out := make([]scopeDTO, 0, len(scopes))
	for _, s := range scopes {
		out = append(out, scopeDTO{Source: string(s.Source), Name: s.Name})
	}
	return out
}

func (a *App) freshnessCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "freshness",
		Short: "Show when the estate was last surveyed and what was covered",
		RunE: func(cmd *cobra.Command, _ []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			fr, err := svc.Freshness(cmd.Context())
			if err != nil {
				return err
			}
			if *output == "json" {
				dto := map[string]any{"surveyed": fr.Surveyed}
				if fr.Surveyed {
					dto["lastSurveyAt"] = fr.LastSurveyAt.Format(time.RFC3339)
					dto["complete"] = fr.Complete
					dto["failedScopes"] = scopeDTOs(fr.FailedScopes)
				}
				return writeJSON(a.Out, dto)
			}
			if !fr.Surveyed {
				fmt.Fprintln(a.Out, "The estate has never been surveyed.")
				return nil
			}
			state := "complete"
			if !fr.Complete {
				state = "PARTIAL"
			}
			fmt.Fprintf(a.Out, "Last survey: %s (%s)\n", fr.LastSurveyAt.Format(time.RFC3339), state)
			for _, sc := range fr.FailedScopes {
				fmt.Fprintf(a.Out, "WARNING: not covered: %s %s\n", sc.Source, sc.Name)
			}
			return nil
		},
	}
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
