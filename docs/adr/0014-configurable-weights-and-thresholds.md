# 0014. A config file for weights, thresholds and checks

Date: 2026-12-17. Status: accepted. Amends [ADR 0003](0003-checks-weights-and-score.md): the weights there are now defaults.

## Context

The weights of ADR 0003 suit a content page. A documentation site may care more about `llms.txt` than about visible dates; a shop may not want training-crawler policy in its score at all; a site of short landing pages fails the 150-word threshold by design. Without a way to change this, such users either lower `--min-score` until it means nothing or stop using the check in CI.

## Decision

- `--config <file>` (and the Action's `config` input) reads a JSON file with three optional keys: `weights` (per check ID), `thresholds` (the five limits of the text check) and `disable` (check IDs). Keys the file leaves out keep their defaults, so a file states only what it changes.
- The file is strict. Unknown keys, unknown check IDs, wrong types and trailing data are errors, because a typo that silently keeps a default produces a score that looks configured and is not. It is decoded with the standard library's `DisallowUnknownFields`; the rules themselves (ranges, order of thresholds, the sum of weights) live in `domain.Config.Validate`, so the domain owns them and the adapter only reads bytes.
- Once a file sets any weight, the weights of the checks that run must add up to 100, so the score still reads as a percentage and the file is the full statement of the split. A file that only disables checks is allowed without weights: the score is already normalised by the weights present.
- A disabled check is left out of the report and the score, and the report lists it in `disabled_checks` (JSON) and in a line of the text, Markdown and HTML reports. Each check already shows its weight, so a configured score can always be told from a default one.
- The file is not discovered automatically from the working directory. An explicit flag keeps a run reproducible from its command line.
- Disabled checks still fetch what they need (for example `llms.txt`): the requests run in parallel with the page and skipping them would complicate the audit for little time saved.

## Consequences

Scores from different configs are not comparable; the report carries the weights to make that visible. The JSON report gains an optional field, so `schema_version` stays `"1"`. The playground keeps the default config.
