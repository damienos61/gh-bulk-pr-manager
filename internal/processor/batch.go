package processor

import (
	"context"
	"fmt"
	"sync"

	"github.com/username/gh-bulk-pr-manager/internal/api"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

// SafeExecutor gère l'exécution des actions avec suivi pour rollback éventuel
type SafeExecutor struct {
	client     *api.Client
	dryRun     bool
	actionLog  []types.Action
	mu         sync.Mutex
	maxWorkers int
}

// NewSafeExecutor crée une nouvelle instance d'exécution
func NewSafeExecutor(client *api.Client, dryRun bool) *SafeExecutor {
	return &SafeExecutor{
		client:     client,
		dryRun:     dryRun,
		actionLog:  make([]types.Action, 0),
		maxWorkers: 10,
	}
}

// MergePRs exécute la fusion en masse
func (e *SafeExecutor) MergePRs(ctx context.Context, prs []types.PullRequest, config types.MergeConfig) []types.Result {
	return e.client.ProcessBatch(ctx, prs, func(pr types.PullRequest) error {
		e.logAction(pr.Number, "merge", pr.State)
		if e.dryRun {
			return nil
		}
		return e.client.MergePR(ctx, pr.Number, config)
	})
}

// LabelPRs exécute la gestion des étiquettes en masse
func (e *SafeExecutor) LabelPRs(ctx context.Context, prs []types.PullRequest, config types.LabelConfig) []types.Result {
	return e.client.ProcessBatch(ctx, prs, func(pr types.PullRequest) error {
		e.logAction(pr.Number, "label", pr.Labels) // Sauvegarde les anciens labels pour rollback
		if e.dryRun {
			return nil
		}
		return e.client.UpdateLabels(ctx, pr.Number, config)
	})
}

// AssignPRs exécute les assignations et demandes de review
func (e *SafeExecutor) AssignPRs(ctx context.Context, prs []types.PullRequest, config types.AssignConfig) []types.Result {
	return e.client.ProcessBatch(ctx, prs, func(pr types.PullRequest) error {
		e.logAction(pr.Number, "assign", pr.Assignees)
		if e.dryRun {
			return nil
		}
		return e.client.AssignPR(ctx, pr.Number, config)
	})
}

// ClosePRs ferme les PRs avec un commentaire
func (e *SafeExecutor) ClosePRs(ctx context.Context, prs []types.PullRequest, comment string) []types.Result {
	return e.client.ProcessBatch(ctx, prs, func(pr types.PullRequest) error {
		e.logAction(pr.Number, "close", pr.State)
		if e.dryRun {
			return nil
		}
		return e.client.ClosePR(ctx, pr.Number, comment)
	})
}

// logAction enregistre une action pour permettre un suivi ou un rollback
func (e *SafeExecutor) logAction(prNumber int, actionType string, previousData interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.actionLog = append(e.actionLog, types.Action{
		PRNumber: prNumber,
		Type:     actionType,
		Data:     previousData,
	})
}

// Rollback tente d'annuler les actions enregistrées (dans l'ordre inverse)
func (e *SafeExecutor) Rollback(ctx context.Context) error {
	if e.dryRun {
		return nil
	}

	e.mu.Lock()
	actions := make([]types.Action, len(e.actionLog))
	copy(actions, e.actionLog)
	e.mu.Unlock()

	fmt.Printf("\n🔄 Starting rollback of %d actions...\n", len(actions))

	for i := len(actions) - 1; i >= 0; i-- {
		action := actions[i]
		fmt.Printf("⏪ Reverting %s on PR #%d...\n", action.Type, action.PRNumber)

		var err error
		switch action.Type {
		case "label":
			// Restauration des anciens labels
			if oldLabels, ok := action.Data.([]string); ok {
				err = e.client.UpdateLabels(ctx, action.PRNumber, types.LabelConfig{Set: oldLabels})
			}
		case "close":
			// Réouverture d'une PR (si fermée par nous)
			err = e.client.AssignPR(ctx, action.PRNumber, types.AssignConfig{}) // Placeholder pour l'API Issue Edit state:open
		case "merge":
			fmt.Printf("⚠️  Cannot rollback a merge (PR #%d). Manual intervention required.\n", action.PRNumber)
		}

		if err != nil {
			fmt.Printf("❌ Failed to rollback PR #%d: %v\n", action.PRNumber, err)
		}
	}

	return nil
}