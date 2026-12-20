# Demo recording guide (approximately 4 minutes)

Goal: demonstrate the engineering problem, the actual application, the observed evidence and the boundary between the static portfolio and the local tools. This is a recording plan and narration, **not** a claim that a video has already been recorded.

## Preparation

- Use the isolated synthetic demo described in [setup and operations](setup-and-operations.md). Run the existing API smoke first to seed the deterministic example.
- Sign in before recording; never capture the password dialog, .env files, shell history, downloads or private data. Close unrelated windows and notifications.
- Open the public portfolio and the authenticated local demo in separate tabs; use normal screen resolution with readable text. Keep the demo seeded scenario ready.
- On macOS press **Command + Shift + 5**, choose Record Selected Portion (or Entire Screen only if safe), use Options to select a microphone if desired and a local Save To folder, and start recording.
- Stop from the menu bar. Save privately as `FailureVerse-Demo.mov` or export to MP4 if your editor supports it. Review before sharing. Do not add the raw recording automatically to Git.
- If the app's live UI is delayed, show the approved screenshots and identify them as recorded evidence instead of pretending a live action succeeded.

## Time-coded walkthrough and suggested English narration

| Time | On screen | Narration / talking point |
| --- | --- | --- |
| 0:00–0:25 | Public portfolio headline, dashboard screenshot | “FailureVerse is a local resilience engineering platform. It connects a seed-based simulator, a controlled HTTP experiment lab and explainable what-if analysis. This public webpage is a static showcase, not a live backend.” |
| 0:25–0:50 | Architecture diagram | “The public portfolio is separate from the password-gated local demo and full local development lab. The demo has its own PostgreSQL database, while the developer workspace can run the real experiment suite.” |
| 0:50–1:25 | Local app: Projects/Architecture Builder and Scenarios | “I model service dependencies, workload and faults, then execute a bounded discrete-event simulation. The service graph and fault controls determine the inputs.” |
| 1:25–1:55 | Simulations / saved run / metrics / replay | “Runs store their inputs and outcome metrics. I can inspect events and compare configurations. Virtual time is useful for repeatable experiments, not a direct production latency prediction.” |
| 1:55–2:35 | Intelligence Center; select the seeded payment outage run, evaluate replica if available | “This baseline has 9 of 12 successful requests. Evaluating an independent payment replica produced 12 of 12 successes in this deterministic example. The variant is ephemeral and the baseline is unchanged. The recommendation is a heuristic hypothesis, not a trained predictor.” |
| 2:35–3:15 | Public experiment replay and local Experiment/Observability Center | “The real synthetic HTTP suite collected 96 correlated request traces and 577 spans across four 24-request cases. Outage and latency had different effects, and retries traded one extra success for increased successful-request P95. These are archived measurements, not live hosted metrics.” |
| 3:15–3:40 | GitHub code and docs, CI workflow | “The project combines Go, React and TypeScript, PostgreSQL, Docker, Python, OTLP, Jaeger, Prometheus and Grafana. CI runs tests, builds and browser smoke. GitHub Pages hosts only the reviewed portfolio.” |
| 3:40–4:00 | Return to portfolio; GitHub link | “FailureVerse demonstrates design, reproducibility, evidence correlation and the trade-offs behind a resilience recommendation. The repository includes the full local demo and documentation.” |

Speak naturally; use the table as prompts, not a rigid script. If using Hebrew narration, preserve the same technical qualifications and figures.

## Sharing checklist

- [ ] The recording file exists and opens.
- [ ] No password, token, environment variable values, raw private logs or personal material is visible.
- [ ] Text is readable; sound (if used) is intelligible.
- [ ] The recording clearly differentiates live local UI from archived public evidence.
- [ ] Any uploaded recording is explicitly approved for public sharing.
- [ ] If an external video URL is added to the README, verify it is accessible first.

The free portfolio does not require a hosted video. Keep a private local copy and share a reviewed clip or link when requested.
