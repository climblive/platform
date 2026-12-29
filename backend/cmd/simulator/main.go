package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	_ "embed"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-faker/faker/v4"
)

type Config struct {
	AppOrigin         string   `json:"appOrigin"`
	APIUrl            string   `json:"apiUrl"`
	RegistrationCodes []string `json:"registrationCodes"`
	Iterations        int      `json:"iterations"`
	MaxSleep          int      `json:"maxSleep"`
}

type SimulatorEvent int

const (
	EventReceived SimulatorEvent = iota
	RequestSent
)

func main() {
	configPath := flag.String("config", "config.json", "path to simulator config JSON file")
	flag.Parse()

	cfg := Config{}

	f, err := os.Open(*configPath)
	if err != nil {
		log.Fatalf("failed to open config file: %v", err)
	}
	defer func() {
		_ = f.Close()
	}()

	if err := json.UnmarshalRead(f, &cfg); err != nil {
		log.Fatalf("failed to parse config file: %v", err)
	}

	apiURL := cfg.APIUrl
	maxSleep := time.Duration(cfg.MaxSleep) * time.Millisecond
	registrationCodes := cfg.RegistrationCodes

	var wg sync.WaitGroup
	var metricsMutex sync.Mutex
	metrics := map[SimulatorEvent]int{
		EventReceived: 0,
		RequestSent:   0,
	}
	events := make(chan SimulatorEvent)

	go func() {
		for {
			event := <-events

			metricsMutex.Lock()
			metrics[event] = metrics[event] + 1
			metricsMutex.Unlock()
		}
	}()

	go func() {
		for {
			start := make(map[SimulatorEvent]int)

			metricsMutex.Lock()
			for k, v := range metrics {
				start[k] = v
			}
			metricsMutex.Unlock()

			time.Sleep(time.Second)

			metricsMutex.Lock()
			log.Printf("%d requests/s; %d events/s",
				metrics[RequestSent]-start[RequestSent],
				metrics[EventReceived]-start[EventReceived])
			metricsMutex.Unlock()
		}
	}()

	for _, code := range registrationCodes {
		runner := CompetitorRunner{
			RegistrationCode: code,
			apiURL:           apiURL,
			maxSleep:         maxSleep,
			client:           newSessionClient(apiURL, cfg.AppOrigin),
			competitor:       domain.Competitor{},
			ticks:            nil,
			events:           nil,
		}

		wg.Add(1)
		go runner.Run(cfg.Iterations, &wg, events)
	}

	wg.Wait()
}

type tickOutcome int

const (
	outcomeFlash tickOutcome = iota
	outcomeTop
	outcomeZone2
	outcomeZone1
	outcomeAttempt
)

func pickWeightedProblem(problems []domain.Problem) domain.Problem {
	weights := make([]float64, len(problems))
	var total float64

	for i, problem := range problems {
		pts := problem.PointsTop
		if pts <= 0 {
			pts = 1
		}

		w := 1.0 / float64(pts)
		weights[i] = w
		total += w
	}

	r := rand.Float64() * total
	for i, weight := range weights {
		r -= weight
		if r <= 0 {
			return problems[i]
		}
	}

	return problems[len(problems)-1]
}

func buildTick(problem domain.Problem) domain.Tick {
	outcomes := []tickOutcome{outcomeFlash, outcomeTop, outcomeAttempt}

	if problem.Zone1Enabled && problem.Zone2Enabled {
		outcomes = append(outcomes, outcomeZone2)
	}
	if problem.Zone1Enabled {
		outcomes = append(outcomes, outcomeZone1)
	}

	outcome := outcomes[rand.Int()%len(outcomes)]

	var tick domain.Tick
	tick.ProblemID = problem.ID

	tick.AttemptsTop = rand.Intn(4) + 2
	tick.AttemptsZone2 = rand.Intn(tick.AttemptsTop) + 1
	tick.AttemptsZone1 = rand.Intn(tick.AttemptsZone2) + 1

	switch outcome {
	case outcomeFlash:
		tick.Top = true
		tick.AttemptsTop = 1
		tick.Zone1 = true
		tick.AttemptsZone1 = 1
		tick.Zone2 = true
		tick.AttemptsZone2 = 1
	case outcomeTop:
		tick.Top = true
		tick.Zone1 = true
		tick.Zone2 = true
	case outcomeZone2:
		tick.Zone1 = true
		tick.Zone2 = true
	case outcomeZone1:
		tick.Zone1 = true
	}

	return tick
}

