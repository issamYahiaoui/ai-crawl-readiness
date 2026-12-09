## Open Door: mean 68/100 over 2 of 3 pages

Pages from http://a.test/sitemap.xml.

Lowest 45, 1 not fetched. Audited by open-door/0.0.0 on 2026-01-02 03:04:05 UTC in 30 ms.

| Score | Page | Pass | Warn | Fail |
|---:|---|---:|---:|---:|
| 45 | http://a.test/ | 0 | 1 | 1 |
| 90 | http://a.test/b | 0 | 1 | 1 |

### Pages not fetched

- http://a.test/\<c\>: timeout

### 45/100 for http://a.test/

| Check | Status | Weight | Summary |
|---|---|---:|---|
| Sitemap | warn | 10 | s |
| JSON-LD | fail | 10 | f |

#### Evidence

**Sitemap** (warn)

- \<script\>alert(1)\</script\>

**JSON-LD** (fail)

- none recorded

### 90/100 for http://a.test/b

| Check | Status | Weight | Summary |
|---|---|---:|---|
| Sitemap | warn | 10 | s |
| JSON-LD | fail | 10 | f |

#### Evidence

**Sitemap** (warn)

- \<script\>alert(1)\</script\>

**JSON-LD** (fail)

- none recorded
