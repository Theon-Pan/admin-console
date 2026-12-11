---
name: create-postgres-table
description: Create a PostgreSQL table based on a MySQL table schema, with user-approved DDL and indexes.
---

# Create a PostgreSQL table from a MySQL table

## Inputs

Read these four named values from the user's request:

- `mysql_url`: connection URL for the source MySQL database.
- `source_table`: name of the source MySQL table.
- `postgres_database`: name of the existing target PostgreSQL database.
- `target_table`: name of the target PostgreSQL table.

Example: `/create-postgres-table mysql_url: <mysql-url>, source_table: users, postgres_database: app, target_table: users`

Ask for any missing values. If an environment variable or another secure credential mechanism is supplied instead of a literal URL, use it without exposing its value. Do not print credentials, include them in generated DDL, or write them to files. Prefer connection methods that do not expose credentials in process arguments. Never copy table data.

## Workflow

1. Connect to the source MySQL database and inspect the source table's schema, including column order, names, types, nullability, defaults, generated columns, primary keys, unique and foreign key constraints, checks, and indexes. Use schema metadata or `SHOW CREATE TABLE`; do not modify the source. If the table cannot be identified unambiguously, ask the user to clarify.
2. Obtain the PostgreSQL connection details from `DATABASE_URL_AC` or the project's configuration if available. If they are missing or insufficient, ask the user for a secure way to provide them. Connect to the existing `postgres_database` rather than creating a database, and verify the connected database name. Ask which target schema to use if it is unclear. If the target table already exists, stop and ask the user how to proceed; do not drop, replace, or alter it automatically.
3. Generate PostgreSQL `CREATE TABLE` DDL for `target_table`. Preserve source column names, naming style, order, and constraints as closely as PostgreSQL allows, except for the table design preferences below. Quote identifiers correctly. Use the column type mapping rules below.

   Translate defaults, auto-increment, generated expressions, and constraints where possible. Explain any semantic differences or unsupported features, including length enforcement, unsigned ranges, collations, foreign key dependencies, and the fact that MySQL `DATETIME` has no time zone while PostgreSQL `TIMESTAMP WITH TIME ZONE` represents an instant. Do not silently drop or change constraints: propose alternatives and ask for decisions when translation is ambiguous or dependencies are missing. Separate source secondary indexes from table constraints; do not automatically add secondary indexes.
4. Show the complete proposed table DDL and its translation notes to the user. Revise it based on feedback and repeat until the user explicitly confirms the table schema. Do not execute it yet.
5. After the user explicitly confirms the table schema, ask how they want to apply the approved schema:
   - Create the table directly in the verified target PostgreSQL database.
   - Add it as a new final migration in `internal/database/migrations.go`.

   Explain that choosing the migration route edits the project source but does not create the table immediately; the migration takes effect when the application runs its migration mechanism. Do not execute SQL or modify the migration file yet. Keep the selected route for the final approval and application steps.
6. Ask which indexes the user wants, including columns or expressions, column order, uniqueness, index method, and any relevant options or predicates. Explain indexes already created by primary key or unique constraints to avoid unintended duplicates. If the user wants no additional indexes, accept that. Show the complete table and index DDL and obtain explicit confirmation of the final SQL before applying it by the selected route. If changes affect the table schema, reconfirm it; if the user has not selected an application route, ask again before proceeding.
7. Apply the explicitly confirmed final SQL using the selected route:
   - For direct database creation, execute the table and index statements in the verified target database, using a transaction where supported. On failure, roll back if possible, report the error and any partial changes, and never report success unless creation succeeds. Verify the table and requested indexes exist.
   - For the migration route, append a new migration function at the end of the `migrations` array in `internal/database/migrations.go`, following the existing migration pattern and preserving all existing entries. Include the confirmed table and index DDL in that migration. Do not execute the DDL directly in PostgreSQL. The migration runner executes each new migration in a transaction; verify the source change and run the narrowest relevant build or test. Report that the table will be created when the migration runs, not that it has already been created. Follow the generated-source attribution requirements below.

   Report the outcome without revealing credentials.
8. Ask whether the user wants to invoke the `create-model` skill. If not, finish. If yes, ask for any required model arguments, including the model name, and invoke `create-model` with the newly created target table name and the model name. Supply named values in Copilot or positional values (table name, then model name) in Claude Code. Before invocation, ensure its configured PostgreSQL connection and schema resolve to the table just created; if the table has only been added as a migration, ensure that migration has run first. If not, ask the user how to make the correct table available and do not generate a model from a different table. Follow that skill's own workflow.

