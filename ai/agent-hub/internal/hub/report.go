package hub

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	dateLayout = "2006-01-02"
	maxDays    = 366
)

// SessionRow is one session's share of the selected period.
type SessionRow struct {
	usageTotals
	ID           string   `json:"id"`
	Agent        string   `json:"agent"`
	Model        string   `json:"model"`
	Project      string   `json:"project"`
	StartedAt    string   `json:"startedAt"`
	UpdatedAt    string   `json:"updatedAt"`
	Context      *float64 `json:"context"`
	PeakContext  *float64 `json:"peakContext"`
	ContextLimit *float64 `json:"contextLimit"`
	Subagent     bool     `json:"subagent"`
}

type UsageSummary struct {
	usageTotals
	Sessions     int     `json:"sessions"`
	Tokens       float64 `json:"tokens"`
	ActiveDays   int     `json:"activeDays"`
	CostCoverage int     `json:"costCoverage"`
}

type DayRow struct {
	Date     string  `json:"date"`
	Codex    float64 `json:"codex"`
	Claude   float64 `json:"claude"`
	OpenCode float64 `json:"opencode"`
	Pi       float64 `json:"pi"`
	Total    float64 `json:"total"`
	Sessions int     `json:"sessions"`

	seen map[string]bool
}

func (d *DayRow) add(agent, session string, tokens float64) {
	switch agent {
	case "codex":
		d.Codex += tokens
	case "claude":
		d.Claude += tokens
	case "opencode":
		d.OpenCode += tokens
	case "pi":
		d.Pi += tokens
	}
	d.Total += tokens
	d.seen[agent+":"+session] = true
}

type WeekRow struct {
	Date     string  `json:"date"`
	Total    float64 `json:"total"`
	Sessions int     `json:"sessions"`

	seen map[string]bool
}

type UsageReport struct {
	Summary     UsageSummary `json:"summary"`
	Daily       []*DayRow    `json:"daily"`
	Weekly      []*WeekRow   `json:"weekly"`
	Sessions    []SessionRow `json:"sessions"`
	Models      []string     `json:"models"`
	Projects    []string     `json:"projects"`
	Warnings    []string     `json:"warnings"`
	Timezone    string       `json:"timezone"`
	RefreshedAt string       `json:"refreshedAt"`
}

type usageFilter struct {
	agent, project, model string
	start, end            string
}

func matches(wanted, value string) bool { return wanted == "" || wanted == "all" || wanted == value }

func (f usageFilter) includes(date string) bool { return date >= f.start && date <= f.end }

func parseFilter(query url.Values, now time.Time) (usageFilter, error) {
	filter := usageFilter{agent: query.Get("agent"), project: query.Get("project"), model: query.Get("model")}
	invalid := errors.New("Choose a valid date range of at most 366 days.")
	days := 7
	if wanted, err := strconv.ParseFloat(query.Get("days"), 64); err == nil && int(wanted) != 0 {
		days = min(maxDays, max(1, int(wanted)))
	}
	filter.end = cmp.Or(query.Get("to"), now.Format(dateLayout))
	end, err := time.Parse(dateLayout, filter.end)
	if err != nil {
		return filter, invalid
	}
	filter.start = cmp.Or(query.Get("from"), end.AddDate(0, 0, 1-days).Format(dateLayout))
	start, err := time.Parse(dateLayout, filter.start)
	if err != nil || start.After(end) || end.Sub(start) >= maxDays*24*time.Hour {
		return filter, invalid
	}
	return filter, nil
}

func localDate(timestamp string, zone *time.Location) string {
	at, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return ""
	}
	return at.In(zone).Format(dateLayout)
}

// weekOf returns the Monday that starts the week.
func weekOf(date string) string {
	day, _ := time.Parse(dateLayout, date)
	sinceMonday := (int(day.Weekday()) + 6) % 7
	return day.AddDate(0, 0, -sinceMonday).Format(dateLayout)
}

// Report summarises every session in the selected period.
func (u *Usage) Report(query url.Values) (UsageReport, error) {
	filter, err := parseFilter(query, time.Now())
	if err != nil {
		return UsageReport{}, err
	}
	sources, warnings, refreshedAt, err := u.sources()
	if err != nil {
		return UsageReport{}, err
	}
	report := UsageReport{Sessions: []SessionRow{}, Timezone: u.timezone, RefreshedAt: isoTime(refreshedAt)}
	report.Models, report.Projects = filterChoices(sources, filter.agent)

	// A parent session wins over a subagent that repeats its records.
	slices.SortStableFunc(sources, func(a, b *source) int {
		return cmp.Compare(order(a.Subagent), order(b.Subagent))
	})
	days := map[string]*DayRow{}
	seen := map[string]bool{}
	counted := map[string]bool{}
	for _, s := range sources {
		key := s.Agent + ":" + s.ID
		if s.Imported || seen[key] {
			continue
		}
		seen[key] = true
		if !matches(filter.agent, s.Agent) || !matches(filter.project, s.Project) {
			continue
		}
		row, ok := s.row(filter, days, counted)
		if !ok {
			continue
		}
		report.Sessions = append(report.Sessions, row)
		report.Summary.add(&row.usageTotals)
		if row.Cost != nil {
			report.Summary.CostCoverage++
		}
		if s.Errors > 0 {
			warnings = append(warnings, fmt.Sprintf("%s: skipped %d malformed records in a session.", s.Agent, s.Errors))
		}
	}
	report.Summary.Sessions = len(report.Sessions)
	report.Summary.Tokens = report.Summary.Input + report.Summary.Output
	report.Summary.ActiveDays = len(days)
	report.Daily, report.Weekly = calendar(days, filter)
	slices.SortStableFunc(report.Sessions, func(a, b SessionRow) int { return cmp.Compare(b.UpdatedAt, a.UpdatedAt) })
	report.Warnings = unique(warnings)
	return report, nil
}

