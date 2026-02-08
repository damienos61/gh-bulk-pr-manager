package ui

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/olekukonko/tablewriter"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

// UI Styles
var (
	baseStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00ADD8")).
			MarginLeft(1)

	stateOpenStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	stateClosedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	stateDraftStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
)

type model struct {
	table table.Model
	prs   []types.PullRequest
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			if m.table.Cursor() >= 0 && m.table.Cursor() < len(m.prs) {
				pr := m.prs[m.table.Cursor()]
				fmt.Printf("\n📌 Selected: #%d %s\n", pr.Number, pr.Title)
			}
			return m, tea.Quit
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() string {
	return titleStyle.Render("GitHub Bulk PR Manager - Interactive Mode") + "\n" +
		baseStyle.Render(m.table.View()) + "\n " +
		lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("241")).
			Render("↑/↓: Navigate • Enter: Select • q: Quit")
}

// ShowInteractiveTable launches the TUI (BubbleTea)
func ShowInteractiveTable(ctx context.Context, prs []types.PullRequest) error {
	columns := []table.Column{
		{Title: "ID", Width: 6},
		{Title: "Title", Width: 50},
		{Title: "Author", Width: 15},
		{Title: "State", Width: 10},
		{Title: "Labels", Width: 30},
	}

	rows := make([]table.Row, 0, len(prs))
	for _, pr := range prs {
		// Fix: Convert []types.Label to []string
		var labelNames []string
		for _, l := range pr.Labels {
			labelNames = append(labelNames, l.Name)
		}

		rows = append(rows, table.Row{
			fmt.Sprintf("#%d", pr.Number),
			truncate(pr.Title, 47),
			pr.Author,
			strings.ToUpper(pr.State),
			truncate(strings.Join(labelNames, ", "), 27),
		})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(min(15, len(rows)+1)),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("62")).
		Bold(false)
	t.SetStyles(s)

	m := model{table: t, prs: prs}

	p := tea.NewProgram(m, tea.WithContext(ctx))
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

// PrintPRDetails displays full information for a single PR
// Fixes 'undefined: ui.PrintPRDetails' in view.go
func PrintPRDetails(pr *types.PullRequest) {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("PR #%d: %s\n", pr.Number, pr.Title)
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Author:  %s\n", pr.Author)
	fmt.Printf("State:   %s\n", pr.State)
	fmt.Printf("URL:     %s\n", pr.HTMLURL)

	var labelNames []string
	for _, l := range pr.Labels {
		labelNames = append(labelNames, l.Name)
	}
	fmt.Printf("Labels:  %s\n", strings.Join(labelNames, ", "))
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("\n%s\n", pr.Body)
	fmt.Println(strings.Repeat("=", 60))
}

// PrintTable displays a formatted static table in the terminal
func PrintTable(prs []types.PullRequest) {
	if len(prs) == 0 {
		fmt.Println("✨ No PRs found.")
		return
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"#", "Title", "Author", "State", "Labels", "Created"})
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetBorder(false)
	table.SetTablePadding("\t")
	table.SetNoWhiteSpace(true)

	for _, pr := range prs {
		state := strings.ToUpper(pr.State)
		if pr.Draft {
			state = "DRAFT"
		}

		// Fix: Convert types.Label slice to string slice for strings.Join
		var labelNames []string
		for _, l := range pr.Labels {
			labelNames = append(labelNames, l.Name)
		}

		table.Append([]string{
			fmt.Sprintf("#%d", pr.Number),
			truncate(pr.Title, 50),
			pr.Author,
			state,
			truncate(strings.Join(labelNames, ", "), 30),
			pr.CreatedAt.Format("2006-01-02"),
		})
	}

	fmt.Printf("\n📦 Results (%d Pull Requests):\n\n", len(prs))
	table.Render()
	fmt.Println()
}

func truncate(s string, length int) string {
	if len(s) <= length {
		return s
	}
	return s[:length-3] + "..."
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
