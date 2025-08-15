package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type InputOptions struct {
	Message     string
	Default     string
	Placeholder string
	Secret      bool
}

type inputModel struct {
	question     string
	input        string
	secret       bool
	textInput    textinput.Model
	defaultValue string
	placeholder  string
	done         bool
	cancelled    bool
	err          error
}

func (m inputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m inputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.cancelled = true
			return m, tea.Quit
		case tea.KeyEnter:
			m.done = true
			return m, tea.Quit
		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		default:
			m.input += string(msg.Runes)
		}
	}
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m inputModel) View() string {
	var value = m.textInput.View()
	if m.secret {
		value = strings.Repeat("*", len(m.input))
	}
	return fmt.Sprintf("%s\n%s\n\n(esc to quit)", m.question, value)

}

func NewInput(opt InputOptions) (string, error) {
	ti := textinput.New()
	ti.Placeholder = opt.Placeholder
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 20

	m := inputModel{
		question:     opt.Message,
		textInput:    ti,
		secret:       opt.Secret,
		defaultValue: opt.Default,
	}
	n := tea.NewProgram(m)
	res, err := n.Run()
	if err != nil {
		return "", err
	}
	ipm := res.(inputModel)
	if ipm.input == "" {
		return ipm.defaultValue, nil
	}

	return ipm.input, nil
}
