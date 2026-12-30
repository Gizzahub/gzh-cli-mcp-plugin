# CLI output v2

The document commands are `version`, `list`, `server status`, `server info`, `search`,
`info`, `config show`, `config paths`, and `config validate`. They support text,
JSON and YAML. Groups, help, completion and configuration mutations use text.
Errors return a nonzero exit code. Validation reports failed checks before returning
an error. Diagnostics go to stderr. Use `--quiet` without `--verbose` or `--debug`.

Explicit options take precedence over `GZH_OUTPUT` (text, json, yaml or llm),
then core agent detection and the text default. Use `-o json`, `--format json`
or `--json` for full pretty JSON. Add `--compact` for one line. Use `--summary`
for pretty summary JSON and `--llm` for compact summary JSON. `--json --llm`
selects full pretty JSON. Use `--full` or `--pretty` to override the corresponding
preset axis. Contradictory options fail before execution.

`list --summary --max-rows 5` limits display after filtering. The default summary
limit is 20. The report includes total and omitted counts. Server reports omit
URLs, arguments and headers. Full reports include the source path. Validation
summaries keep warnings, failures and aggregate counts. Discovery summaries
retain package identities and versions.

## Migrating callers

- `config export --output-file backup.json` replaces `config export -o backup.json`
  and `--output backup.json`. The file remains importable. Bare export writes the
  importable payload to stdout, even in an agent session. Treat it as sensitive.
  Explicit JSON or YAML output selects a terminal report containing only the server
  count and destination. To retain the payload, pass `--output-file`.
- Use `remove --force` instead of `remove -f`.
- Use `config validate --details` for the former `--verbose` validation results.
  `-v` and `--verbose` now select diagnostics.
