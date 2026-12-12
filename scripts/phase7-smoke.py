#!/usr/bin/env python3
"""Exercise the actual HTTP API and verify saved results after a restart."""
import json
import sys
from pathlib import Path
from urllib.request import Request, urlopen

BASE = "http://127.0.0.1:8081"
STATE = Path("backend/tmp/phase7/smoke.json")


def call(path, body=None, expected=200):
    payload = None if body is None else json.dumps(body).encode()
    with urlopen(Request(BASE + path, data=payload,
                         headers={"Content-Type": "application/json"}), timeout=20) as response:
        if response.status != expected:
            raise RuntimeError(f"{path}: unexpected status {response.status}")
        return json.load(response)


def service(name, capacity, queue, processing, dependencies=None):
    return {"id": name, "capacity": capacity, "queue_capacity": queue,
            "processing_ms": processing, "dependencies": dependencies or []}


def create():
    p = call("/api/v1/projects", {"name": "E-commerce resilience demo",
        "description": "Phase 7 live API example", "services": [
            service("gateway", 4, 4, 10, ["order"]),
            service("order", 4, 4, 20, ["payment", "inventory"]),
            service("payment", 2, 2, 100), service("inventory", 2, 2, 30)]}, 201)
    state = {"project_id": p["id"], "runs": []}
    for name, faults, expected in [("Baseline", [], 6), ("Payment outage", [
        {"service_id": "payment", "kind": "OUTAGE", "start_ms": 150, "duration_ms": 250}], 3)]:
        s = call("/api/v1/scenarios", {"project_id": p["id"], "name": name,
            "horizon_ms": 2000, "max_events": 1000, "configuration": {
            "workload": {"entry_service": "gateway", "count": 6, "start_ms": 0,
                         "interval_ms": 100}, "faults": faults}}, 201)
        run = call("/api/v1/simulations", {"scenario_id": s["id"], "seed": 42}, 201)
        b = run["metrics"]["business"]
        if b["successful"] != expected or b["arrived"] != 6:
            raise RuntimeError(f"{name}: unexpected outcome {b}")
        state["runs"].append({"id": run["id"], "scenario_id": s["id"], "metrics": run["metrics"]})
        print(f"PASS: {name}: {b['successful']}/6 successful, run_id={run['id']}")
    STATE.parent.mkdir(parents=True, exist_ok=True)
    STATE.write_text(json.dumps(state, indent=2), encoding="utf-8")
    verify()


def verify():
    state = json.loads(STATE.read_text(encoding="utf-8"))
    p = call(f"/api/v1/projects/{state['project_id']}")
    if len(p["services"]) != 4:
        raise RuntimeError("stored project not found or incorrect")
    for item in state["runs"]:
        prefix = f"/api/v1/simulations/{item['id']}"
        run = call(prefix)
        if run["scenario_id"] != item["scenario_id"] or run["metrics"] != item["metrics"]:
            raise RuntimeError("stored run changed")
        if call(prefix + "/metrics") != item["metrics"]:
            raise RuntimeError("metrics endpoint differs")
        events = call(prefix + "/events")
        if len(events) != item["metrics"]["processed_events"]:
            raise RuntimeError("event count mismatch")
        raw = call(prefix + "/result")
        if raw["seed"] != 42 or raw["events"] != events:
            raise RuntimeError("raw result mismatch")
        history = call(f"/api/v1/simulations?after_id={item['id'] - 1}&limit=1")
        if not history or history[0]["id"] != item["id"]:
            raise RuntimeError("run not present in history")
        print(f"PASS: persisted simulation {item['id']} and metrics/events/history")


if __name__ == "__main__":
    if len(sys.argv) != 2 or sys.argv[1] not in ("create", "verify"):
        raise SystemExit("usage: phase7-smoke.py create|verify")
    (create if sys.argv[1] == "create" else verify)()
