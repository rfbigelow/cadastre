package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/rfbigelow/cadastre/core"
)

// estateDTO is an estate's spec and status; estates list and show share it.
type estateDTO struct {
	Name         string   `json:"name"`
	Environment  string   `json:"environment"`
	Title        string   `json:"title"`
	Members      []string `json:"members"`
	OpenFindings int      `json:"openFindings"`
}

func newEstateDTO(v core.EstateView) estateDTO {
	members := make([]string, 0, len(v.Status.Members))
	for _, m := range v.Status.Members {
		members = append(members, m.String())
	}
	return estateDTO{
		Name:         string(v.Name),
		Environment:  string(v.Spec.Environment),
		Title:        string(v.Spec.Title),
		Members:      members,
		OpenFindings: v.Status.OpenFindings,
	}
}

func (a *App) estatesCmd(output *string) *cobra.Command {
	estates := &cobra.Command{Use: "estates", Short: "Work with estates"}
	estates.AddCommand(
		a.estatesListCmd(output),
		a.estatesShowCmd(output),
		a.estatesDeclareCmd(output),
		a.estatesSetEnvironmentCmd(output),
		a.estatesSetTitleCmd(output),
	)
	return estates
}

func (a *App) estatesListCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the commons and every declared estate",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			views, err := svc.Estates(cmd.Context())
			if err != nil {
				return err
			}
			dtos := make([]estateDTO, 0, len(views))
			for _, v := range views {
				dtos = append(dtos, newEstateDTO(v))
			}
			if *output == "json" {
				return writeJSON(a.Out, dtos)
			}
			w := tabwriter.NewWriter(a.Out, 2, 4, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tENVIRONMENT\tTITLE\tMEMBERS\tFINDINGS")
			for _, d := range dtos {
				fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\n",
					d.Name, dash(d.Environment), dash(d.Title), len(d.Members), d.OpenFindings)
			}
			return w.Flush()
		},
	}
}

func (a *App) estatesShowCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "show <estate>",
		Short: "Show an estate's spec, status, and member parcels",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			v, err := svc.Estate(cmd.Context(), core.EstateName(args[0]))
			if err != nil {
				return err
			}
			d := newEstateDTO(v)
			if *output == "json" {
				return writeJSON(a.Out, d)
			}
			fmt.Fprintf(a.Out, "name: %s\nenvironment: %s\ntitle: %s\nfindings: %d\nmembers: %d\n",
				d.Name, dash(d.Environment), dash(d.Title), d.OpenFindings, len(d.Members))
			for _, m := range d.Members {
				fmt.Fprintf(a.Out, "  %s\n", m)
			}
			return nil
		},
	}
}

func (a *App) estatesDeclareCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "declare <estate>",
		Short: "Declare an estate",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			d, err := svc.DeclareEstate(cmd.Context(), core.EstateName(args[0]))
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
}

func (a *App) estatesSetEnvironmentCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "set-environment <estate> <environment>",
		Short: "Set a declared estate's environment",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			d, err := svc.SetEnvironment(cmd.Context(),
				core.EstateSubject(core.NewEstateName(args[0])), core.Environment(args[1]))
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
}

func (a *App) estatesSetTitleCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "set-title <estate> <title>",
		Short: "Set a declared estate's title: deliberately-mine, auto-created, or orphan",
		Long: "Set a declared estate's title: deliberately-mine, auto-created, or orphan.\n\n" +
			"Parcels in the estate that have no title of their own take this one.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			title, err := core.ParseTitle(args[1])
			if err != nil {
				return err
			}
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			d, err := svc.SetTitle(cmd.Context(), core.EstateSubject(core.NewEstateName(args[0])), title)
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
}
