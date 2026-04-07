# MySQL Optimizer Hint Support (Multi-line Form)

**Date:** 2026-04-07
**Issue:** sqlc-dev/sqlc#4353

## Background

MySQL optimizer hints use `/*+ ... */` syntax and must appear after the initial keyword (SELECT, INSERT, etc.) and before other clauses. Both forms are valid MySQL syntax:

```sql
-- Inline (already works)
SELECT /*+ MAX_EXECUTION_TIME(1000) */ * FROM t1

-- Multi-line (broken)
SELECT
/*+ MAX_EXECUTION_TIME(1000) */
* FROM t1
```

The inline form has always worked because `StripComments` processes lines and only strips lines that start with `/*`. The multi-line form is broken because `/*+ ... */` on its own line matches the block comment pattern and gets stripped.

## Root Cause

`internal/source/code.go` — `StripComments` function (line 117-122):

```go
if strings.HasPrefix(t, "/*") && strings.HasSuffix(t, "*/") {
    t = strings.TrimPrefix(t, "/*")
    t = strings.TrimSuffix(t, "*/")
    comments = append(comments, t)
    continue  // ← optimizer hint line is discarded
}
```

Any line starting with `/*` and ending with `*/` is treated as a comment and removed from the SQL output. This incorrectly strips optimizer hints.

## Design

### Approach

Approach A: recognize `/*+` as an optimizer hint prefix in `StripComments` and preserve those lines as SQL rather than stripping them.

`/*+` is a cross-database convention (MySQL, PostgreSQL with pg_hint_plan), not MySQL-specific, so adding this check to the shared `StripComments` function is appropriate.

### Code Change

**File:** `internal/source/code.go`

```go
if strings.HasPrefix(t, "/*") && strings.HasSuffix(t, "*/") {
    if strings.HasPrefix(t, "/*+") {
        // Optimizer hints (/*+ ... */) must be preserved in the SQL string
        lines = append(lines, t)
        continue
    }
    t = strings.TrimPrefix(t, "/*")
    t = strings.TrimSuffix(t, "*/")
    comments = append(comments, t)
    continue
}
```

### Test

**New directory:** `internal/endtoend/testdata/mysql_optimizer_hint/`

Files:
- `sqlc.yaml` — MySQL engine config
- `schema.sql` — minimal table definition
- `query.sql` — two queries: inline hint and multi-line hint
- `go/query.sql.go` — expected generated Go code with hints preserved

Both query patterns must appear in the expected output SQL strings.

## Out of Scope

- `convertTableOptimizerHint` in `internal/engine/dolphin/convert.go` returns `todo(n)` — this is acceptable because sqlc does not need to understand hint semantics for type inference; the SQL string is sourced directly from the file via `Pluck()`, not from AST conversion.
- Issue comment — handled separately by the team.
