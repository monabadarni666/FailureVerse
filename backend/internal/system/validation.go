package system

import "github.com/monabadarni666/FailureVerse/backend/internal/simulation"

// ValidateScenario checks configuration without executing a simulation.
func ValidateScenario(config []ServiceConfig, scenario Scenario, horizon simulation.Time, budget int) error {
	return validateScenario(config, scenario, horizon, budget)
}
