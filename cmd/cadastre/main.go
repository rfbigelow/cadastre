// Command cadastre is the single binary and composition root (S2.30): the
// only place concrete adapters are wired into core, dispatching to sync or
// CLI query mode.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rfbigelow/cadastre/cli"
	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/postgres"
	"github.com/rfbigelow/cadastre/surveyor/cai"
)

func main() {
	var dsn string
	var scopes []string

	app := &cli.App{
		Out: os.Stdout,
		Now: time.Now,
		Connect: func(ctx context.Context) (*core.Service, error) {
			d := dsn
			if d == "" {
				d = os.Getenv("CADASTRE_DATABASE_URL")
			}
			if d == "" {
				return nil, errors.New("database URL required: --db or CADASTRE_DATABASE_URL")
			}
			st, err := postgres.Open(ctx, d)
			if err != nil {
				return nil, err
			}
			// No decision log is persisted yet (design D9): NoDecisions keeps
			// the binary read-only over decisions until the Postgres log lands.
			return core.NewService(st, core.NoDecisions{}, rules.Starter(), core.StarterSuppliers(core.SourceCAI)), nil
		},
		Surveyors: func(ctx context.Context) ([]core.Surveyor, error) {
			sc := scopes
			if len(sc) == 0 {
				if env := os.Getenv("CADASTRE_SCOPES"); env != "" {
					sc = strings.Split(env, ",")
				}
			}
			if len(sc) == 0 {
				return nil, errors.New("at least one CAI scope required: --scope or CADASTRE_SCOPES (e.g. projects/my-project)")
			}
			s, err := cai.New(ctx, sc)
			if err != nil {
				return nil, err
			}
			return []core.Surveyor{s}, nil
		},
	}

	root := app.Root()
	root.PersistentFlags().StringVar(&dsn, "db", "", "Postgres URL (or CADASTRE_DATABASE_URL)")
	root.PersistentFlags().StringSliceVar(&scopes, "scope", nil, "CAI parent scope, repeatable (or CADASTRE_SCOPES, comma-separated)")

	if err := root.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "cadastre:", err)
		os.Exit(1)
	}
}