type CompetitorRunner struct {
	RegistrationCode string
	apiURL           string
	client           *http.Client
	maxSleep         time.Duration
	competitor       domain.Competitor
	ticks            map[domain.ProblemID]domain.Tick
	events           chan<- SimulatorEvent
}

func mustStatus(resp *http.Response, expected int) {
	if resp.StatusCode != expected {
		panic(fmt.Sprintf("unexpected status code: %d", resp.StatusCode))
	}
}

func (r *CompetitorRunner) Run(requests int, wg *sync.WaitGroup, events chan<- SimulatorEvent) {
	defer func() {
		if err := recover(); err != nil {
			slog.Error("runner panicked", "error", err)
		}
	}()

	defer wg.Done()

	r.ticks = make(map[domain.ProblemID]domain.Tick)
	r.events = events

	r.sleep()
	r.EstablishSession(context.Background())
	ticket := r.GetTicket(context.Background())

	r.sleep()
	categories := r.GetCategories(ticket.CompetitionID)

	selectedCategory := categories[rand.Int()%len(categories)]
	registration := domain.CompetitorRegistrationRequest{
		CategoryID:          selectedCategory.ID,
		Name:                "",
		WithdrawnFromFinals: r.competitor.WithdrawnFromFinals,
	}

	switch selectedCategory.Name {
	case "Males":
		registration.Name = fmt.Sprintf("%s %s", faker.FirstNameMale(), faker.LastName())
	case "Females":
		fallthrough
	default:
		registration.Name = fmt.Sprintf("%s %s", faker.FirstNameFemale(), faker.LastName())
	}

	r.sleep()
	r.competitor = r.ClaimTicket(context.Background(), ticket.CompetitionID, registration)

	r.sleep()
	problems := r.GetProblems(r.competitor.CompetitionID)

	r.sleep()
	ticks := r.GetTicks(r.competitor.ID)

	for tick := range slices.Values(ticks) {
		r.ticks[tick.ProblemID] = tick
	}

	go r.ReadEvents(r.competitor.ID)

	for range requests {
		r.sleep()

		problem := pickWeightedProblem(problems)

		tick, ok := r.ticks[problem.ID]
		if ok {
			r.DeleteTick(tick.ID)
			delete(r.ticks, problem.ID)
		} else {
			tick := buildTick(problem)

			tick = r.PutTick(r.competitor.ID, tick)
			r.ticks[problem.ID] = tick
		}
	}
}

func (r *CompetitorRunner) sleep() {
	time.Sleep(time.Duration(rand.Int() % int(r.maxSleep)))
}

func (r *CompetitorRunner) GetTicket(ctx context.Context) domain.Ticket {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf(
			"%s/codes/%s/ticket",
			r.apiURL,
			r.RegistrationCode,
		),
		nil,
	)
	if err != nil {
		panic(err)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}
	r.events <- RequestSent
	defer func() { _ = resp.Body.Close() }()
	mustStatus(resp, http.StatusOK)
	var ticket domain.Ticket
	if err := json.UnmarshalRead(resp.Body, &ticket); err != nil {
		panic(err)
	}
	return ticket
}

func (r *CompetitorRunner) ClaimTicket(ctx context.Context, competitionID domain.CompetitionID, request domain.CompetitorRegistrationRequest) domain.Competitor {
	buf := new(bytes.Buffer)
	err := json.MarshalWrite(buf, request)
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf(
			"%s/competitions/%s/tickets/%s:claim",
			r.apiURL,
			competitionID,
			r.RegistrationCode,
		),
		buf,
	)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent
	defer func() { _ = resp.Body.Close() }()
	mustStatus(resp, http.StatusCreated)

	var competitor domain.Competitor
	if err := json.UnmarshalRead(resp.Body, &competitor); err != nil {
		panic(err)
	}

	return competitor
}

func (r *CompetitorRunner) PatchCompetitor(competitorID domain.CompetitorID, patch domain.CompetitorPatch) domain.Competitor {
	buf := new(bytes.Buffer)
	err := json.MarshalWrite(buf, patch)
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf(
			"%s/competitors/%d",
			r.apiURL,
			competitorID,
		),
		buf,
	)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusOK)

	var competitor domain.Competitor

	err = json.UnmarshalRead(resp.Body, &competitor)
	if err != nil {
		panic(err)
	}

	return competitor
}

func (r *CompetitorRunner) GetCategories(competitionID domain.CompetitionID) []domain.Category {
	resp, err := http.Get(fmt.Sprintf("%s/competitions/%s/categories", r.apiURL, competitionID))
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusOK)

	categories := []domain.Category{}

	err = json.UnmarshalRead(resp.Body, &categories)
	if err != nil {
		panic(err)
	}

	return categories
}

