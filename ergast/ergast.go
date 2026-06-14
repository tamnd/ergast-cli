// Package ergast is the library behind the ergast command line:
// the HTTP client, request shaping, and the typed data models for the
// Jolpica Ergast Formula 1 API.
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries the
// transient failures (429 and 5xx) that any public API throws under load.
package ergast

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to the Jolpica API. A real, honest
// User-Agent is both polite and the thing most likely to keep you unblocked.
const DefaultUserAgent = "ergast-cli/0.1.0 (github.com/tamnd/ergast-cli)"

// Host is the API host this client talks to.
const Host = "api.jolpi.ca"

// BaseURL is the root every request is built from.
const BaseURL = "https://api.jolpi.ca/ergast/f1"

// Config holds client configuration.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the Jolpica Ergast F1 API over HTTP.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	BaseURL   string
	// Rate is the minimum gap between requests. Zero means no pacing.
	Rate    time.Duration
	Retries int

	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client with sensible defaults.
func NewClient() *Client {
	cfg := DefaultConfig()
	return &Client{
		HTTP:      &http.Client{Timeout: cfg.Timeout},
		UserAgent: cfg.UserAgent,
		BaseURL:   cfg.BaseURL,
		Rate:      cfg.Rate,
		Retries:   cfg.Retries,
	}
}

// NewClientFromConfig builds a Client from a Config.
func NewClientFromConfig(cfg Config) *Client {
	c := NewClient()
	if cfg.BaseURL != "" {
		c.BaseURL = cfg.BaseURL
	}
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
	return c
}

