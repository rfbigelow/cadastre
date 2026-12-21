package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/rfbigelow/cadastre/core"
)

type parcelDTO struct {
	Identity  string `json:"identity"`
	Name      string `json:"name,omitempty"`
	AssetType string `json:"assetType,omitempty"`
	Location  string `json:"location,omitempty"`
	Estate    string `json:"estate"`
	Title     string `json:"title"`
	// Environment is the effective environment (own, else the estate's);
	// empty when unset, rendered "-" in the text listing.
	Environment string            `json:"environment"`
	Labels      map[string]string `json:"labels,omitempty"`
}

func (a *App) parcelsCmd(output *string) *cobra.Command {
	parcels := &cobra.Command{Use: "parcels", Short: "Work with parcels"}
	parcels.AddCommand(
		a.parcelsListCmd(output),
		a.parcelsAssignCmd(output),
		a.parcelsSetEnvironmentCmd(output),
		a.parcelsSetTitleCmd(output),
		a.parcelsBulkCmd(output),
	)
	return parcels
}

// dash renders an empty text cell.
func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (a *App) parcelsListCmd(output *string) *cobra.Command {
	var estate, assetType, location string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the estate's parcels",
		RunE: func(cmd *cobra.Command, _ []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			f := core.ParcelFilter{
				AssetType: core.AssetType(strings.TrimSpace(assetType)),
				Location:  core.NewLocation(location),
			}
			if cmd.Flags().Changed("estate") {
				e := core.NewEstateName(estate)
				f.Estate = &e
			}
			// Parcels rejects an undeclared estate.
			parcels, err := svc.Parcels(cmd.Context(), f)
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
			fmt.Fprintln(w, "NAME\tTYPE\tLOCATION\tESTATE\tENVIRONMENT\tTITLE\tIDENTITY")
			for _, d := range dtos {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
					d.Name, d.AssetType, d.Location, d.Estate, dash(d.Environment), d.Title, d.Identity)
			}
			return w.Flush()
		},
	}
	cmd.Flags().StringVar(&estate, "estate", "", "only the members of this estate (the commons included)")
	cmd.Flags().StringVar(&assetType, "asset-type", "", "only parcels of exactly this asset type")
	cmd.Flags().StringVar(&location, "location", "", "only parcels in exactly this location")
	return cmd
}

func (a *App) parcelsAssignCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "assign <parcel> <estate>",
		Short: "Assign a parcel to a declared estate, or to commons to remove it from its estate",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			id, err := resolveParcel(cmd.Context(), svc, args[0])
			if err != nil {
				return err
			}
			d, err := svc.AssignParcel(cmd.Context(), id, core.EstateName(args[1]))
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
}

func (a *App) parcelsSetEnvironmentCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "set-environment <parcel> <environment>",
		Short: "Set a parcel's environment, overriding its estate's",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			id, err := resolveParcel(cmd.Context(), svc, args[0])
			if err != nil {
				return err
			}
			d, err := svc.SetEnvironment(cmd.Context(), core.ParcelSubject(id), core.Environment(args[1]))
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
}

func (a *App) parcelsSetTitleCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "set-title <parcel> <title>",
		Short: "Set a parcel's title: deliberately-mine, auto-created, or orphan",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			title, err := core.ParseTitle(args[1])
			if err != nil {
				return err
			}
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			id, err := resolveParcel(cmd.Context(), svc, args[0])
			if err != nil {
				return err
			}
			d, err := svc.SetTitle(cmd.Context(), core.ParcelSubject(id), title)
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
}
