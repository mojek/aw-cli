package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mojek/aw-cli/internal/api"
	"github.com/mojek/aw-cli/internal/output"
	"github.com/mojek/aw-cli/internal/report"
)

type view int

const (
	viewDashboard view = iota
	viewHourly
	viewWeekly
)

type section int

const (
	sectionCategories section = iota
	sectionTitles
	sectionApps
	sectionCount
)

type Model struct {
	client     *api.Client
	hostname   string
	categories []api.CategoryClass
	limit      int

	currentDate time.Time
	report      *report.Report
	err         error
	loading     bool

	currentView    view
	currentSection section
	filterInput    textinput.Model
	filtering      bool
	filterText     string

	hourly     map[int]time.Duration
	weeklyData map[string]time.Duration

	width  int
	height int
}

type reportMsg struct {
	report *report.Report
	hourly map[int]time.Duration
	err    error
}

type weeklyMsg struct {
	data map[string]time.Duration
	err  error
}

func NewModel(client *api.Client, hostname string, categories []api.CategoryClass, limit int) Model {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.CharLimit = 50

	now := time.Now()
	return Model{
		client:      client,
		hostname:    hostname,
		categories:  categories,
		limit:       limit,
		currentDate: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()),
		filterInput: ti,
		loading:     true,
	}
}

func (m Model) Init() tea.Cmd {
	return m.fetchReport()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case reportMsg:
		m.loading = false
		m.report = msg.report
		m.hourly = msg.hourly
		m.err = msg.err
		return m, nil

	case weeklyMsg:
		m.loading = false
		m.weeklyData = msg.data
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		if m.filtering {
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("enter", "esc"))):
				m.filtering = false
				m.filterText = m.filterInput.Value()
				return m, nil
			default:
				var cmd tea.Cmd
				m.filterInput, cmd = m.filterInput.Update(msg)
				return m, cmd
			}
		}

		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Left):
			m.currentDate = m.currentDate.Add(-24 * time.Hour)
			m.loading = true
			return m, m.fetchReport()
		case key.Matches(msg, keys.Right):
			m.currentDate = m.currentDate.Add(24 * time.Hour)
			m.loading = true
			return m, m.fetchReport()
		case key.Matches(msg, keys.Tab):
			m.currentSection = (m.currentSection + 1) % sectionCount
			return m, nil
		case key.Matches(msg, keys.Filter):
			m.filtering = true
			m.filterInput.Focus()
			return m, textinput.Blink
		case key.Matches(msg, keys.Hourly):
			if m.currentView == viewHourly {
				m.currentView = viewDashboard
			} else {
				m.currentView = viewHourly
			}
			return m, nil
		case key.Matches(msg, keys.Weekly):
			if m.currentView == viewWeekly {
				m.currentView = viewDashboard
			} else {
				m.currentView = viewWeekly
				m.loading = true
				return m, m.fetchWeekly()
			}
			return m, nil
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.loading {
		return "\n  Loading...\n"
	}
	if m.err != nil {
		return fmt.Sprintf("\n  Error: %v\n", m.err)
	}
	if m.report == nil {
		return "\n  No data\n"
	}

	var b strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	dateStr := m.currentDate.Format("Mon, Jan 2 2006")
	b.WriteString(fmt.Sprintf("\n%s\n", headerStyle.Render(fmt.Sprintf(
		"  %s · Total: %s", dateStr, output.FormatDuration(m.report.Total),
	))))

	switch m.currentView {
	case viewHourly:
		b.WriteString(m.renderHourly())
	case viewWeekly:
		b.WriteString(m.renderWeekly())
	default:
		b.WriteString(m.renderDashboard())
	}

	// Filter bar
	if m.filtering {
		b.WriteString(fmt.Sprintf("\n  %s\n", m.filterInput.View()))
	} else if m.filterText != "" {
		dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		b.WriteString(fmt.Sprintf("\n  %s\n", dimStyle.Render("filter: "+m.filterText)))
	}

	// Help bar
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	b.WriteString(fmt.Sprintf("\n%s\n", helpStyle.Render(
		"  [←→] Day  [Tab] Section  [/] Filter  [h] Hourly  [w] Weekly  [q] Quit",
	)))

	return b.String()
}

func (m Model) renderDashboard() string {
	var b strings.Builder
	rpt := m.report

	entries := m.currentEntries()
	sectionName := m.sectionName()

	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	b.WriteString(fmt.Sprintf("\n%s\n\n", sectionStyle.Render("  "+sectionName)))

	barWidth := 20
	maxKeyLen := 0
	for _, e := range entries {
		if len(e.Key) > maxKeyLen {
			maxKeyLen = len(e.Key)
		}
	}
	if maxKeyLen > 40 {
		maxKeyLen = 40
	}

	for _, e := range entries {
		if m.filterText != "" && !strings.Contains(strings.ToLower(e.Key), strings.ToLower(m.filterText)) {
			continue
		}
		fraction := float64(0)
		if rpt.Total > 0 {
			fraction = float64(e.Duration) / float64(rpt.Total)
		}
		bar := output.RenderBar(fraction, barWidth)
		k := e.Key
		if len(k) > 40 {
			k = k[:37] + "..."
		}
		durStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
		b.WriteString(fmt.Sprintf("  %s  %-*s  %s\n", bar, maxKeyLen, k, durStyle.Render(output.FormatDuration(e.Duration))))
	}

	return b.String()
}

