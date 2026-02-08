package processor

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

// ExecutionConfig définit les paramètres de sécurité pour le traitement de masse
type ExecutionConfig struct {
	MaxWorkers    int
	RetryAttempts int
	Timeout       time.Duration
	StopOnError   bool
}

// DefaultConfig retourne les paramètres recommandés pour éviter le rate-limiting
func DefaultConfig() ExecutionConfig {
	return ExecutionConfig{
		MaxWorkers:    5,
		RetryAttempts: 3,
		Timeout:       60 * time.Second,
		StopOnError:   false,
	}
}

// ExecutionResult contient les statistiques de l'opération terminée
type ExecutionResult struct {
	Total      int
	Successful int
	Failed     int
	Skipped    int
	Results    []types.Result
}

// ExecuteSafe lance l'exécution des actions avec workers, retries et gestion de contexte
func (e *SafeExecutor) ExecuteSafe(
	parentCtx context.Context,
	prs []types.PullRequest,
	action func(types.PullRequest) error,
	config ExecutionConfig,
) ExecutionResult {
	if e.dryRun {
		return ExecutionResult{
			Total:      len(prs),
			Successful: len(prs),
			Results:    make([]types.Result, 0),
		}
	}

	// Création d'un contexte avec timeout pour l'ensemble de l'opération
	ctx, cancel := context.WithTimeout(parentCtx, config.Timeout)
	defer cancel()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, config.MaxWorkers)
	resultsChan := make(chan types.Result, len(prs))

	var successCount, failCount atomic.Int32

	for _, pr := range prs {
		// Vérification si le contexte a été annulé (ex: StopOnError ou Ctrl+C)
		select {
		case <-ctx.Done():
			failCount.Add(1)
			resultsChan <- types.Result{
				PRNumber: pr.Number,
				Success:  false,
				Error:    ctx.Err(),
			}
			continue
		default:
		}

		wg.Add(1)
		semaphore <- struct{}{} // Acquisition d'un slot de worker

		go func(p types.PullRequest) {
			defer wg.Done()
			defer func() { <-semaphore }() // Libération du slot

			var err error
			// Boucle de retry avec backoff exponentiel
			for attempt := 0; attempt <= config.RetryAttempts; attempt++ {
				if attempt > 0 {
					// Attente exponentielle : 1s, 2s, 4s...
					time.Sleep(time.Duration(1<<uint(attempt-1)) * time.Second)
				}

				err = action(p)
				if err == nil {
					break
				}

				// Si erreur fatale (ex: PR déjà mergée), on ne réessaie pas
				if isFatalError(err) {
					break
				}
			}

			success := err == nil
			if success {
				successCount.Add(1)
			} else {
				failCount.Add(1)
				if config.StopOnError {
					cancel() // Annule toutes les autres goroutines
				}
			}

			resultsChan <- types.Result{
				PRNumber: p.Number,
				Success:  success,
				Error:    err,
			}
		}(pr)
	}

	// Fermeture propre après attente des goroutines
	wg.Wait()
	close(resultsChan)

	// Collecte des résultats
	finalResults := make([]types.Result, 0, len(prs))
	for res := range resultsChan {
		finalResults = append(finalResults, res)
	}

	return ExecutionResult{
		Total:      len(prs),
		Successful: int(successCount.Load()),
		Failed:     int(failCount.Load()),
		Skipped:    len(prs) - int(successCount.Load()+failCount.Load()),
		Results:    finalResults,
	}
}

// PrintSummary affiche un rapport visuel dans le terminal
func (r *ExecutionResult) PrintSummary() {
	fmt.Printf("\n📊 EXECUTION SUMMARY\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("  Total PRs:     %d\n", r.Total)
	fmt.Printf("  ✅ Successful: %d\n", r.Successful)
	fmt.Printf("  ❌ Failed:     %d\n", r.Failed)
	if r.Skipped > 0 {
		fmt.Printf("  ⏭️  Skipped:    %d\n", r.Skipped)
	}
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	if r.Failed > 0 {
		fmt.Println("\n🔍 FAILED DETAILS:")
		for _, result := range r.Results {
			if !result.Success {
				fmt.Printf("  [#%d] Error: %v\n", result.PRNumber, result.Error)
			}
		}
	}
}

// isFatalError identifie les erreurs qui ne méritent pas de retry
func isFatalError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	// Exemples d'erreurs définitives
	return contains(msg, "already merged") || contains(msg, "404 Not Found") || contains(msg, "was not found")
}

func contains(s, substr string) bool {
	return (len(s) >= len(substr)) && (s[0:len(substr)] == substr || s[len(s)-len(substr):] == substr)
}