## Table design preferences

- Use an auto-incrementing `id serial` primary key. Keep a separate business identifier, such as `dept_id`, as `bigint NOT NULL UNIQUE` when applicable.
- If a source `AUTO_INCREMENT` column is a business identifier whose value is generated by the application or another system, keep it as `bigint NOT NULL UNIQUE` without a PostgreSQL identity/default, and add the separate `id serial` primary key. If it is unclear whether the target database or application should generate the business identifier, ask the user before choosing. Use a PostgreSQL identity for that column only when the user wants the target database to generate it.
- For a `del_flag` column, use `boolean DEFAULT FALSE`; retain its source nullability unless the user requests otherwise.
- Make `create_by` and `create_time` `NOT NULL` when present.
- Explicitly specify `NULL` or `NOT NULL` for each column. Use uppercase SQL keywords and lowercase type definitions.

Explain these intentional differences from the source, including `serial`'s 32-bit range, and present them for approval. Ask the user how to resolve conflicts or missing business identifiers rather than guessing.

## Generated source attribution

When this workflow generates or modifies source files, add a comment next to each generated section identifying the generation date in `YYYY-MM-DD` format and the exact model name. Use the source language's comment syntax and preserve existing comments and user-written code. Apply this to source generated by the `create-model` skill too. Obtain the date and model from reliable runtime information; if the model name is unavailable, ask the user rather than guessing. Do not expose credentials in comments.

## Column type mapping

| MySQL source type | PostgreSQL target type | Notes |
|---|---|---|
| `CHAR(n)`, `VARCHAR(n)`, `n >= 1` | `TEXT` | Required mapping; length and fixed-width semantics are not enforced automatically. |
| `TINYTEXT`, `TEXT`, `MEDIUMTEXT`, `LONGTEXT` | `TEXT` | Source size limits are not enforced automatically. |
| `TINYINT` | `SMALLINT` | `TINYINT(1)` is not necessarily a boolean; confirm before using `BOOLEAN`. |
| `SMALLINT` | `SMALLINT`; `INTEGER` if unsigned | Preserve source range with checks where needed. |
| `MEDIUMINT` | `INTEGER` | Preserve source range with checks where needed. |
| `INT`, `INTEGER` | `INTEGER`; `BIGINT` if unsigned | Preserve source range with checks where needed. |
| `BIGINT` | `BIGINT`; `NUMERIC(20,0)` if unsigned | Preserve source range with checks where needed. |
| `DECIMAL(p,s)`, `NUMERIC(p,s)` | `NUMERIC(p,s)` | Preserve precision, scale, and unsigned restrictions. |
| `FLOAT` | `REAL` | Review precision and any MySQL-specific modifiers. |
| `DOUBLE` | `DOUBLE PRECISION` | Review precision and any MySQL-specific modifiers. |
| `DATETIME` or `DATETIME(p)` | `TIMESTAMP WITH TIME ZONE` or `TIMESTAMP(p) WITH TIME ZONE` | Required mapping; preserve fractional precision and explain the time-zone semantic change. |
| `TIMESTAMP` or `TIMESTAMP(p)` | `TIMESTAMP WITH TIME ZONE` or `TIMESTAMP(p) WITH TIME ZONE` | Preserve fractional precision; review time-zone and default behavior. |
| `DATE` | `DATE` | MySQL zero dates cannot be represented directly. |
| `TIME` or `TIME(p)` | Decide with the user | MySQL `TIME` can represent durations outside PostgreSQL's time-of-day range; consider `INTERVAL` for durations. |
| `BINARY`, `VARBINARY`, `BLOB` types | `BYTEA` | Review fixed-width padding and source size limits. |
| `JSON` | `JSONB` | Explain differences in representation and behavior. |
| `BIT(n)` | `BIT(n)` | Preserve bit width and review defaults. |
| `ENUM`, `SET`, spatial types, and other types | Decide with the user | Propose an appropriate type and constraints; do not silently discard semantics. |

For integer types, add suitable range checks when needed to preserve MySQL's signed or unsigned range. Discuss any constraint or semantic difference that cannot be preserved exactly.
