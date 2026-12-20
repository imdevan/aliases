package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type filterTestItem struct{ title, desc string }

func (i filterTestItem) Title() string       { return i.title }
func (i filterTestItem) Description() string { return i.desc }
func (i filterTestItem) FilterValue() string { return i.title + " " + i.desc }

func TestSelectedItemHighlightedWhileFiltering(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	theme := Theme{Primary: lipgloss.Color("2"), TextHighlight: lipgloss.Color("11"), DescriptionHighlight: lipgloss.Color("12")}

	for _, spacing := range []string{"compact", "tight", "space", ""} {
		t.Run("spacing "+spacing, func(t *testing.T) {
			delegate := NewListDelegate(theme, ListDelegateOptions{Spacing: spacing})
			items := []list.Item{
				filterTestItem{"alpha", "echo one"},
				filterTestItem{"alpine", "echo two"},
			}
			m := NewListModel(items, delegate, 60, 20, theme)
			m.SetFilteringEnabled(true)
			for _, k := range []tea.KeyMsg{
				{Type: tea.KeyRunes, Runes: []rune("/")},
				{Type: tea.KeyRunes, Runes: []rune("a")},
				{Type: tea.KeyRunes, Runes: []rune("l")},
			} {
				var cmd tea.Cmd
				m, cmd = m.Update(k)
				for cmd != nil {
					msg := cmd()
					if _, ok := msg.(tea.BatchMsg); ok {
						break
					}
					m, cmd = m.Update(msg)
				}
			}
			if m.FilterState() != list.Filtering {
				t.Fatalf("expected Filtering state, got %v", m.FilterState())
			}
			var sel, other strings.Builder
			delegate.Render(&sel, m, 0, m.VisibleItems()[0])
			delegate.Render(&other, m, 1, m.VisibleItems()[1])
			if sel.String() == other.String() || !strings.Contains(sel.String(), "┃") && !strings.Contains(sel.String(), "│") {
				t.Errorf("selected row not highlighted:\nselected=%q\nother=%q", sel.String(), other.String())
			}
		})
	}
}
