package main

import (
	"fmt"
	"log"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
)

type model struct {
	sessionID string
	isAdmin   bool
	fg, bg    int
	sub       chan colorChangedMsg
}

type tickMsg time.Time

func NewModel(s ssh.Session) model {
	// PublicKey is non-nil only when cert auth was used (plain keys are rejected).
	isAdmin := IsAdminCert(s.PublicKey())
	id := s.Context().SessionID()
	log.Printf("session: id=%s user=%s isAdmin=%v", id[:8], s.User(), isAdmin)
	fg, bg := globalColors.Get()
	return model{
		sessionID: id,
		isAdmin:   isAdmin,
		fg:        fg,
		bg:        bg,
		sub:       globalColors.Subscribe(id),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) }), waitForColorChange(m.sub))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			globalColors.Unsubscribe(m.sessionID)
			return m, tea.Quit
		}
		if m.isAdmin {
			switch msg.String() {
			case "up":
				m.fg = (m.fg + 1) % len(palette)
			case "down":
				m.fg = (m.fg - 1 + len(palette)) % len(palette)
			case "right":
				m.bg = (m.bg + 1) % len(palette)
			case "left":
				m.bg = (m.bg - 1 + len(palette)) % len(palette)
			}
			globalColors.Set(m.fg, m.bg)
		}
	case colorChangedMsg:
		m.fg, m.bg = msg.fg, msg.bg
		return m, waitForColorChange(m.sub)
	case tickMsg:
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
	}
	return m, nil
}

func (m model) View() string {
	style := lipgloss.NewStyle().
		Foreground(palette[m.fg]).
		Background(palette[m.bg]).
		Padding(1, 2).
		Bold(true)

	role := "viewer (read-only)"
	if m.isAdmin {
		role = "admin"
	}

	str := fmt.Sprintf("Current Time: %s\n\n", time.Now().Format("15:04:05"))
	str += fmt.Sprintf("Role: %s\n\n", role)
	str += "Controls:\n"
	if m.isAdmin {
		str += "• Up/Down: change text color\n"
		str += "• Left/Right: change background color\n"
	} else {
		str += "• Colors are set globally by an admin\n"
	}
	str += "• 'q' to exit"

	return style.Render(str)
}
