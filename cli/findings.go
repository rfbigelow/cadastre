package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/rfbigelow/cadastre/core"
)

type evidenceDTO struct {
	Subject subjectDTO `json:"subject"`
	Fact    string     `json:"fact"`
	State   string     `json:"state"`
	Value   string     `json:"value"`
}

// findingDTO is a finding. Evidence is filled only by `findings show`; in
// listings it is the empty array.
type findingDTO struct {
	Handle        string        `json:"handle"`
	Subject       subjectDTO    `json:"subject"`
	Fact          string        `json:"fact"`
	Drift         string        `json:"drift"`
	State         string        `json:"state"`
	RegisterClaim string        `json:"registerClaim"`
	ObservedClaim string        `json:"observedClaim"`
	Fingerprint   string        `json:"fingerprint"`
	Decision      *decisionDTO  `json:"decision"`
	Evidence      []evidenceDTO `json:"evidence"`
}

func newFindingDTO(f core.Finding) findingDTO {
	dto := findingDTO{
		Handle:        f.ID.Handle(),
		Subject:       newSubjectDTO(f.ID.Subject),
		Fact:          f.ID.Fact.String(),
		Drift:         string(f.ID.Drift),
		State:         string(f.State),
		RegisterClaim: f.RegisterClaim,
		ObservedClaim: f.ObservedClaim,
		Fingerprint:   string(f.Fingerprint),
		Evidence:      []evidenceDTO{},
	}
	if f.Decision != nil {
		d := newDecisionDTO(*f.Decision)
		dto.Decision = &d
	}
	return dto
}

func (a *App) findingsCmd(output *string) *cobra.Command {
	findings := &cobra.Command{Use: "findings", Short: "Work with findings"}
	findings.AddCommand(
		a.findingsListCmd(output),
		a.findingsShowCmd(output),
		a.findingsAdjudicateCmd(output),
	)
	return findings
}

// subjectText is the subject as the text listing shows it: a parcel's full
// identity or an estate's name.
func subjectText(s core.Subject) string {
	if s.IsEstate() {
		return string(s.Estate())
	}
	return s.Parcel().String()
}

// stateText is a finding's state, with the outcome that resolved it.
func stateText(f core.Finding) string {
	if f.State == core.StateResolved {
		return string(f.State) + "/" + string(f.Outcome())
	}
	return string(f.State)
}

func (a *App) findingsListCmd(output *string) *cobra.Command {
	var estate, parcel, rule, drift, state string
	var all bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the findings that need attention",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			flags := cmd.Flags()
			var filter core.FindingFilter
			filter.IncludeResolved = all
			switch core.DriftType(drift) {
			case "", core.DriftConformance, core.DriftClassification:
				filter.Drift = core.DriftType(drift)
			default:
				return fmt.Errorf("unknown drift type %q: use %s or %s", drift, core.DriftConformance, core.DriftClassification)
			}
			switch core.FindingState(state) {
			case "", core.StateOpen, core.StateReopened, core.StateResolved:
				filter.State = core.FindingState(state)
			default:
				return fmt.Errorf("unknown state %q: use %s, %s, or %s", state, core.StateOpen, core.StateReopened, core.StateResolved)
			}
			svc, err := a.Connect(ctx)
			if err != nil {
				return err
			}
			if flags.Changed("estate") {
				name := core.NewEstateName(estate)
				if _, err := svc.Estate(ctx, name); err != nil {
					return err
				}
				filter.Estate = &name
			}
			if flags.Changed("parcel") {
				id, err := resolveParcel(ctx, svc, parcel)
				if err != nil {
					return err
				}
				s := core.ParcelSubject(id)
				filter.Subject = &s
			}
			if flags.Changed("rule") {
				ref := core.RuleRef(rule)
				filter.Fact = &ref
			}
			fs, err := svc.Findings(ctx, filter)
			if err != nil {
				return err
			}
			if *output == "json" {
				dtos := make([]findingDTO, 0, len(fs))
				for _, f := range fs {
					dtos = append(dtos, newFindingDTO(f))
				}
				return writeJSON(a.Out, dtos)
			}
			w := tabwriter.NewWriter(a.Out, 2, 4, 2, ' ', 0)
			fmt.Fprintln(w, "HANDLE\tFINGERPRINT\tSTATE\tDRIFT\tFACT\tREGISTER\tOBSERVED\tSUBJECT")
			for _, f := range fs {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
					short(f.ID.Handle()), short(string(f.Fingerprint)), stateText(f), f.ID.Drift,
					f.ID.Fact, dash(f.RegisterClaim), dash(f.ObservedClaim), subjectText(f.ID.Subject))
			}
			return w.Flush()
		},
	}
	cmd.Flags().StringVar(&estate, "estate", "", "only findings on this estate or its members")
	cmd.Flags().StringVar(&parcel, "parcel", "", "only findings on this parcel (identity or segment suffix)")
	cmd.Flags().StringVar(&rule, "rule", "", "only findings of this conformance rule")
	cmd.Flags().StringVar(&drift, "drift", "", "only this drift type: conformance or classification")
	cmd.Flags().StringVar(&state, "state", "", "only this state: open, reopened, or resolved")
	cmd.Flags().BoolVar(&all, "all", false, "include resolved findings")
	return cmd
}

