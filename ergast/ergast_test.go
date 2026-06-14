package ergast_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/ergast-cli/ergast"
)

func newTestClient(ts *httptest.Server) *ergast.Client {
	c := ergast.NewClient()
	c.BaseURL = ts.URL
	c.Rate = 0
	c.Retries = 3
	return c
}

const raceResultsJSON = `{
  "MRData": {
    "total": "1",
    "RaceTable": {
      "season": "2024",
      "round": "1",
      "Races": [{
        "season": "2024",
        "round": "1",
        "raceName": "Bahrain Grand Prix",
        "Circuit": {"circuitId": "bahrain", "circuitName": "Bahrain International Circuit"},
        "date": "2024-03-02",
        "Results": [
          {
            "position": "1",
            "points": "25",
            "laps": "57",
            "status": "Finished",
            "Driver": {"driverId": "verstappen", "givenName": "Max", "familyName": "Verstappen", "nationality": "Dutch"},
            "Constructor": {"constructorId": "red_bull", "name": "Red Bull"},
            "Time": {"time": "1:31:44.742"}
          },
          {
            "position": "2",
            "points": "18",
            "laps": "57",
            "status": "Finished",
            "Driver": {"driverId": "sainz", "givenName": "Carlos", "familyName": "Sainz", "nationality": "Spanish"},
            "Constructor": {"constructorId": "ferrari", "name": "Ferrari"}
          }
        ]
      }]
    }
  }
}`

func TestResults(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("no User-Agent header")
		}
		if r.URL.Path != "/2024/results/1.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(raceResultsJSON))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Results(context.Background(), "2024", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	r := results[0]
	if r.Position != 1 {
		t.Errorf("position = %d, want 1", r.Position)
	}
	if r.DriverID != "verstappen" {
		t.Errorf("driverID = %q, want verstappen", r.DriverID)
	}
	if r.DriverName != "Max Verstappen" {
		t.Errorf("driverName = %q, want Max Verstappen", r.DriverName)
	}
	if r.Constructor != "Red Bull" {
		t.Errorf("constructor = %q, want Red Bull", r.Constructor)
	}
	if r.Time != "1:31:44.742" {
		t.Errorf("time = %q, want 1:31:44.742", r.Time)
	}
	if r.RaceName != "Bahrain Grand Prix" {
		t.Errorf("raceName = %q, want Bahrain Grand Prix", r.RaceName)
	}
	if r.Circuit != "Bahrain International Circuit" {
		t.Errorf("circuit = %q, want Bahrain International Circuit", r.Circuit)
	}
}

const standingsJSON = `{
  "MRData": {
    "StandingsTable": {
      "StandingsLists": [{
        "season": "2024",
        "DriverStandings": [
          {
            "position": "1",
            "points": "437",
            "wins": "9",
            "Driver": {"driverId": "verstappen", "givenName": "Max", "familyName": "Verstappen", "nationality": "Dutch"},
            "Constructors": [{"constructorId": "red_bull", "name": "Red Bull"}]
          },
          {
            "position": "2",
            "points": "285",
            "wins": "4",
            "Driver": {"driverId": "norris", "givenName": "Lando", "familyName": "Norris", "nationality": "British"},
            "Constructors": [{"constructorId": "mclaren", "name": "McLaren"}]
          }
        ]
      }]
    }
  }
}`

func TestStandings(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2024/driverStandings.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(standingsJSON))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	standings, err := c.Standings(context.Background(), "2024")
	if err != nil {
		t.Fatal(err)
	}
	if len(standings) != 2 {
		t.Fatalf("got %d standings, want 2", len(standings))
	}
	s := standings[0]
	if s.Position != 1 {
		t.Errorf("position = %d, want 1", s.Position)
	}
	if s.Points != "437" {
		t.Errorf("points = %q, want 437", s.Points)
	}
	if s.Wins != "9" {
		t.Errorf("wins = %q, want 9", s.Wins)
	}
	if s.DriverID != "verstappen" {
		t.Errorf("driverID = %q, want verstappen", s.DriverID)
	}
	if s.Constructor != "Red Bull" {
		t.Errorf("constructor = %q, want Red Bull", s.Constructor)
	}
}