func (r *CompetitorRunner) GetProblems(competitionID domain.CompetitionID) []domain.Problem {
	resp, err := http.Get(fmt.Sprintf("%s/competitions/%s/problems", r.apiURL, competitionID))
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusOK)

	problems := []domain.Problem{}

	err = json.UnmarshalRead(resp.Body, &problems)
	if err != nil {
		panic(err)
	}

	return problems
}

func (r *CompetitorRunner) GetTicks(competitorID domain.CompetitorID) []domain.Tick {
	req, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf(
			"%s/competitors/%d/ticks",
			r.apiURL,
			competitorID,
		),
		nil,
	)
	if err != nil {
		panic(err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusOK)

	ticks := []domain.Tick{}

	err = json.UnmarshalRead(resp.Body, &ticks)
	if err != nil {
		panic(err)
	}

	return ticks
}

func (r *CompetitorRunner) DeleteTick(tickID domain.TickID) {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/ticks/%d", r.apiURL, tickID), nil)
	if err != nil {
		panic(err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusNoContent)
}

func (r *CompetitorRunner) PutTick(competitorID domain.CompetitorID, tick domain.Tick) domain.Tick {
	tick.Revision = r.ticks[tick.ProblemID].Revision + 1

	buf := new(bytes.Buffer)
	err := json.MarshalWrite(buf, tick)
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest(
		http.MethodPut,
		fmt.Sprintf(
			"%s/competitors/%d/ticks",
			r.apiURL,
			competitorID,
		),
		buf,
	)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusOK)

	err = json.UnmarshalRead(resp.Body, &tick)
	if err != nil {
		panic(err)
	}

	return tick
}

func (r *CompetitorRunner) ReadEvents(competitorID domain.CompetitorID) {
	filters := []domain.EventFilter{
		domain.NewEventFilter(
			r.competitor.CompetitionID,
			competitorID,
			"COMPETITOR_PUBLIC_INFO_UPDATED",
			"COMPETITOR_RESULT_UPDATED",
			"ASCENT_REGISTERED",
			"ASCENT_DEREGISTERED",
			"POINT_VALUE_UPDATED",
			"RAFFLE_WINNER_DRAWN",
		),
		domain.NewEventFilter(
			r.competitor.CompetitionID,
			0,
			"RULES_UPDATED",
			"PROBLEM_ADDED",
			"PROBLEM_UPDATED",
			"PROBLEM_DELETED",
		),
	}

	data, err := json.Marshal(filters)
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf(
			"%s/events?f=%s",
			r.apiURL,
			base64.RawURLEncoding.EncodeToString(data),
		),
		nil,
	)
	if err != nil {
		panic(err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}

	r.events <- RequestSent

	defer func() { _ = resp.Body.Close() }()

	mustStatus(resp, http.StatusOK)

	reader := bufio.NewReader(resp.Body)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}

			panic(err)
		}

		if strings.HasPrefix(line, "event:") {
			r.events <- EventReceived
		}
	}
}

type sessionTransport struct {
	origin string
	cookie *http.Cookie
	mu     sync.Mutex
}

func (t *sessionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Origin", t.origin)
	t.mu.Lock()
	if t.cookie != nil {
		req.AddCookie(t.cookie)
	}
	t.mu.Unlock()
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err == nil {
		t.mu.Lock()
		for _, cookie := range resp.Cookies() {
			if cookie.Name == "__Host-session" {
				t.cookie = cookie
			}
		}
		t.mu.Unlock()
	}
	return resp, err
}

func newSessionClient(apiURL, origin string) *http.Client {
	parsed, err := url.Parse(apiURL)
	if err != nil {
		panic(err)
	}
	if origin == "" {
		origin = parsed.Scheme + "://" + parsed.Host
	}
	return &http.Client{
		Transport: &sessionTransport{
			origin: origin,
			cookie: nil,
			mu:     sync.Mutex{},
		},
		Jar:           nil,
		Timeout:       0,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (r *CompetitorRunner) EstablishSession(ctx context.Context) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.apiURL+"/auth/identity", nil)
	if err != nil {
		panic(err)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		panic(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return
	}
	mustStatus(resp, http.StatusUnauthorized)
	req, err = http.NewRequestWithContext(ctx, http.MethodPost, r.apiURL+"/auth/anonymous", nil)
	if err != nil {
		panic(err)
	}
	resp, err = r.client.Do(req)
	if err != nil {
		panic(err)
	}
	defer func() { _ = resp.Body.Close() }()
	mustStatus(resp, http.StatusOK)
}
