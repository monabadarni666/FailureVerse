package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

func main() {
	seed := flag.Int64("seed", 42, "random seed")
	flag.Parse()
	config := []system.ServiceConfig{
		{ID: "gateway", Capacity: 3, QueueCapacity: 2, ProcessingMS: 10, Dependencies: []string{"order"}},
		{ID: "order", Capacity: 3, QueueCapacity: 2, ProcessingMS: 20, Dependencies: []string{"payment", "inventory"}},
		{ID: "payment", Capacity: 1, QueueCapacity: 1, ProcessingMS: 100},
		{ID: "inventory", Capacity: 2, QueueCapacity: 2, ProcessingMS: 30},
	}
	workload := system.Workload{EntryService: "gateway", Count: 6, IntervalMS: 10}
	result, err := system.Simulate(config, workload, *seed, 1000, 10000)
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		log.Fatal(err)
	}
}