func (m Model) renderHourly() string {
	var b strings.Builder
	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	b.WriteString(fmt.Sprintf("\n%s\n\n", sectionStyle.Render("  Hourly Heatmap")))

	maxDur := time.Duration(0)
	for _, d := range m.hourly {
		if d > maxDur {
			maxDur = d
		}
	}

	barWidth := 30
	for h := 5; h <= 23; h++ {
		dur := m.hourly[h]
		fraction := float64(0)
		if maxDur > 0 {
			fraction = float64(dur) / float64(maxDur)
		}
		bar := output.RenderBar(fraction, barWidth)
		durStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		if dur > 0 {
			b.WriteString(fmt.Sprintf("  %02d  %s  %s\n", h, bar, durStyle.Render(output.FormatDuration(dur))))
		} else {
			b.WriteString(fmt.Sprintf("  %02d\n", h))
		}
	}

	return b.String()
}

func (m Model) currentEntries() []report.ReportEntry {
	switch m.currentSection {
	case sectionTitles:
		return m.report.Titles
	case sectionApps:
		return m.report.Apps
	default:
		return m.report.Categories
	}
}

func (m Model) sectionName() string {
	switch m.currentSection {
	case sectionTitles:
		return "Top Titles"
	case sectionApps:
		return "Top Apps"
	default:
		return "Categories"
	}
}

func (m Model) fetchReport() tea.Cmd {
	return func() tea.Msg {
		tr := api.TimeRange{
			Start: m.currentDate,
			Stop:  m.currentDate.Add(24 * time.Hour),
		}
		query := report.BuildQuery(m.hostname, m.categories)
		resultMap, err := m.client.QueryMap(tr, query)
		if err != nil {
			return reportMsg{err: err}
		}
		rpt := report.BuildFromQueryMap(resultMap, tr, m.limit)

		// Fetch raw events for hourly view
		eventsQuery := fmt.Sprintf(`events = flood(query_bucket(find_bucket("aw-watcher-window_%s")));
not_afk = flood(query_bucket(find_bucket("aw-watcher-afk_%s")));
not_afk = filter_keyvals(not_afk, "status", ["not-afk"]);
events = filter_period_intersect(events, not_afk);
RETURN = events;`, m.hostname, m.hostname)

		rawEvents, _ := m.client.Query(tr, eventsQuery)
		hourly := report.HourlyBreakdown(rawEvents)

		return reportMsg{report: &rpt, hourly: hourly}
	}
}

func (m Model) fetchWeekly() tea.Cmd {
	return func() tea.Msg {
		data := make(map[string]time.Duration)
		for i := 6; i >= 0; i-- {
			day := m.currentDate.Add(-time.Duration(i) * 24 * time.Hour)
			tr := api.TimeRange{
				Start: day,
				Stop:  day.Add(24 * time.Hour),
			}
			query := report.BuildQuery(m.hostname, m.categories)
			resultMap, err := m.client.QueryMap(tr, query)
			if err != nil {
				return weeklyMsg{err: err}
			}
			rpt := report.BuildFromQueryMap(resultMap, tr, m.limit)
			data[day.Format("2006-01-02")] = rpt.Total
		}
		return weeklyMsg{data: data}
	}
}

func (m Model) renderWeekly() string {
	if m.weeklyData == nil {
		return "\n  No weekly data\n"
	}

	var b strings.Builder
	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	b.WriteString(fmt.Sprintf("\n%s\n\n", sectionStyle.Render("  Weekly Overview")))

	maxDur := time.Duration(0)
	for _, d := range m.weeklyData {
		if d > maxDur {
			maxDur = d
		}
	}

	barWidth := 30
	for i := 6; i >= 0; i-- {
		day := m.currentDate.Add(-time.Duration(i) * 24 * time.Hour)
		key := day.Format("2006-01-02")
		dur := m.weeklyData[key]

		fraction := float64(0)
		if maxDur > 0 {
			fraction = float64(dur) / float64(maxDur)
		}
		bar := output.RenderBar(fraction, barWidth)
		dayLabel := day.Format("Mon 01/02")
		durStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		b.WriteString(fmt.Sprintf("  %s  %s  %s\n", dayLabel, bar, durStyle.Render(output.FormatDuration(dur))))
	}

	return b.String()
}
