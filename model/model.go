package model

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	remaining time.Duration
	spinner   spinner.Model
	running   bool
}

func InitialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return model{spinner: s, remaining: time.Minute * 20, running: true}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "n":
			m.remaining = time.Minute * 20
			m.running = true
			return m, nil
		case "p":
			m.running = !m.running
			if m.running {
				return m, nil
			}
			return m, nil
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	case tickMsg:
		if m.running {
			m.remaining -= time.Second
		}
		return m, tickCmd()
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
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
