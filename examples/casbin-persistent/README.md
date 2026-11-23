# Persistent Casbin policies

This standalone Go example embeds its model and sample policies. The embedded
files are read-only; the live policies are stored in a writable CSV file or
an existing PostgreSQL database. The example uses Casbin v3 and Go 1.24+.

Run these commands from this directory. Flags must appear before the command.

## File backend

```powershell
go run . -file policy.csv seed
go run . -file policy.csv list
go run . -file policy.csv objects alice
go run . -file policy.csv add alice data3 write
go run . -file policy.csv list
go run . -file policy.csv remove alice data3 write
go run . -file policy.csv list
go test ./...
```

The file is created empty if it does not exist. `seed` explicitly adds the
embedded sample policies, including Alice's `admin` role. It can be repeated:
existing rules are not duplicated. Removing a seed policy stays effective on
restart unless you run `seed` again. `objects` includes objects inherited
through roles.

The file adapter does not persist individual modifications. This example
disables AutoSave and calls `SavePolicy` after changes; it rewrites the whole
file. Do not run multiple file-backend commands concurrently against the same
file: their writes can overwrite each other. Use an appropriately protected
directory and back up policies as needed.

## PostgreSQL backend

Provide a connection string for an **existing database** using an environment
variable. The database user needs permission to create and modify the
`casbin_rule` table. Supply credentials securely for your environment; do not
commit them. The adapter creates the table if necessary.

```powershell
# Set CASBIN_DATABASE_URL to your PostgreSQL connection string first.
go run . -backend postgres seed
go run . -backend postgres list
go run . -backend postgres objects alice
go run . -backend postgres add alice data3 write
go run . -backend postgres list
go run . -backend postgres remove alice data3 write
go run . -backend postgres list
```

For example, the connection string has the form
`host=localhost port=5432 user=YOUR_USER dbname=YOUR_DB sslmode=verify-full`;
configure authentication and TLS for your server. Use a disposable database
for this demonstration: `seed`, `add`, and `remove` change its policies.

The PostgreSQL adapter saves individual additions and removals using AutoSave.
Each CLI invocation reloads the policies from the database. A long-running
process has its own in-memory policy copy; synchronize or reload it when other
processes make changes. `seed` is not a transaction: a failure may leave some
seed rules saved. Never call `SavePolicy` on an out-of-date enforcer to merge
other processes' changes, since it replaces the stored policy set.

To run the PostgreSQL integration test, set `CASBIN_TEST_DATABASE_URL` to an
existing test database and run `go test ./...`. The test creates a uniquely
named policy and removes it afterward; the adapter may create `casbin_rule`.
