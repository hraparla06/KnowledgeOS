package scheduler

import (
	"fmt"
	"sort"
)

// Ready validates the dependency graph and returns stages whose parents have succeeded.
// A submitted stage remains submitted until its durable state changes.
func Ready(dependencies map[string][]string, succeeded, submitted map[string]bool) ([]string, error) {
	visiting := make(map[string]bool)
	checked := make(map[string]bool)
	var visit func(string) error
	visit = func(stage string) error {
		if visiting[stage] {
			return fmt.Errorf("dependency cycle at %q", stage)
		}
		if checked[stage] {
			return nil
		}
		parents, exists := dependencies[stage]
		if !exists {
			return fmt.Errorf("unknown dependency %q", stage)
		}
		visiting[stage] = true
		for _, parent := range parents {
			if err := visit(parent); err != nil {
				return err
			}
		}
		delete(visiting, stage)
		checked[stage] = true
		return nil
	}

	ready := []string{}
	for stage, parents := range dependencies {
		if err := visit(stage); err != nil {
			return nil, err
		}
		if succeeded[stage] || submitted[stage] {
			continue
		}
		allSucceeded := true
		for _, parent := range parents {
			allSucceeded = allSucceeded && succeeded[parent]
		}
		if allSucceeded {
			ready = append(ready, stage)
		}
	}
	sort.Strings(ready)
	return ready, nil
}
