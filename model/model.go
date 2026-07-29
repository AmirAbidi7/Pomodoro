package model

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	defaultTime = time.Second * 20
	breakTime   = time.Minute * 5
)

type model struct {
	remaining time.Duration
	spinner   spinner.Model
	isRunning bool
	isOnBreak bool
}

func InitialModel() model {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return model{spinner: s, remaining: defaultTime, isRunning: true, isOnBreak: false}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {

		case "n":
			m.remaining = defaultTime
			m.isRunning = true
			m.isOnBreak = false
			return m, nil
		case "p":
			m.isRunning = !m.isRunning
			if m.isRunning {
				return m, m.spinner.Tick
			}
			return m, nil
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}

	case tickMsg:
		if m.isRunning {
			m.remaining -= time.Second
		}
		if m.remaining != 0 {
			return m, tickCmd()
		}
		if !m.isOnBreak {
			m.remaining = breakTime
		}
		if m.isOnBreak {
			m.remaining = defaultTime
		}
		m.isOnBreak = !m.isOnBreak
		return m, tickCmd()

	default:
		if m.isRunning {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil
	}
	return m, nil
}

func (m model) View() tea.View {
	str := fmt.Sprintf("\n\n %s %02d:%02d left.. \n\nPress 'n' to restart 'p' to pause & 'ctrl+c'/'q'/esc to quit",
		m.spinner.View(), int(m.remaining.Minutes()), int(m.remaining.Seconds())%60)
	return tea.NewView(str)
}

type tickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}
