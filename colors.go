package main

import (
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var palette = []lipgloss.Color{
	lipgloss.Color("2"), lipgloss.Color("4"), lipgloss.Color("5"),
	lipgloss.Color("6"), lipgloss.Color("7"), lipgloss.Color("11"), lipgloss.Color("9"),
}

type colorChangedMsg struct{ fg, bg int }

type globalColorState struct {
	mu          sync.RWMutex
	fg, bg      int
	subscribers map[string]chan colorChangedMsg
}

var globalColors = &globalColorState{
	subscribers: make(map[string]chan colorChangedMsg),
}

func (g *globalColorState) Get() (fg, bg int) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.fg, g.bg
}

func (g *globalColorState) Set(fg, bg int) {
	g.mu.Lock()
	g.fg, g.bg = fg, bg
	subs := make([]chan colorChangedMsg, 0, len(g.subscribers))
	for _, ch := range g.subscribers {
		subs = append(subs, ch)
	}
	g.mu.Unlock()

	msg := colorChangedMsg{fg, bg}
	for _, ch := range subs {
		select {
		case ch <- msg:
		default: // skip slow/disconnected sessions
		}
	}
}

func (g *globalColorState) Subscribe(id string) chan colorChangedMsg {
	ch := make(chan colorChangedMsg, 1)
	g.mu.Lock()
	g.subscribers[id] = ch
	g.mu.Unlock()
	return ch
}

func (g *globalColorState) Unsubscribe(id string) {
	g.mu.Lock()
	delete(g.subscribers, id)
	g.mu.Unlock()
}

// waitForColorChange blocks until a broadcast arrives; used as a tea.Cmd.
func waitForColorChange(ch chan colorChangedMsg) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}