// Get fetches url and returns the response body. It paces and retries according
// to the client's settings. The caller owns nothing extra; the body is read
// fully and closed here.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace blocks until at least Rate has passed since the previous request.
func (c *Client) pace() {
	if c.Rate <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if wait := c.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// --- Data models ---

// RaceResult is one driver's result in a race.
type RaceResult struct {
	Season      string `json:"season"`
	Round       int    `json:"round"`
	RaceName    string `json:"race_name"`
	Circuit     string `json:"circuit"`
	Date        string `json:"date"`
	Position    int    `json:"position"`
	DriverID    string `json:"driver_id"`
	DriverName  string `json:"driver_name"`
	Constructor string `json:"constructor"`
	Points      string `json:"points"`
	Laps        string `json:"laps"`
	Time        string `json:"time,omitempty"`
	Status      string `json:"status"`
}

// DriverStanding is one driver's standing in a championship.
type DriverStanding struct {
	Season      string `json:"season"`
	Position    int    `json:"position"`
	Points      string `json:"points"`
	Wins        string `json:"wins"`
	DriverID    string `json:"driver_id"`
	Name        string `json:"name"`
	Nationality string `json:"nationality"`
	Constructor string `json:"constructor"`
}

// ConstructorStanding is one constructor's standing in a championship.
type ConstructorStanding struct {
	Season          string `json:"season"`
	Position        int    `json:"position"`
	Points          string `json:"points"`
	Wins            string `json:"wins"`
	ConstructorID   string `json:"constructor_id"`
	Name            string `json:"name"`
	Nationality     string `json:"nationality"`
}

// Driver is an F1 driver's biography record.
type Driver struct {
	ID          string `json:"id"`
	Code        string `json:"code,omitempty"`
	Number      string `json:"number,omitempty"`
	GivenName   string `json:"given_name"`
	FamilyName  string `json:"family_name"`
	Nationality string `json:"nationality"`
	DateOfBirth string `json:"date_of_birth,omitempty"`
}

// Race is one entry in a season schedule.
type Race struct {
	Season  string `json:"season"`
	Round   int    `json:"round"`
	Name    string `json:"name"`
	Circuit string `json:"circuit"`
	Date    string `json:"date"`
	Time    string `json:"time,omitempty"`
	URL     string `json:"url,omitempty"`
}

// --- raw API response shapes ---

type mrData struct {
	Total      string `json:"total"`
	RaceTable  *rawRaceTable  `json:"RaceTable,omitempty"`
	StandingsTable *rawStandingsTable `json:"StandingsTable,omitempty"`
	DriverTable *rawDriverTable `json:"DriverTable,omitempty"`
	SeasonTable *rawSeasonTable `json:"SeasonTable,omitempty"`
}

type apiResp struct {
	MRData mrData `json:"MRData"`
}

type rawRaceTable struct {
	Season string    `json:"season"`
	Races  []rawRace `json:"Races"`
}

type rawRace struct {
	Season   string       `json:"season"`
	Round    string       `json:"round"`
	RaceName string       `json:"raceName"`
	Date     string       `json:"date"`
	Time     string       `json:"time"`
	URL      string       `json:"url"`
	Circuit  rawCircuit   `json:"Circuit"`
	Results  []rawResult  `json:"Results,omitempty"`
}

type rawCircuit struct {
	CircuitID   string `json:"circuitId"`
	CircuitName string `json:"circuitName"`
}

type rawResult struct {
	Position    string     `json:"position"`
	Points      string     `json:"points"`
	Laps        string     `json:"laps"`
	Status      string     `json:"status"`
	Driver      rawDriver  `json:"Driver"`
	Constructor rawConstructor `json:"Constructor"`
	Time        *rawTime   `json:"Time,omitempty"`
}

type rawTime struct {
	Time string `json:"time"`
}

type rawDriver struct {
	DriverID    string `json:"driverId"`
	Code        string `json:"code"`
	PermanentNumber string `json:"permanentNumber"`
	GivenName   string `json:"givenName"`
	FamilyName  string `json:"familyName"`
	Nationality string `json:"nationality"`
	DateOfBirth string `json:"dateOfBirth"`
}

type rawConstructor struct {
	ConstructorID string `json:"constructorId"`
	Name          string `json:"name"`
	Nationality   string `json:"nationality"`
}

type rawStandingsTable struct {
	StandingsLists []rawStandingsList `json:"StandingsLists"`
}

type rawStandingsList struct {
	Season           string                `json:"season"`
	DriverStandings  []rawDriverStanding   `json:"DriverStandings,omitempty"`
	ConstructorStandings []rawConstructorStanding `json:"ConstructorStandings,omitempty"`
}

type rawDriverStanding struct {
	Position     string          `json:"position"`
	Points       string          `json:"points"`
	Wins         string          `json:"wins"`
	Driver       rawDriver       `json:"Driver"`
	Constructors []rawConstructor `json:"Constructors"`
}

type rawConstructorStanding struct {
	Position    string         `json:"position"`
	Points      string         `json:"points"`
	Wins        string         `json:"wins"`
	Constructor rawConstructor `json:"Constructor"`
}

type rawDriverTable struct {
	Drivers []rawDriver `json:"Drivers"`
}

type rawSeasonTable struct {
	Seasons []rawSeason `json:"Seasons"`
}

type rawSeason struct {
	Season string `json:"season"`
	URL    string `json:"url"`
}

// --- API methods ---

// Results fetches race results for season/round. Returns one record per driver.
func (c *Client) Results(ctx context.Context, season string, round int) ([]*RaceResult, error) {
	url := fmt.Sprintf("%s/%s/results/%d.json", c.BaseURL, season, round)
	body, err := c.Get(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp apiResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse results: %w", err)
	}
	if resp.MRData.RaceTable == nil || len(resp.MRData.RaceTable.Races) == 0 {
		return nil, nil
	}
	race := resp.MRData.RaceTable.Races[0]
	roundN, _ := strconv.Atoi(race.Round)
	var out []*RaceResult
	for _, r := range race.Results {
		pos, _ := strconv.Atoi(r.Position)
		t := ""
		if r.Time != nil {
			t = r.Time.Time
		}
		out = append(out, &RaceResult{
			Season:      race.Season,
			Round:       roundN,
			RaceName:    race.RaceName,
			Circuit:     race.Circuit.CircuitName,
			Date:        race.Date,
			Position:    pos,
			DriverID:    r.Driver.DriverID,
			DriverName:  r.Driver.GivenName + " " + r.Driver.FamilyName,
			Constructor: r.Constructor.Name,
			Points:      r.Points,
			Laps:        r.Laps,
			Time:        t,
			Status:      r.Status,
		})
	}
	return out, nil
}

// Standings fetches driver championship standings for a season.
func (c *Client) Standings(ctx context.Context, season string) ([]*DriverStanding, error) {
	url := fmt.Sprintf("%s/%s/driverStandings.json", c.BaseURL, season)
	body, err := c.Get(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp apiResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse standings: %w", err)
	}
	if resp.MRData.StandingsTable == nil || len(resp.MRData.StandingsTable.StandingsLists) == 0 {
		return nil, nil
	}
	list := resp.MRData.StandingsTable.StandingsLists[0]
	var out []*DriverStanding
	for _, s := range list.DriverStandings {
		pos, _ := strconv.Atoi(s.Position)
		constructor := ""
		if len(s.Constructors) > 0 {
			constructor = s.Constructors[0].Name
		}
		out = append(out, &DriverStanding{
			Season:      list.Season,
			Position:    pos,
			Points:      s.Points,
			Wins:        s.Wins,
			DriverID:    s.Driver.DriverID,
			Name:        s.Driver.GivenName + " " + s.Driver.FamilyName,
			Nationality: s.Driver.Nationality,
			Constructor: constructor,
		})
	}
	return out, nil
}

// ConstructorStandings fetches constructor championship standings for a season.
func (c *Client) ConstructorStandings(ctx context.Context, season string) ([]*ConstructorStanding, error) {
	url := fmt.Sprintf("%s/%s/constructorStandings.json", c.BaseURL, season)
	body, err := c.Get(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp apiResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse constructor standings: %w", err)
	}
	if resp.MRData.StandingsTable == nil || len(resp.MRData.StandingsTable.StandingsLists) == 0 {
		return nil, nil
	}
	list := resp.MRData.StandingsTable.StandingsLists[0]
	var out []*ConstructorStanding
	for _, s := range list.ConstructorStandings {
		pos, _ := strconv.Atoi(s.Position)
		out = append(out, &ConstructorStanding{
			Season:        list.Season,
			Position:      pos,
			Points:        s.Points,
			Wins:          s.Wins,
			ConstructorID: s.Constructor.ConstructorID,
			Name:          s.Constructor.Name,
			Nationality:   s.Constructor.Nationality,
		})
	}
	return out, nil
}

// Drivers fetches the list of all F1 drivers, paginated. limit=0 returns default page.
func (c *Client) Drivers(ctx context.Context, limit, offset int) ([]*Driver, error) {
	url := fmt.Sprintf("%s/drivers.json", c.BaseURL)
	if limit > 0 {
		url += fmt.Sprintf("?limit=%d&offset=%d", limit, offset)
	}
	body, err := c.Get(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp apiResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse drivers: %w", err)
	}
	if resp.MRData.DriverTable == nil {
		return nil, nil
	}
	var out []*Driver
	for _, d := range resp.MRData.DriverTable.Drivers {
		out = append(out, &Driver{
			ID:          d.DriverID,
			Code:        d.Code,
			Number:      d.PermanentNumber,
			GivenName:   d.GivenName,
			FamilyName:  d.FamilyName,
			Nationality: d.Nationality,
			DateOfBirth: d.DateOfBirth,
		})
	}
	return out, nil
}

// Schedule fetches the race schedule for a season.
func (c *Client) Schedule(ctx context.Context, season string) ([]*Race, error) {
	url := fmt.Sprintf("%s/%s/races.json", c.BaseURL, season)
	body, err := c.Get(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp apiResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse schedule: %w", err)
	}
	if resp.MRData.RaceTable == nil {
		return nil, nil
	}
	var out []*Race
	for _, r := range resp.MRData.RaceTable.Races {
		roundN, _ := strconv.Atoi(r.Round)
		out = append(out, &Race{
			Season:  r.Season,
			Round:   roundN,
			Name:    r.RaceName,
			Circuit: r.Circuit.CircuitName,
			Date:    r.Date,
			Time:    r.Time,
			URL:     r.URL,
		})
	}
	return out, nil
}
