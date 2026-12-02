# URL query parameters to a Go struct and PostgreSQL

This standalone example uses reflection to bind URL query parameters to a
`UserQuery` struct, then queries `sys_users` using that struct. It uses the
standard library plus the project's PostgreSQL driver.

## Run (PowerShell)

From this directory:

```powershell
# Set DATABASE_URL_AC securely to your PostgreSQL connection string first.
go mod download
go run .
```

The database must already contain `sys_users` and the columns used by the example.
This example does not create tables or modify data. It requires `DATABASE_URL_AC`;
it does not automatically load the project's configuration files.

```powershell
curl.exe "http://127.0.0.1:8085/users?Username=admin&DeptID=7&IsAdmin=true"
```

## How it works

1. `url.ParseQuery(r.URL.RawQuery)` parses the URL parameters, rejecting malformed encoding.
2. `bindQuery(values, &filter)` matches each parameter to its **exact, case-sensitive
   Go field name**. For example, `DeptID=7` sets `filter.DeptID` to a pointer to `int64(7)`.
   Use `Username`, not `username`; struct tags are not used for URL binding.
3. Pointer fields distinguish omitted filters (`nil`) from explicit values such
   as `IsAdmin=false`, `DeptID=0`, or `Username=`. Supported types are `*string`,
   `*int64`, and `*bool`. Unknown names, duplicate parameters, and invalid typed
   values produce HTTP 400. Each bind replaces the destination's contents.
4. `buildUserQuery` uses reflection to read each field's `db` tag as its SQL
   column name. It adds an equality condition for each non-nil tagged field,
   joined with `AND`, in struct declaration order. Column names come only from
   application-defined tags and are quoted as PostgreSQL identifiers; values go
   into `$1`, `$2`, etc. placeholders, never directly into SQL. Missing or empty
   names and `db:"-"` are skipped.
5. `findUsers` executes the query and scans rows into response structs. Nullable
   columns use pointers. No password column is selected or returned.

Available filters: `UserID`, `DeptID`, `Username`, `Email`, `IsAdmin`, `Status`.
No filters returns up to 100 users. Results are ordered by `user_id` and always
limited to 100. An omitted filter does not mean SQL `IS NULL`; NULL filtering
is not implemented in this example.

For another filter, add a supported pointer field to `UserQuery` with a `db`
tag naming its database column. No additional branch in `buildUserQuery` is needed:

```go
DeptID *int64 `db:"dept_id"`
```

The URL still uses `DeptID=7`, while the SQL condition is `"dept_id" = $1`.
The `db` tags control SQL column mapping, not URL binding. The response struct
uses separate `json` tags for JSON output. Keep tagged filter fields as pointers,
and use only real column names, not SQL expressions or comma-separated options,
in `db` tags.

This is a local learning example bound to `127.0.0.1:8085`, **not a production
endpoint**. Add authentication and authorization before exposing user data.

## Test

```powershell
go test .
```

Tests cover binding, invalid input, and parameterized SQL construction without
requiring a running PostgreSQL server.
