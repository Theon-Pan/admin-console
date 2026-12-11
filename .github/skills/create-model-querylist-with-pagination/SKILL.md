---
name: create-model-querylist-with-pagination
description: Generate a context-aware, criterion-filtered list query for a model in internal/storage.
---

# Create a Context-Aware Storage List Query

Generate a `Storage` method that queries a model list using optional criteria, request context, and pagination.

## Inputs

Read these named values from the user's request:

- `model_name`: the exact exported Go struct name in `internal/model`.
- `table_name` (optional): the database table if it cannot be identified from existing storage code or migrations.
- `criteria` (optional): fields and matching semantics to support.

Example: `/create-model-querylist-with-pagination model_name: Post`

Ask for `model_name` if it is missing. Inspect existing API and storage code to infer the table and filters. If the table or intended filters remain ambiguous, ask the user instead of guessing or exposing every model field as a filter.

## Workflow

1. Validate `model_name` and inspect its struct in `internal/model`. Find any existing list alias such as `type Posts []*Post`. Search `internal/storage`, API handlers/request types, and database migrations for the model's table, existing query behavior, and intended filters. If the table cannot be determined unambiguously, ask for `table_name`.
2. Match persisted model fields to actual database columns and preserve their order for both the SQL select list and `rows.Scan`. Exclude fields that are not database columns. Determine any required base `WHERE` condition and a deterministic order, preferring the existing resource query and otherwise a unique key. Ask if mappings, filters, or ordering are ambiguous.
3. Define `<Model>QueryCriterion` in package `storage`. Give optional criteria pointer fields and use:
   - `QSP_name` for the request parameter name.
   - `db_column` for the database column and any supported operator.
   - Equality for exact matching; `~~` or `~~*` for substring matching; and `>=`, `<=`, `>`, or `<` for time comparisons, following `BuildWHEREClause` in `internal/storage/storage.go`.

   `BuildWHEREClause` reads the `db_column` tag, not `db_name`. Do not copy the `db_name` tag in `internal/storage/post.go`. Do not invent filter behavior that is unsupported by `BuildWHEREClause`; ask before changing shared query-building behavior.
4. Before editing any source file, show the proposed query logic to the user and obtain explicit confirmation. Include the criterion fields and matching operators, table and selected columns, any base condition, deterministic order, pagination behavior, function signature, and result type. Revise the proposal until the user confirms the logic; do not write code before confirmation.

5. After the logic is confirmed, ask the user whether to:
   - Save the function and criterion type in package `storage`, in a file whose basename matches the Go model source file (for example, `internal/model/post.go` maps to `internal/storage/post.go`); or
   - Finish the flow without changing source code.

   If the user chooses to finish, provide the confirmed logic and make no code changes. If they choose to save, continue only after their answer.

6. Before saving, inspect the target storage file and preserve its existing content. Check for duplicate criterion types or methods; ask how to proceed rather than overwriting or silently renaming them. Follow this signature, using an existing model collection alias when available and otherwise `[]*model.<Model>`:

   ```go
   func (s *Storage) <Models>ByCriterionsContext(
       ctx context.Context,
       queryCriterion *<Model>QueryCriterion,
       page, pageSize uint,
   ) (<model collection>, error)
   ```

   Use the model's exact exported name. Derive the plural method name from an existing collection alias or resource method; do not guess irregular plurals.
7. Follow the established query flow:
   - Initialize an empty result collection.
   - Define an explicit `SELECT` list and `FROM` table; retain any required base condition.
   - Set a deterministic `ORDER BY`.
   - Convert the criterion to `any` and call `BuildQuery` with the criterion, page, page size, and order clause.
   - Propagate `BuildQuery` errors. Execute with `s.db.QueryContext(ctx, *query, args...)`.
   - Log query failures using `slog` without logging criterion values, and return the actual error.
   - Defer `rows.Close()`, scan each row into a `model.<Model>`, append its pointer, and return errors from `Scan` and `rows.Err()`.

   Use parameterized query arguments from `BuildQuery`; do not interpolate criterion values into SQL. Do not return a nil error on query, scan, or row-iteration failure. The reference method `PostsByCriterionsContext` provides the overall layout, but has legacy tag and error-handling mistakes; do not reproduce them.
8. Add the required imports only. Place a nearby comment identifying the generation date (`YYYY-MM-DD`) and exact model name, using the source comment syntax. Obtain the date from reliable runtime information; do not guess it.
9. Format changed Go files with `gofmt` and run the narrowest relevant tests or build checks, normally `go test ./internal/storage`. Report validation failures and summarize the generated method and criterion fields.

Do not modify the model, migrations, database schema, or API handlers unless the user separately requests those changes.
