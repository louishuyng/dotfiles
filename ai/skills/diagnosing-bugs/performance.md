# Performance

Follow this file for any work about speed or load: `diagnosing-bugs` for the
baseline, `implement` for the proof, the PR for the evidence.

## When to use it

The ticket or bug is about speed or load: a page or endpoint is slow, a
request times out, a job takes too long, a process runs out of memory or CPU,
or a change could make one of these worse (a new query, a loop over records, a
bigger payload). Unit tests cannot prove speed; this proves it with numbers
from the same place before and after.

## Setup

1. Find where the project's numbers live: its observability tool (Grafana,
   Datadog, New Relic, Sentry performance) for deployed environments, a timing
   harness or profiler locally.
2. Name the target before you measure: environment, service, endpoint (the
   route template, not one URL) or page, and the user or account when only
   some are slow. A target is one row of the table in *Evidence*.
3. Pick the metric. Default to p95 latency. Add the error rate for timeouts,
   p50 for "always slow", call count when the fix removes calls, and CPU or
   memory for resource problems. For a page, use web vitals (LCP, INP) and
   page load time. For a mobile app, use time to first render of the screen
   and dropped frames.
4. Pick the window and keep it for both measurements:
   - Production: the same hours of a weekday, at least 24 hours when traffic
     allows. Traffic shape changes latency more than most fixes.
   - Staging or preview: little traffic, so drive the load yourself. Run the
     same steps, as the same user, the same number of times (at least 20),
     and read the numbers for exactly that window.
   - Local: time the request with the same payload, 20 runs, and report the
     median and the slowest. Local numbers show direction, not size.

## Steps

1. **Baseline.** Measure the target before the change, in the environment
   where it is slow. Save the query, the window and the numbers. Keep one slow
   trace: its spans show where the time goes (a database call, a call to
   another service, CPU in the handler).
2. **Find the cost.** In that trace, sort spans by duration. Check the metrics
   of the slow child span, and a CPU profile when the time is in the service's
   own code. For a query, read its plan (`EXPLAIN ANALYZE`, `.explain()`).
3. **Change.** Fix the cause the trace shows, not the first guess.
4. **After.** Measure again with the same query and the same kind of window,
   in each environment the change reaches. Check the error rate and call
   count did not get worse.
5. **Compare.** State the change as numbers and as a percentage. A change
   smaller than the run-to-run noise is not a result; widen the window or add
   runs.

## Evidence

In the PR body, one block per target:

```markdown
### Performance: POST /api/orders/search on staging

| Metric | Before | After | Change |
|---|---|---|---|
| p95 latency | 2.28 s | 0.41 s | -82% |
| p50 latency | 0.90 s | 0.20 s | -78% |
| Error rate | 0.4% | 0.0% | |
| Calls in window | 1,204 | 1,198 | |

- Service `orders`, environment staging, span metrics.
- Before: 2026-12-08 09:00 to 10:00 UTC, release `<tag>`. After: same hours on
  2026-12-09, release `<tag>`.
- Load: 20 runs of the order search as a read-only user.
- [Before](<dashboard link>) · [After](<dashboard link>)
- Slow trace before: [<trace id>](<link>). Same request after: [<trace id>](<link>).
```

- Show the query in a code block when the link alone does not say what was
  measured.
- Add one screenshot of the dashboard panel with both windows when the change
  is over time (a release line on the graph). Follow *Capture* in the
  `implement` skill's [evidence.md](../implement/evidence.md).
- A change you could only measure locally says so, with the local numbers and
  why a deployed environment could not show it.

## Gotchas

- Low-traffic environments: one slow request moves p95, so drive the load
  yourself and read a window you control.
- Metrics count every request. Trace search usually sees sampled traces only,
  so never count requests from traces.
- The first request after a deploy or a scale-up is slow (cold start, cache
  fill). Leave a few minutes before the after window.
- Service and environment names often differ between traces, metrics and
  logs. Check each before you compare.
- Never drive load against production.
