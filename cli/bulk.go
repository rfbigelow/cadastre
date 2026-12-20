package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rfbigelow/cadastre/core"
)

// batchDTO is the JSON echo of a bulk command, the same shape for a real run
// and a dry run (design D11). Arrays are never null. It is a basis of the
// future MCP projection (S2.25, G6.2): renaming a field or changing its type
// is breaking.
type batchDTO struct {
	DryRun    bool          `json:"dryRun"`
	Fact      string        `json:"fact"`
	Value     string        `json:"value"`
	Matched   []string      `json:"matched"`
	Skipped   []string      `json:"skipped"`
	Decisions []decisionDTO `json:"decisions"`
}

func identityStrings(ids []core.ParcelIdentity) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

func newBatchDTO(dryRun bool, plan core.BatchPlan, ds []core.Decision) batchDTO {
	dto := batchDTO{
		DryRun:    dryRun,
		Fact:      string(plan.Fact),
		Value:     plan.Value,
		Matched:   identityStrings(plan.Matched),
		Skipped:   identityStrings(plan.Skipped),
		Decisions: make([]decisionDTO, 0, len(ds)),
	}
	for _, d := range ds {
		dto.Decisions = append(dto.Decisions, newDecisionDTO(d))
	}
	return dto
}

// echoBatch renders the batch core recorded, or with dryRun the plan.
func (a *App) echoBatch(output string, dryRun bool, plan core.BatchPlan, ds []core.Decision) error {
	if output == "json" {
		return writeJSON(a.Out, newBatchDTO(dryRun, plan, ds))
	}
	skip := func(id core.ParcelIdentity, verb string) {
		fmt.Fprintf(a.Out, "%s %s: %s is already %s\n", verb, core.ParcelSubject(id), plan.Fact, plan.Value)
	}
	if dryRun {
		for _, id := range plan.Record {
			fmt.Fprintf(a.Out, "would record: %s %s=%s\n", core.ParcelSubject(id), plan.Fact, plan.Value)
		}
		for _, id := range plan.Skipped {
			skip(id, "would skip:")
		}
		_, err := fmt.Fprintf(a.Out, "dry run: %d would be recorded, %d skipped; nothing was recorded\n",
			len(plan.Record), len(plan.Skipped))
		return err
	}
	for _, d := range ds {
		fmt.Fprintln(a.Out, decisionLine(d))
	}
	for _, id := range plan.Skipped {
		skip(id, "skipped")
	}
	_, err := fmt.Fprintf(a.Out, "%d recorded, %d skipped\n", len(ds), len(plan.Skipped))
	return err
}

func (a *App) parcelsBulkCmd(output *string) *cobra.Command {
	bulk := &cobra.Command{
		Use:   "bulk",
		Short: "Classify many parcels in one all-or-nothing batch",
		Long: "Each command takes zero or more parcel references followed by the value, and\n" +
			"classifies those parcels together with every parcel the selection flags match.\n" +
			"All decisions are recorded, or none. Use --dry-run to preview.",
	}
	bulk.AddCommand(
		a.bulkVerbCmd(output, "assign", "<estate>", core.FactMembership,
			"Assign the selected parcels to a declared estate, or to commons"),
		a.bulkVerbCmd(output, "set-environment", "<environment>", core.FactEnvironment,
			"Set the environment of the selected parcels, overriding their estates'"),
		a.bulkVerbCmd(output, "set-title", "<title>", core.FactTitle,
			"Set the title of the selected parcels: deliberately-mine, auto-created, or orphan"),
	)
	return bulk
}

func (a *App) bulkVerbCmd(output *string, verb, valueArg string, fact core.RegisteredFact, short string) *cobra.Command {
	var assetType, location, estate string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   verb + " [<parcel>...] " + valueArg,
		Short: short,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			refs, value := args[:len(args)-1], args[len(args)-1]
			if fact == core.FactTitle {
				title, err := core.ParseTitle(value)
				if err != nil {
					return err
				}
				value = title.Canonical()
			}
			ctx := cmd.Context()
			svc, err := a.Connect(ctx)
			if err != nil {
				return err
			}
			named, err := resolveParcels(ctx, svc, refs)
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
			batch := core.ParcelBatch{
				Selection: core.ParcelSelection{Parcels: named, Filter: f},
				Fact:      fact,
				Value:     value,
			}
			if dryRun {
				plan, err := svc.PlanParcelBatch(ctx, batch)
				if err != nil {
					return err
				}
				return a.echoBatch(*output, true, plan, nil)
			}
			res, err := svc.ClassifyParcels(ctx, batch)
			if err != nil {
				return err
			}
			return a.echoBatch(*output, false, res.BatchPlan, res.Decisions)
		},
	}
	cmd.Flags().StringVar(&assetType, "asset-type", "", "filter: parcels of exactly this asset type (filters combine with AND; named parcels are added to the matches)")
	cmd.Flags().StringVar(&location, "location", "", "filter: parcels in exactly this location")
	cmd.Flags().StringVar(&estate, "estate", "", "filter: members of this estate (the commons included)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be recorded, and record nothing")
	return cmd
}
