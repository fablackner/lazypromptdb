package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type resultMsg struct {
	prompts []Prompt
	err     error
	search  bool
}
type model struct {
	library                   *Library
	agent                     Agent
	all, visible              []Prompt
	categories                []string
	category, selected, focus int
	mode, status              string
	busy                      bool
	input                     textarea.Model
	detail                    viewport.Model
	width, height             int
}

func newModel(l *Library, a Agent, prompts []Prompt) model {
	input := textarea.New()
	input.CharLimit = 0
	input.ShowLineNumbers = false
	m := model{library: l, agent: a, all: prompts, input: input, detail: viewport.New(50, 15), width: 100, height: 28, status: "Ready"}
	m.refresh()
	return m
}
func (m *model) refresh() {
	m.categories = []string{"All prompts"}
	seen := map[string]bool{}
	for _, p := range m.all {
		if !seen[p.Category] {
			m.categories = append(m.categories, p.Category)
			seen[p.Category] = true
		}
	}
	m.category = 0
	m.filter()
}
func (m *model) filter() {
	m.visible = nil
	for _, p := range m.all {
		if m.category == 0 || p.Category == m.categories[m.category] {
			m.visible = append(m.visible, p)
		}
	}
	m.selected = 0
	m.preview()
}
func (m *model) preview() {
	if len(m.visible) == 0 {
		m.detail.SetContent("No prompts here yet.\nPress n to add a prompt.")
		return
	}
	p := m.visible[m.selected]
	m.detail.SetContent(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("117")).Render(p.Title) + "\n\nCategory: " + p.Category + "\nTags: " + p.Tags + "\n\n" + lipgloss.NewStyle().Width(max(1, m.detail.Width)).Render(p.Body))
	m.detail.GotoTop()
}
func (m model) Init() tea.Cmd { return nil }
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.detail.Width = max(10, msg.Width-msg.Width/5-msg.Width/3-9)
		m.detail.Height = max(3, msg.Height-8)
		m.input.SetWidth(max(10, msg.Width-8))
		m.input.SetHeight(max(3, msg.Height-10))
		m.preview()
		return m, nil
	case resultMsg:
		m.busy = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		m.mode = ""
		m.input.Reset()
		if msg.search {
			m.visible = msg.prompts
			m.selected = 0
			m.focus = 1
			m.preview()
			m.status = fmt.Sprintf("Librarian found %d prompts · esc to reset", len(m.visible))
		} else {
			m.all = msg.prompts
			m.refresh()
			m.status = "Prompt classified and saved"
		}
		return m, nil
	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.busy {
			return m, nil
		}
		if m.mode != "" {
			switch key {
			case "esc":
				m.mode = ""
				m.input.Blur()
				m.status = "Cancelled"
				return m, nil
			case "ctrl+s":
				body := m.input.Value()
				if strings.TrimSpace(body) == "" {
					m.status = "Enter some text first"
					return m, nil
				}
				m.busy = true
				m.status = "Waiting for AI librarian…"
				return m, func() tea.Msg {
					if m.mode == "ask" {
						p, e := m.agent.search(body, m.all)
						return resultMsg{p, e, true}
					}
					p, e := m.agent.classify(body, m.all)
					if e == nil {
						e = m.library.save(p)
					}
					if e != nil {
						return resultMsg{err: e}
					}
					all, e := m.library.all()
					return resultMsg{prompts: all, err: e}
				}
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
		switch key {
		case "q":
			return m, tea.Quit
		case "n", "/":
			m.mode = "add"
			if key == "/" {
				m.mode = "ask"
			}
			m.input.Reset()
			m.status = "Ctrl+S submit · Esc cancel"
			return m, m.input.Focus()
		case "esc":
			m.filter()
			m.status = "Ready"
		case "tab", "right", "l":
			m.focus = (m.focus + 1) % 3
		case "shift+tab", "left", "h":
			m.focus = (m.focus + 2) % 3
		case "y":
			if len(m.visible) > 0 {
				if err := clipboard.WriteAll(m.visible[m.selected].Body); err != nil {
					m.status = err.Error()
				} else {
					m.status = "Prompt copied to clipboard"
				}
			}
		case "j", "down", "k", "up":
			delta := 1
			if key == "k" || key == "up" {
				delta = -1
			}
			switch m.focus {
			case 0:
				m.category = max(0, min(len(m.categories)-1, m.category+delta))
				m.filter()
			case 1:
				if len(m.visible) > 0 {
					m.selected = max(0, min(len(m.visible)-1, m.selected+delta))
					m.preview()
				}
			case 2:
				if delta > 0 {
					m.detail.ScrollDown(1)
				} else {
					m.detail.ScrollUp(1)
				}
			}
		default:
			if m.focus == 2 {
				var cmd tea.Cmd
				m.detail, cmd = m.detail.Update(msg)
				return m, cmd
			}
		}
	}
	return m, nil
}
func listView(items []string, selected, height, width int) string {
	start := max(0, selected-height+1)
	end := min(len(items), start+height)
	var lines []string
	for i := start; i < end; i++ {
		s := lipgloss.NewStyle().MaxWidth(max(1, width)).Render(items[i])
		if i == selected {
			s = lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("62")).Width(max(1, width)).Render(s)
		}
		lines = append(lines, s)
	}
	return strings.Join(lines, "\n")
}
func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("117")).Render(" lazyPromptDB ") + lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(fmt.Sprintf(" · %d saved prompts", len(m.all)))
	footer := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).MaxWidth(m.width).Render(m.status) + "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("117")).MaxWidth(m.width).Render("n new  / ask librarian  y copy  tab/h/l panels  j/k move  q quit")
	if m.mode != "" {
		heading := "Paste your prompt"
		if m.mode == "ask" {
			heading = "Ask the librarian what to find"
		}
		return title + "\n\n" + heading + "\n" + m.input.View() + "\n" + footer
	}
	if m.width < 45 || m.height < 12 {
		return title + "\nTerminal too small. Resize to continue.\n" + footer
	}
	h := m.height - 7
	left := max(10, m.width/5-2)
	middle := max(10, m.width/3-2)
	right := max(10, m.width-left-middle-6)
	panel := func(label, body string, w, index int) string {
		color := lipgloss.Color("240")
		if m.focus == index {
			color = lipgloss.Color("117")
		}
		return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Width(w).Height(h).Render(lipgloss.NewStyle().Bold(true).Foreground(color).Render(label) + "\n" + body)
	}
	titles := make([]string, len(m.visible))
	for i, p := range m.visible {
		titles[i] = p.Title
	}
	return title + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, panel("Categories", listView(m.categories, m.category, h-1, left), left, 0), panel("Prompts", listView(titles, m.selected, h-1, middle), middle, 1), panel("Preview", m.detail.View(), right, 2)) + "\n" + footer
}
func main() {
	dir, err := os.UserConfigDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	path := os.Getenv("LAZYPROMPTDB_DB")
	if path == "" {
		path = filepath.Join(dir, "lazypromptdb", "prompts.db")
	}
	l, err := openLibrary(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer l.db.Close()
	prompts, err := l.all()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = tea.NewProgram(newModel(l, loadAgent(), prompts), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