const driversJSON = `{
  "MRData": {
    "total": "881",
    "DriverTable": {
      "Drivers": [
        {
          "driverId": "abate",
          "givenName": "Carlo Mario",
          "familyName": "Abate",
          "nationality": "Italian",
          "dateOfBirth": "1932-07-10"
        },
        {
          "driverId": "verstappen",
          "code": "VER",
          "permanentNumber": "1",
          "givenName": "Max",
          "familyName": "Verstappen",
          "nationality": "Dutch",
          "dateOfBirth": "1997-09-30"
        }
      ]
    }
  }
}`

func TestDrivers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/drivers.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(driversJSON))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	drivers, err := c.Drivers(context.Background(), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(drivers) != 2 {
		t.Fatalf("got %d drivers, want 2", len(drivers))
	}
	d := drivers[0]
	if d.ID != "abate" {
		t.Errorf("id = %q, want abate", d.ID)
	}
	if d.Nationality != "Italian" {
		t.Errorf("nationality = %q, want Italian", d.Nationality)
	}

	d2 := drivers[1]
	if d2.Code != "VER" {
		t.Errorf("code = %q, want VER", d2.Code)
	}
	if d2.Number != "1" {
		t.Errorf("number = %q, want 1", d2.Number)
	}
}

const scheduleJSON = `{
  "MRData": {
    "RaceTable": {
      "season": "2024",
      "Races": [
        {
          "season": "2024",
          "round": "1",
          "raceName": "Bahrain Grand Prix",
          "Circuit": {"circuitId": "bahrain", "circuitName": "Bahrain International Circuit"},
          "date": "2024-03-02",
          "time": "15:00:00Z",
          "url": "https://en.wikipedia.org/wiki/2024_Bahrain_Grand_Prix"
        },
        {
          "season": "2024",
          "round": "2",
          "raceName": "Saudi Arabian Grand Prix",
          "Circuit": {"circuitId": "jeddah", "circuitName": "Jeddah Corniche Circuit"},
          "date": "2024-03-09",
          "time": "17:00:00Z",
          "url": "https://en.wikipedia.org/wiki/2024_Saudi_Arabian_Grand_Prix"
        }
      ]
    }
  }
}`

func TestSchedule(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2024/races.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(scheduleJSON))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	races, err := c.Schedule(context.Background(), "2024")
	if err != nil {
		t.Fatal(err)
	}
	if len(races) != 2 {
		t.Fatalf("got %d races, want 2", len(races))
	}
	r := races[0]
	if r.Round != 1 {
		t.Errorf("round = %d, want 1", r.Round)
	}
	if r.Name != "Bahrain Grand Prix" {
		t.Errorf("name = %q, want Bahrain Grand Prix", r.Name)
	}
	if r.Circuit != "Bahrain International Circuit" {
		t.Errorf("circuit = %q, want Bahrain International Circuit", r.Circuit)
	}
	if r.Date != "2024-03-02" {
		t.Errorf("date = %q, want 2024-03-02", r.Date)
	}
}

func TestRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(driversJSON))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	c.Retries = 5
	drivers, err := c.Drivers(context.Background(), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(drivers) == 0 {
		t.Error("expected drivers after retry")
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

const constructorStandingsJSON = `{
  "MRData": {
    "StandingsTable": {
      "StandingsLists": [{
        "season": "2024",
        "ConstructorStandings": [
          {
            "position": "1",
            "points": "860",
            "wins": "9",
            "Constructor": {"constructorId": "red_bull", "name": "Red Bull", "nationality": "Austrian"}
          },
          {
            "position": "2",
            "points": "593",
            "wins": "6",
            "Constructor": {"constructorId": "mercedes", "name": "Mercedes", "nationality": "German"}
          }
        ]
      }]
    }
  }
}`

func TestConstructorStandings(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2024/constructorStandings.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(constructorStandingsJSON))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	standings, err := c.ConstructorStandings(context.Background(), "2024")
	if err != nil {
		t.Fatal(err)
	}
	if len(standings) != 2 {
		t.Fatalf("got %d standings, want 2", len(standings))
	}
	s := standings[0]
	if s.Position != 1 {
		t.Errorf("position = %d, want 1", s.Position)
	}
	if s.Name != "Red Bull" {
		t.Errorf("name = %q, want Red Bull", s.Name)
	}
	if s.Points != "860" {
		t.Errorf("points = %q, want 860", s.Points)
	}
}