func (a *App) findingsShowCmd(output *string) *cobra.Command {
	return &cobra.Command{
		Use:   "show <finding>",
		Short: "Show a finding with its evidence and decision",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := a.Connect(cmd.Context())
			if err != nil {
				return err
			}
			f, err := resolveFinding(cmd.Context(), svc, args[0])
			if err != nil {
				return err
			}
			dto := newFindingDTO(f)
			for _, e := range f.Evidence {
				dto.Evidence = append(dto.Evidence, evidenceDTO{
					Subject: newSubjectDTO(e.Subject), Fact: e.Fact, State: string(e.State), Value: e.Value,
				})
			}
			if *output == "json" {
				return writeJSON(a.Out, dto)
			}
			fmt.Fprintf(a.Out, "handle: %s\nsubject: %s\nfact: %s\ndrift: %s\nstate: %s\n",
				dto.Handle, f.ID.Subject, dto.Fact, dto.Drift, dto.State)
			fmt.Fprintf(a.Out, "register: %s\nobserved: %s\nfingerprint: %s\n",
				dash(dto.RegisterClaim), dash(dto.ObservedClaim), dto.Fingerprint)
			fmt.Fprintln(a.Out, "evidence:")
			for _, e := range f.Evidence {
				fmt.Fprintf(a.Out, "  %s %s %s %s\n", e.Subject, e.Fact, e.State, dash(e.Value))
			}
			if d := dto.Decision; d != nil {
				fmt.Fprintf(a.Out, "decision: %d\noutcome: %s\ndecided: %s\n", d.Seq, d.Outcome, d.DecidedAt)
				if d.Reason != "" {
					fmt.Fprintf(a.Out, "reason: %s\n", d.Reason)
				}
				if d.Expiry != "" {
					fmt.Fprintf(a.Out, "expires: %s\n", d.Expiry)
				}
				fmt.Fprintf(a.Out, "decision fingerprint: %s\n", d.Fingerprint)
			}
			return nil
		},
	}
}

// parseExpiry reads --expires: an RFC 3339 timestamp, or a YYYY-MM-DD date
// meaning the end of that day in UTC, stored as 00:00:00Z on the next day so
// that the waiver holds through the whole named day (design D8).
func parseExpiry(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.AddDate(0, 0, 1).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid --expires %q: use an RFC 3339 timestamp (2027-01-31T12:00:00Z) or a YYYY-MM-DD date", s)
}

func (a *App) findingsAdjudicateCmd(output *string) *cobra.Command {
	var fingerprint, reason, expires string
	cmd := &cobra.Command{
		Use:   "adjudicate <finding> <outcome>",
		Short: "Adjudicate a finding: accept-reality, accept-model, or waive",
		Long: `Record the owner's outcome for a finding. The decision is bound to the
fingerprint of the evidence the owner saw: pass it with --fingerprint, in full
or as a prefix of at least eight characters. A waiver requires --reason and
may carry --expires, an RFC 3339 timestamp or a YYYY-MM-DD date (the end of
that day in UTC).`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			outcome := core.Outcome(args[1])
			if !outcome.Valid() {
				return fmt.Errorf("unknown outcome %q: use %s, %s, or %s", args[1],
					core.OutcomeAcceptReality, core.OutcomeAcceptModel, core.OutcomeWaive)
			}
			fingerprint = strings.ToLower(fingerprint)
			if len(fingerprint) < minFingerprintPrefix {
				return fmt.Errorf("--fingerprint is required: the fingerprint the finding showed, at least %d characters",
					minFingerprintPrefix)
			}
			var expiry time.Time
			if cmd.Flags().Changed("expires") {
				t, err := parseExpiry(expires)
				if err != nil {
					return err
				}
				expiry = t
			}
			svc, err := a.Connect(ctx)
			if err != nil {
				return err
			}
			f, err := resolveFinding(ctx, svc, args[0])
			if err != nil {
				return err
			}
			// Bind the decision to the full fingerprint the owner's prefix
			// names. A prefix that does not match is passed through as given,
			// and core rejects it as stale; the CLI never supplies a
			// fingerprint the owner did not.
			fp := core.Fingerprint(fingerprint)
			if strings.HasPrefix(string(f.Fingerprint), fingerprint) {
				fp = f.Fingerprint
			}
			d, err := svc.Adjudicate(ctx, core.Adjudication{
				Finding: f.ID, Fingerprint: fp, Outcome: outcome, Reason: reason, Expiry: expiry,
			})
			if err != nil {
				return err
			}
			return a.echoDecision(*output, d)
		},
	}
	cmd.Flags().StringVar(&fingerprint, "fingerprint", "", "the fingerprint the finding showed (full, or a prefix of at least 8 characters)")
	cmd.Flags().StringVar(&reason, "reason", "", "why (required for waive)")
	cmd.Flags().StringVar(&expires, "expires", "", "waiver expiry: RFC 3339 timestamp or YYYY-MM-DD (end of that day, UTC)")
	return cmd
}
