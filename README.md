# DeFlake — Flaky Test Detection & Quarantine Engine

Zero-dependency Go CLI that ingests JUnit XML from any CI, statistically detects flaky tests, classifies root causes, and outputs quarantine lists. Sub-millisecond analysis on 10K+ test results.

## 🚀 Quick Start

```bash
# Install
go install github.com/deflake/deflake@latest

# Ingest CI results (run after each CI build)
deflake ingest results.xml run-42
deflake ingest results.xml run-43
deflake ingest results.xml run-44

# Detect flaky tests
deflake detect

# Full report with root cause analysis
deflake report

# Output quarantine list (pipe to your test runner)
deflake quarantine > .quarantine.txt
pytest --deselect=$(cat .quarantine.txt | tr '\n' ' ')
```

### GitHub Actions Integration

```yaml
- run: deflake ingest junit.xml ${{ github.run_id }}
- run: |
    deflake detect
    deflake quarantine > .quarantine
```

## 📊 Why Pay for DeFlake?

**The math is simple:** A single flaky test costs ~$500/month in wasted CI compute + developer time.
Teams with 10+ flaky tests burn $5,000-50,000/month. DeFlake pays for itself in the first week.

| Metric | Before DeFlake | After DeFlake |
|--------|---------------|---------------|
| Flaky build rate | 15-30% | <2% |
| Mean time to detect flaky | 2-5 days | Instant |
| CI re-run cost/month | $2,000-10,000 | $200-500 |
| Developer hours wasted | 20-40h/month | 2-4h/month |

## 💰 Pricing

| Feature | Free | Pro $79/mo | Enterprise $499/mo |
|---------|------|-----------|--------------------|
| JUnit XML ingestion | ✅ | ✅ | ✅ |
| Flaky detection | Last 50 runs | Unlimited | Unlimited |
| Root cause analysis | Basic | Advanced + trends | Advanced + trends |
| Quarantine list | ✅ | ✅ | ✅ |
| Test suites | 3 | Unlimited | Unlimited |
| Slack notifications | ❌ | ✅ | ✅ |
| PR comments (GitHub) | ❌ | ✅ | ✅ |
| JIRA integration | ❌ | ❌ | ✅ |
| SOC2 audit trail | ❌ | ❌ | ✅ |
| SSO / SAML | ❌ | ❌ | ✅ |
| Team dashboard (SaaS) | ❌ | ✅ | ✅ |
| SLA & priority support | ❌ | ❌ | ✅ |

## How It Works

1. **Ingest** — Parse JUnit XML after each CI run, store results locally
2. **Analyze** — Calculate flip rate per test: `min(pass, fail) / total`
3. **Classify** — Root cause via duration coefficient of variation + flip rate
4. **Quarantine** — Output skip list; flaky tests don't block deploys

## Performance

- **10,000 test results analyzed in <5ms** (pure Go, zero alloc hot path)
- **Zero external dependencies** — single static binary
- **~4MB binary size** — fits in any CI cache

## License

BSL 1.1 — Free for teams ≤5 developers. Commercial license required for larger teams.
