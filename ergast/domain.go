package ergast

import (
	"context"
	"fmt"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes ergast as a kit Domain: a driver that a multi-domain
// host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/ergast-cli/ergast"
//
// exactly as a database/sql program enables a driver with `import _
// "github.com/lib/pq"`. The init below registers it; the host then dereferences
// ergast:// URIs by routing to the operations Register installs. The same
// Domain also builds the standalone ergast binary (see cli.NewApp), so the
// binary and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the ergast driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against, and
// the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "ergast",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "ergast",
			Short:  "Formula 1 results, standings, drivers and schedules.",
			Long: `ergast is a command line for Formula 1 data via the Jolpica Ergast API.

It reads race results, championship standings, driver biographies, and season
schedules over plain HTTPS with no API key required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/ergast-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// results: race results for a season/round
	kit.Handle(app, kit.OpMeta{
		Name:    "results",
		Group:   "read",
		Summary: "Get race results for a season and round",
		Args: []kit.Arg{
			{Name: "season", Help: "F1 season year (e.g. 2024)"},
			{Name: "round", Help: "race round number (e.g. 1)"},
		},
	}, handleResults)

	// standings: driver championship standings
	kit.Handle(app, kit.OpMeta{
		Name:    "standings",
		Group:   "read",
		List:    true,
		Summary: "Get driver championship standings for a season",
		Args:    []kit.Arg{{Name: "season", Help: "F1 season year (e.g. 2024)"}},
	}, handleStandings)

	// constructor-standings: constructor championship standings
	kit.Handle(app, kit.OpMeta{
		Name:    "constructor-standings",
		Group:   "read",
		List:    true,
		Summary: "Get constructor championship standings for a season",
		Args:    []kit.Arg{{Name: "season", Help: "F1 season year (e.g. 2024)"}},
	}, handleConstructorStandings)

	// drivers: list all F1 drivers
	kit.Handle(app, kit.OpMeta{
		Name:    "drivers",
		Group:   "read",
		List:    true,
		Summary: "List F1 drivers",
	}, handleDrivers)

	// schedule: race schedule for a season
	kit.Handle(app, kit.OpMeta{
		Name:    "schedule",
		Group:   "read",
		List:    true,
		Summary: "Get race schedule for a season",
		Args:    []kit.Arg{{Name: "season", Help: "F1 season year (e.g. 2024)"}},
	}, handleSchedule)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := NewClient()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.HTTP.Timeout = cfg.Timeout
	}
	return c, nil
}

// --- inputs ---

type resultsInput struct {
	Season string  `kit:"arg" help:"F1 season year (e.g. 2024)"`
	Round  int     `kit:"arg" help:"race round number (e.g. 1)"`
	Limit  int     `kit:"flag,inherit" help:"max results to show (0 = all)"`
	Client *Client `kit:"inject"`
}

type standingsInput struct {
	Season string  `kit:"arg" help:"F1 season year (e.g. 2024)"`
	Limit  int     `kit:"flag,inherit" help:"max results to show (0 = all)"`
	Client *Client `kit:"inject"`
}

type constructorStandingsInput struct {
	Season string  `kit:"arg" help:"F1 season year (e.g. 2024)"`
	Limit  int     `kit:"flag,inherit" help:"max results to show (0 = all)"`
	Client *Client `kit:"inject"`
}

type driversInput struct {
	Limit  int     `kit:"flag,inherit" help:"max drivers to return"`
	Client *Client `kit:"inject"`
}

type scheduleInput struct {
	Season string  `kit:"arg" help:"F1 season year (e.g. 2024)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func handleResults(ctx context.Context, in resultsInput, emit func(*RaceResult) error) error {
	results, err := in.Client.Results(ctx, in.Season, in.Round)
	if err != nil {
		return mapErr(err)
	}
	limit := in.Limit
	for i, r := range results {
		if limit > 0 && i >= limit {
			break
		}
		if err := emit(r); err != nil {
			return err
		}
	}
	return nil
}

func handleStandings(ctx context.Context, in standingsInput, emit func(*DriverStanding) error) error {
	standings, err := in.Client.Standings(ctx, in.Season)
	if err != nil {
		return mapErr(err)
	}
	limit := in.Limit
	for i, s := range standings {
		if limit > 0 && i >= limit {
			break
		}
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

func handleConstructorStandings(ctx context.Context, in constructorStandingsInput, emit func(*ConstructorStanding) error) error {
	standings, err := in.Client.ConstructorStandings(ctx, in.Season)
	if err != nil {
		return mapErr(err)
	}
	limit := in.Limit
	for i, s := range standings {
		if limit > 0 && i >= limit {
			break
		}
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

func handleDrivers(ctx context.Context, in driversInput, emit func(*Driver) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 30
	}
	drivers, err := in.Client.Drivers(ctx, limit, 0)
	if err != nil {
		return mapErr(err)
	}
	for _, d := range drivers {
		if err := emit(d); err != nil {
			return err
		}
	}
	return nil
}

func handleSchedule(ctx context.Context, in scheduleInput, emit func(*Race) error) error {
	races, err := in.Client.Schedule(ctx, in.Season)
	if err != nil {
		return mapErr(err)
	}
	for _, r := range races {
		if err := emit(r); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver: the URI-native string functions, pure and network-free ---

// Classify turns any accepted input into the canonical (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("unrecognized ergast reference: %q", input)
	}
	return "schedule", input, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "schedule":
		return fmt.Sprintf("%s/%s/races.json", BaseURL, id), nil
	case "standings":
		return fmt.Sprintf("%s/%s/driverStandings.json", BaseURL, id), nil
	case "results":
		return fmt.Sprintf("%s/%s/results/1.json", BaseURL, id), nil
	default:
		return "", errs.Usage("ergast has no resource type %q", uriType)
	}
}

// mapErr converts a library error into the kit error kind that carries the right
// exit code.
func mapErr(err error) error {
	return err
}

