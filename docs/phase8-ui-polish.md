# Phase 8 — UI polish and optimization

This update preserves the existing Go API, database, environment, Vitest upgrade and lockfile. It uses no additional npm dependencies. The visual design is an English, light-mode Modern Frutiger Aero / Aqua / Aurora interpretation with CSS gradients, glass panels, responsive layouts, status labels and reduced-motion support.

## Implementation
- KPI ratio bars use actual reported rates. Throughput mini-bars count completed root calls in equally sized virtual-time buckets (not a measured throughput trend). P50/P99 labels use the same stored latency distribution as P95. Missing metrics remain undefined.
- Dashboard fault markers are selected from recorded events and link directly to the corresponding event-step cursor. Same-time events retain their original ordering. Replay is not live streaming. Animated edges reflect actual dependency arrivals, not invented packets.
- Controlled graph nodes retain measured dimensions reported by React Flow for MiniMap rendering. The MiniMap appearance is adjusted; manual verification with multiple graph sizes is required. Node coordinates remain temporary; no new persistent schema is introduced.
- React.lazy splits the builder, scenario editor, analytics, viewer, comparison, topology and dashboard chart into on-demand modules. Shared dependency chunks are still possible. No arbitrary chunk-warning threshold changes. Inspect actual Vite output; a smaller entry chunk does not imply a smaller total download.
- Both dependency audits are now mandatory in the validation script. An audit failure stops validation; use a targeted update rather than force-upgrading dependencies.

## Local acceptance
Run `bash scripts/phase8-validate.sh` with the frontend and platform stopped and Docker Desktop running. Then start both servers and follow the existing Phase 8 manual acceptance checklist. Also verify: MiniMap nodes visible and pan/zoom works; clicking a dashboard fault marker shows the correct event and service state; KPI graphics correspond to the run; keyboard and reduced motion remain usable; no horizontal page overflow at a narrow viewport. Compare production build output to the original 923.42 kB entry bundle; record actual results, including any large shared chunk warnings. Do not mark Phase 8 complete until local validation and manual acceptance pass. No actual deployment or authentication is introduced.
