package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render
	doneStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")).Bold(true).Render
	titleStyleUI = lipgloss.NewStyle().Foreground(lipgloss.Color("#00ADD8")).Bold(true).Render
)

type ProgressModel struct {
	progress  progress.Model
	total     int
	completed int
	title     string
	startTime time.Time
	quitting  bool
}

// ProgressUpdateMsg est envoyé pour mettre à jour l'état d'avancement
type ProgressUpdateMsg struct {
	Completed int
}

func NewProgressModel(total int, title string) ProgressModel {
	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(60),
	)
	return ProgressModel{
		progress:  p,
		total:     total,
		completed: 0,
		title:     title,
		startTime: time.Now(),
	}
}

func (m ProgressModel) Init() tea.Cmd {
	return nil
}

func (m ProgressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil

	case ProgressUpdateMsg:
		m.completed = msg.Completed

		// On calcule le pourcentage pour mettre à jour l'animation de la barre
		pct := float64(m.completed) / float64(m.total)

		// Si terminé, on prépare la sortie
		if m.completed >= m.total {
			m.quitting = true
			// On met à jour une dernière fois la barre avant de quitter
			return m, tea.Batch(m.progress.SetPercent(1.0), tea.Quit)
		}

		return m, m.progress.SetPercent(pct)

	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd

	default:
		return m, nil
	}
}

func (m ProgressModel) View() string {
	if m.quitting && m.completed >= m.total {
		return doneStyle(fmt.Sprintf("\n✨ %s: Done! (%d/%d PRs processed)\n", m.title, m.completed, m.total))
	}

	elapsed := time.Since(m.startTime).Round(time.Second)

	// Calcul de l'ETA (Temps restant estimé)
	etaStr := "Estimating..."
	if m.completed > 0 {
		perItem := elapsed / time.Duration(m.completed)
		remaining := time.Duration(m.total-m.completed) * perItem
		etaStr = remaining.Round(time.Second).String()
	}

	progressBar := m.progress.View()

	stats := fmt.Sprintf("Progress: %d/%d • %s elapsed • ETA: %s",
		m.completed, m.total,
		elapsed,
		etaStr)

	return lipgloss.JoinVertical(lipgloss.Left,
		"\n"+titleStyleUI(m.title),
		"",
		progressBar,
		"",
		helpStyle(stats),
		"\n"+helpStyle("Press Ctrl+C to stop"),
	)
}

// ShowProgress initialise et lance l'affichage de la barre de progression
func ShowProgress(total int, title string, updateChan chan int) {
	if total == 0 {
		return
	}

	m := NewProgressModel(total, title)
	p := tea.NewProgram(m)

	// Goroutine pour écouter les mises à jour depuis le processeur
	go func() {
		for {
			completed, ok := <-updateChan
			if !ok {
				break
			}
			p.Send(ProgressUpdateMsg{Completed: completed})
		}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error showing progress: %v\n", err)
	}
}
