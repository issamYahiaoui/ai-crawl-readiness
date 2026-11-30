# Spec: ai-crawl-readiness

Read `STANDARDS.md` first; it applies to everything here.

## `ai-crawl-readiness` — 🚪 Open Door

**Pitch.** Can AI crawlers and answer engines actually read your site? One binary, one score, with evidence.

**Why it exists.** A side project outside the chain. Several tiny tools exist, none with
traction; none is a single binary plus an Action that measures how much of the page text is
present without JavaScript. Low moat; kept small on purpose.

**Stack.** Go, single static binary, GitHub Action.

**Scope.**
- `crawl-ready <url>`: checks with pass, warn or fail and the evidence found: `robots.txt` rules per named AI crawler, sitemap, measured share of text in raw HTML, JSON-LD, `llms.txt`, question-style headings, visible dates.
- Weighted score; terminal, JSON and self-contained HTML reports.
- Refuses private and internal addresses.
- GitHub Action that fails a build below a configurable score.

**Acceptance.** Fixture sites served locally in tests for each check. README compares honestly with the existing tools.

**Milestones**
- [ ] M1 Fetcher with address guard, robots and sitemap checks, CI
- [ ] M2 Raw-HTML text share, JSON-LD, `llms.txt`, headings and dates checks; scoring
- [ ] M3 Reports, GitHub Action, README, logo and banner
