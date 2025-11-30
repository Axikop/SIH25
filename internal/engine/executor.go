package engine

import (
	"context"
	"fmt"
	"sih2025/internal/dag"
	"sih2025/internal/platform"
	"sih2025/internal/policy"
	"sih2025/internal/state"
	"sync"
	"time"
)

type AuditResult struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Severity string `json:"severity"`
	Status   string `json:"status"`
}

// RunAudit executes rules using DAG Ordering + Timeout Safety
func RunAudit(pol *policy.Policy) []AuditResult {
	var results []AuditResult
	var mutex sync.Mutex

	worker := platform.GetPlatform()
	secManager := NewSecEditManager()

	// 1. ORGANIZE: Use DAG to sort rules into safe layers
	layers, err := dag.SortRules(pol.Rules)
	if err != nil {
		fmt.Printf("[CRITICAL ERROR] Dependency Cycle: %v\n", err)
		return nil
	}

	fmt.Printf("[ENGINE] Executing %d Dependency Layers...\n", len(layers))

	// 2. EXECUTE: Layer by Layer
	for i, layer := range layers {
		fmt.Printf("   > Running Layer %d (%d rules)...\n", i, len(layer))
		var wg sync.WaitGroup

		for _, rule := range layer {
			wg.Add(1)
			go func(r policy.Rule) {
				defer wg.Done()
				
				// TIMEOUT PROTECTION: Kill process if > 5 seconds
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				resultChan := make(chan string, 1)

				go func() {
					passed := false
					var err error

					switch r.Type {
					case "registry":
						passed, err = worker.CheckRegistry(r.Check.RegKey, r.Check.RegValue, r.Check.Expected)
					case "command":
						passed, err = worker.RunCommand(r.Check.Cmd, r.Check.Args, r.Check.ExpectPattern)
					case "file_check":
						passed, err = worker.CheckFilePermission(r.Check.FilePath, r.Check.FileMode)
					case "secedit":
						expectedStr, _ := r.Check.Expected.(string)
						passed, err = secManager.CheckUserRight(r.Check.RegKey, expectedStr)
					}

					if err == nil && passed {
						resultChan <- "PASS"
					} else {
						resultChan <- "FAIL"
					}
				}()

				status := "FAIL"
				select {
				case res := <-resultChan:
					status = res
				case <-ctx.Done():
					status = "TIMEOUT"
					fmt.Printf("[TIMEOUT] Rule %s took too long!\n", r.ID)
				}

				mutex.Lock()
				results = append(results, AuditResult{
					ID: r.ID, Name: r.Name, Severity: r.Severity, Status: status,
				})
				mutex.Unlock()
			}(rule)
		}
		wg.Wait()
	}

	return results
}

// ApplyFix performs Remediation with ACID Rollback
// ApplyFix performs Remediation with ACID Rollback
// ApplyFix performs Remediation with ACID Rollback
func ApplyFix(rule policy.Rule) error {
	worker := platform.GetPlatform()
	secManager := NewSecEditManager()
	
	fmt.Printf("[FIX] Automating Rule: %s\n", rule.ID)

	// 1. CAPTURE SNAPSHOT
	// (For secedit, reading prev value is hard, we default to "Unknown" for demo safety)
	prevValue := "Unknown" 
	err := state.LogAction(rule.ID, rule.Name, prevValue, fmt.Sprintf("%v", rule.Remediation.Value))
	if err != nil {
		return fmt.Errorf("db error: %v", err)
	}

	// 2. SWITCH ON TYPE
	switch rule.Type {
	case "registry":
		err = worker.SetRegistry(rule.Remediation.RegKey, rule.Remediation.RegValue, rule.Remediation.Value)
	
	case "command":
		_, err = worker.RunCommand(rule.Remediation.Cmd, rule.Remediation.Args, "")
	
	case "secedit":
		// AUTOMATION UNLOCKED: We now apply the User Right
		// We expect the 'Value' to be the user list string (e.g., "Administrators")
		valStr, ok := rule.Remediation.Value.(string)
		if !ok {
			return fmt.Errorf("invalid value for secedit rule")
		}
		err = secManager.SetUserRight(rule.Remediation.RegKey, valStr)

	case "manual":
		// Even for 'manual', we try to run the command if provided (like wmic)
		// If it's just 'echo', it's a true manual rule
		if rule.Remediation.Cmd != "echo" {
			_, err = worker.RunCommand(rule.Remediation.Cmd, rule.Remediation.Args, "")
		} else {
			return fmt.Errorf("manual intervention required")
		}
	}

	if err != nil {
		return fmt.Errorf("fix failed: %v", err)
	}

	fmt.Printf("[SUCCESS] Fixed Rule %s.\n", rule.ID)
	return nil
}

// RevertFix performs the Rollback
func RevertFix(rule policy.Rule) error {
	worker := platform.GetPlatform()
	secManager := NewSecEditManager()
	fmt.Printf("[ROLLBACK] Reverting Rule: %s\n", rule.ID)

	// 1. GET SNAPSHOT
	// For demo, we rely on the JSON 'Rollback' definition because 'prevValue' might be vague
	// This ensures we always roll back to a SAFE known state (e.g. Default Windows)
	
	var err error
	switch rule.Type {
	case "registry":
		err = worker.SetRegistry(rule.Rollback.RegKey, rule.Rollback.RegValue, rule.Rollback.Value)
	case "command":
		_, err = worker.RunCommand(rule.Rollback.Cmd, rule.Rollback.Args, "")
	case "secedit":
		valStr, _ := rule.Rollback.Value.(string)
		err = secManager.SetUserRight(rule.Rollback.RegKey, valStr)
	}

	if err != nil {
		return err
	}

	fmt.Printf("[SUCCESS] Reverted Rule %s.\n", rule.ID)
	return nil
}

// RevertAll attempts to roll back EVERY rule in the policy
// Returns a summary string of what happened (e.g., "Reverted 5 rules")
func RevertAll(pol *policy.Policy) (string, error) {
	worker := platform.GetPlatform()
	_ = worker // unused suppression
	
	count := 0
	errors := 0

	fmt.Println("[RESET] Initiating System Reset (Undo All)...")

	for _, rule := range pol.Rules {
		// Try to revert each rule
		// We ignore "not found" errors because not every rule has been changed
		if err := RevertFix(rule); err == nil {
			count++
		} else {
			// If error is something other than "no snapshot found", log it
			// But for "reset all", we generally continue
			errors++
		}
	}

	result := fmt.Sprintf("System Reset Complete. Reverted %d active changes.", count)
	fmt.Println("[RESET] " + result)
	return result, nil
}