func order(isLast bool) int {
	if isLast {
		return 1
	}
	return 0
}

// source is a session with its countable events, which are worked out in parallel.
type source struct {
	*session
	events []datedEvent
	start  string
}

type datedEvent struct {
	*usageEvent
	date string
}

func newSource(s *session) *source {
	counted := s.counted()
	events := make([]datedEvent, len(counted))
	for i, event := range counted {
		events[i] = datedEvent{event, localDate(event.Timestamp, time.Local)}
	}
	return &source{s, events, localDate(s.StartedAt, time.Local)}
}

func (s *source) row(filter usageFilter, days map[string]*DayRow, counted map[string]bool) (SessionRow, bool) {
	row := SessionRow{
		ID:           s.ID,
		Agent:        s.Agent,
		Model:        s.Model,
		Project:      s.Project,
		StartedAt:    s.StartedAt,
		UpdatedAt:    s.UpdatedAt,
		Context:      s.Context,
		PeakContext:  s.PeakContext,
		ContextLimit: s.ContextLimit,
		Subagent:     s.Subagent,
	}
	isIncluded := filter.includes(s.start) && matches(filter.model, s.Model)
	for _, event := range s.events {
		if !filter.includes(event.date) || !matches(filter.model, event.Model) {
			continue
		}
		isIncluded = true
		if event.Canonical {
			// A resumed or forked session copies earlier responses into its own file.
			key := s.Agent + ":" + event.ID
			if counted[key] {
				continue
			}
			counted[key] = true
		}
		row.add(&event.usageTotals)
		day := days[event.date]
		if day == nil {
			day = &DayRow{Date: event.date, seen: map[string]bool{}}
			days[event.date] = day
		}
		day.add(s.Agent, s.ID, event.Input+event.Output)
	}
	return row, isIncluded
}

// calendar fills the days without activity and groups all days into weeks.
func calendar(days map[string]*DayRow, filter usageFilter) ([]*DayRow, []*WeekRow) {
	var daily []*DayRow
	var weekly []*WeekRow
	day, _ := time.Parse(dateLayout, filter.start)
	for ; day.Format(dateLayout) <= filter.end; day = day.AddDate(0, 0, 1) {
		date := day.Format(dateLayout)
		row := days[date]
		if row == nil {
			row = &DayRow{Date: date}
		}
		row.Sessions = len(row.seen)
		daily = append(daily, row)
		week := weekOf(date)
		if len(weekly) == 0 || weekly[len(weekly)-1].Date != week {
			weekly = append(weekly, &WeekRow{Date: week, seen: map[string]bool{}})
		}
		current := weekly[len(weekly)-1]
		current.Total += row.Total
		maps.Copy(current.seen, row.seen)
		current.Sessions = len(current.seen)
	}
	return daily, weekly
}

func filterChoices(sources []*source, agent string) (models, projects []string) {
	modelSet := map[string]bool{}
	projectSet := map[string]bool{}
	for _, s := range sources {
		if !matches(agent, s.Agent) {
			continue
		}
		modelSet[s.Model] = true
		projectSet[s.Project] = true
		for _, event := range s.events {
			modelSet[event.Model] = true
		}
	}
	delete(projectSet, "")
	return sortedKeys(modelSet), sortedKeys(projectSet)
}

func sortedKeys(set map[string]bool) []string {
	keys := slices.AppendSeq([]string{}, maps.Keys(set))
	slices.Sort(keys)
	return keys
}

func unique(texts []string) []string {
	result := []string{}
	for _, text := range texts {
		if !slices.Contains(result, text) {
			result = append(result, text)
		}
	}
	return result
}

// sources refreshes the cache and decodes it. The lock makes concurrent reports share a refresh.
func (u *Usage) sources() ([]*source, []string, time.Time, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if err := u.refresh(); err != nil {
		return nil, nil, time.Time{}, err
	}
	sources, err := u.decodeCache()
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	warnings := slices.Clone(u.warnings)
	openCode, err := u.openCodeSessions()
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("opencode: unsupported or unreadable history database (%s).", err))
	}
	for _, s := range openCode {
		sources = append(sources, newSource(s))
	}
	return sources, warnings, u.refreshedAt, nil
}

func (u *Usage) decodeCache() ([]*source, error) {
	rows, err := u.db.Query("SELECT data FROM files ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type job struct {
		at   int
		data []byte
	}
	jobs := make(chan job, 16)
	var mu sync.Mutex
	var sources []*source
	var failure error
	var group sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		group.Go(func() {
			for job := range jobs {
				state, err := decodeSession(job.data)
				decoded := newSource(state)
				mu.Lock()
				for len(sources) <= job.at {
					sources = append(sources, nil)
				}
				sources[job.at] = decoded
				failure = cmp.Or(failure, err)
				mu.Unlock()
			}
		})
	}
	for at := 0; rows.Next(); at++ {
		var data []byte
		if err = rows.Scan(&data); err != nil {
			break
		}
		jobs <- job{at, data}
	}
	close(jobs)
	group.Wait()
	return sources, errors.Join(err, rows.Err(), failure)
}
