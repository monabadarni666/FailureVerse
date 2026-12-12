package main

import (
	"reflect"
	"testing"
)

func TestComparisonScenarios(t *testing.T) {
	for _, name := range modes {
		t.Run(name, func(t *testing.T) {
			a, err := compare(name, 42, false)
			if err != nil {
				t.Fatal(err)
			}
			b, err := compare(name, 42, false)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, b) {
				t.Fatal("comparison is not deterministic")
			}
			x, y := a.Without.Summary, a.With.Summary
			if x.Arrived != y.Arrived || x.Incomplete != 0 || y.Incomplete != 0 || x.PendingEvents != 0 || y.PendingEvents != 0 || x.Arrived != x.Successful+x.Unsuccessful || y.Arrived != y.Successful+y.Unsuccessful {
				t.Fatalf("invalid comparison: %+v %+v", x, y)
			}
			switch name {
			case "retry":
				if y.RetryAttempts == 0 || y.Successful <= x.Successful {
					t.Fatal("retry demo did not show recovery")
				}
			case "circuit":
				if y.CircuitRejected == 0 {
					t.Fatal("circuit did not reject")
				}
			case "rate":
				if y.RateRejected == 0 {
					t.Fatal("rate limiter did not reject")
				}
			case "replica":
				if y.Successful <= x.Successful {
					t.Fatal("replica demo did not show failover")
				}
			}
		})
	}
	if _, err := compare("invalid", 42, true); err == nil {
		t.Fatal("invalid scenario accepted")
	}
}
