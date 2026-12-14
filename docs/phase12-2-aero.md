# Phase 12.2 — Final Aero redesign

A shared, light-only CSS layer for the existing eleven workspace screens. It follows the original stylesheet and uses scoped selectors to override lazy-loaded Intelligence and Lab styles. No simulation, API, persistence, routing or data changes. No third-party assets or new dependencies.

Palette: Ice Blue #E4F7FF, Sky Blue #38BDF8, Ocean #007AC8, Lime #52D447, Pearl #FFFFFF. Text and interactive controls use darker accessible variants. Optical highlights and shadows convey depth; the decorative aurora entrance animation ends in 3.6 seconds. Existing replay-driven service and edge animations are preserved; reduced-motion preferences disable them. Existing semantic markup and status labels are preserved. This is a CSS redesign, not a new chart library or a true 3D renderer.

## Acceptance

Run `bash scripts/phase12-2-validate.sh` with the workspace stopped; it reuses the established regression suite. Then `bash scripts/phase12-1-start.sh` and, in another terminal, `python3 -u scripts/phase12-1-smoke.py` (no --run). Review all eleven pages at desktop, tablet and 390px widths, keyboard focus and skip link, reduced motion, visible labels, graph controls, real comparisons, trace drill-down, and intelligence actions. Tables may scroll within their containers. Record any clipping or contrast problems. This is not a full WCAG certification; formal E2E and performance testing remain Phase 12.6.

The installer is limited to base commit 44faac6 and a clean working tree, backs up main.tsx and README outside the repo, and adds one CSS import, updates the visible phase label, and adds a README progress line. Rollback before commit: use the installer backup copies for main.tsx and README and remove only the three new files, after reviewing any subsequent edits. No Docker state is changed during installation.
