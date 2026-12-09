package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
)

func main() {
	seed := flag.Int64(
		"seed",
		42,
		"deterministic random seed",
	)

	flag.Parse()

	engine := simulation.NewEngine(*seed)

	events := []simulation.Event{
		{
			Time:      5000,
			Type:      simulation.ServiceRecovered,
			ServiceID: "payment",
		},
		{
			Time:      1000,
			Type:      simulation.RequestArrived,
			ServiceID: "payment",
			RequestID: "req-1",
		},
		{
			Time:      2000,
			Type:      simulation.ServiceFailed,
			ServiceID: "payment",
		},
		{
			Time:      3000,
			Type:      simulation.RequestTimedOut,
			ServiceID: "payment",
			RequestID: "req-2",
		},
	}

	for _, event := range events {
		_, err := engine.Schedule(
			event.Time,
			event.Type,
			event.ServiceID,
			event.RequestID,
		)

		if err != nil {
			log.Fatal(err)
		}
	}

	err := engine.RunUntil(
		5000,
		100,
		func(e *simulation.Engine, event simulation.Event) error {

			if event.Type != simulation.RequestArrived {
				return nil
			}

			delay, err := e.RandomInt(200)

			if err != nil {
				return err
			}

			_, err = e.Schedule(
				e.Now()+100+simulation.Time(delay),
				simulation.RequestCompleted,
				event.ServiceID,
				event.RequestID,
			)

			return err
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	result := struct {
		Seed      int64              `json:"seed"`
		FinalTime simulation.Time    `json:"final_time_ms"`
		Pending   int                `json:"pending_events"`
		Events    []simulation.Event `json:"events"`
	}{
		Seed:      *seed,
		FinalTime: engine.Now(),
		Pending:   engine.Pending(),
		Events:    engine.Log(),
	}

	encoder := json.NewEncoder(os.Stdout)

	encoder.SetIndent("", "  ")

	if err := encoder.Encode(result); err != nil {
		log.Fatal(err)
	}
}
