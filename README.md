# lazyPromptDB

A keyboard-driven prompt library with AI classification and natural-language retrieval.

## Run

```sh
go run .
```

Or install with `go install .` and run `lazypromptdb` from your Go bin directory. Requires Go and a C compiler for SQLite.

| Key | Action |
| --- | --- |
| n | Paste a new multiline prompt |
| Ctrl+S | Classify and save, or submit a librarian query |
| / | Ask the librarian to find saved prompts |
| Tab / h / l | Switch panels |
| j / k or arrows | Navigate or scroll |
| y | Copy selected original prompt to clipboard |
| Esc | Cancel input or clear search results |
| q | Quit |

The database defaults to `~/.config/lazypromptdb/prompts.db` on Linux. Override with `LAZYPROMPTDB_DB`.

The AI reads `OPENAI_API_KEY`, `OPENAI_MODEL` and `OPENAI_BASE_URL` from the process environment or the Weather Buddy `.env` at `~/projects/pyProjects/weather_buddy/.env`. Set `LAZYPROMPTDB_ENV` to use a different file. Classification and librarian search send prompt content to the configured AI provider. Browsing and copying saved prompts work locally. Failed AI requests leave input available for retry.
