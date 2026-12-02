---
name: sync-postgres-model
description: Create or update a Go model in internal/model from a specified PostgreSQL table.
---

# Sync a Go model with a PostgreSQL table

## Inputs

Read these named values from the user's request:

- `model_name`: the Go struct name in package `model`, for example `Department`.
- `table_name`: the PostgreSQL table name, optionally schema-qualified, for example `public.sys_departments`.
- `pg_url` (optional): the PostgreSQL connection URL or connection string, or the name of an environment variable or other secure credential source containing it.

Example: `/sync-postgres-model model_name: Department, table_name: public.sys_departments, pg_url: DATABASE_URL_AC`

Ask for a missing `model_name` or `table_name`. Resolve the connection in this order:

1. If `pg_url` is supplied, use it; do not silently substitute another connection if it is invalid or fails.
2. Otherwise, use the nonempty `DATABASE_URL_AC` environment variable.
3. If it is unset or empty, read `DATABASE_URL_AC` from a configuration file in `./conf`, preferring `admin-console.dev.conf` or another `*.dev.conf` file. Parse the project's `KEY=value` format without exposing values. If multiple equally preferred files contain a value, ask the user which to use; otherwise use the single available value.
4. If no value is available, ask the user for a connection URL, connection string, or secure credential source. Do not use a hardcoded default.

Treat all connection values as secrets: do not print them, put them in source files or logs, or expose them in command arguments. Prefer an environment variable or another secure connection mechanism. Do not copy table data.

## Workflow

1. Validate that `model_name` is a valid exported Go type name. Use it exactly; do not silently singularize or rename it. Connect to PostgreSQL using the resolved connection and inspect the named table without modifying the database. Resolve an unqualified table name unambiguously; if multiple schemas contain a matching table, ask which schema to use. Stop and report connection, permission, missing-table, or metadata errors without revealing credentials.
2. Read column names and order, underlying PostgreSQL types, nullability, defaults, identity or serial generation, and primary-key columns from PostgreSQL metadata. Include both timestamp variants. Use parameterized metadata queries or properly quoted identifiers; never interpolate untrusted names into SQL. Distinguish an empty metadata result from a successfully identified table.
3. Search all Go files in `internal/model` for the exact `model_name` declaration. If it exists, inspect the entire containing file and relevant usages before changing it. Preserve unrelated declarations, methods, comments, and user-written fields. Match existing fields to columns using their JSON tags and names; preserve existing field names and JSON tags, including `json:"-"`, when they already represent the same column. Ask the user when a match or a renamed column is ambiguous.
4. Map column types and nullability using the table in `.agents/skills/create-model/SKILL.md`. The mapping table takes precedence over that skill's conflicting general pointer wording. Apply its `TIMESTAMP` mapping to both timestamp with and without time zone; PostgreSQL reports serial columns as their underlying integer types, which have the same mappings. For types not covered by the table, do not guess: explain the type and ask the user to choose a Go representation. Note that the mapping intentionally does not distinguish NULL for some types.
5. If the struct exists, add missing columns and update corresponding field types as needed. Do not remove unmatched fields or change existing public names or tags without asking the user; explain the proposed changes and their compatibility impact. If a changed field affects callers, inspect and update directly dependent code as needed to preserve the intended behavior, asking before making an ambiguous behavioral change. Do not silently overwrite other structs or regenerate request types.
6. If the struct does not exist, create it in `internal/model` in an appropriately named Go file. Before writing, check for a filename collision and preserve any existing file contents. Use exported Go field names derived from the column names, following existing initialism conventions, and JSON tags using the original column names. Detect field-name collisions and ask the user how to resolve them.
7. Add or remove imports as needed, format changed Go files with `gofmt`, and run the smallest relevant Go tests or build checks, including directly affected packages. Report validation failures and any unresolved compatibility issues. Summarize the model changes without exposing the connection URL.

Do not create or modify database migrations as part of this workflow. Generate creation or modification request structs only if the user explicitly asks for them, following the `create-model` skill's conventions.
