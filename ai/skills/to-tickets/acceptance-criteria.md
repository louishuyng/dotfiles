# Acceptance criteria that run

Every ticket holds two or three acceptance criteria written as
Given–When–Then. Each one becomes a test in the repo, so an agent can run it on
the laptop and CI runs it on every PR. Tickets built in parallel worktrees then
cannot quietly break behaviour another ticket already shipped.

## Format

```markdown
### AC1: <one-line behaviour>

- **Given** <state before>. Data: <the exact records, ids and fields>.
- **When** <the request or action>: `POST /orders/:id/assign` with body `{ "userId": "u-2" }`.
- **Then** <the response or what the screen shows>: `200` and `{ "assigneeId": "u-2" }`.
- **And** <the side effect>: one `order.assigned` event; the `orders` row has
  `assignee_id = 'u-2'`. Write "none" when there is none.
- **Run:** `pnpm vitest run -t "ABC-123 AC1"`
```

Name the test `ABC-123 AC1: <behaviour>`, with the ticket's own key, so `-t`
(Vitest, Jest), `-k` (pytest) or `--grep` (Playwright) selects it. Test at the
highest seam the repo already has (controller or use case with its in-memory
or container database, a screen-level UI test), not a unit inside it.

## `known_failure`

A criterion the ticket has not made work yet is a test marked as an expected
failure. These runners have it built in, and each fails the run when a marked
test passes:

| Runner | Mark | Docs |
|---|---|---|
| Vitest | `test.fails('ABC-123 AC2: …', …)` | [test.fails](https://vitest.dev/api/#test-fails) |
| Jest | `test.failing('ABC-123 AC2: …', …)` | [test.failing](https://jestjs.io/docs/api#testfailingname-fn-timeout) |
| pytest | `@pytest.mark.xfail(strict=True, reason="known_failure ABC-123")` | [strict xfail](https://docs.pytest.org/en/stable/how-to/skipping.html#strict-parameter) |
| Playwright | `test.fail()` inside the test | [test.fail](https://playwright.dev/docs/api/class-test#test-fail) |
| XCTest | `XCTExpectFailure("known_failure ABC-123")` (strict by default) | [XCTExpectFailure](https://developer.apple.com/documentation/xctest/3727246-xctexpectfailure) |

For a runner without one, skip the test with `known_failure` in the reason,
and say in the PR that it will not turn CI red when it starts to pass.

Put `known_failure` in a comment or reason next to the mark, so
`grep -rn known_failure` lists every open criterion.

So when another PR makes a marked criterion pass, its CI goes red until that
PR removes the mark. Delete a criterion's test only in a PR that also changes
the ticket or design doc and says why.
