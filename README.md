# ctxpack-cli

Packs retrieved snippets into one context block that fits a token budget. Sources are directories of `.md`/`.txt` files or, with `--fetch`, plain HTTP(S) URLs.

## Quick start

```sh
git clone https://github.com/adimikatya/ctxpack-cli
cd ctxpack-cli
go build -o ctxpack .
./ctxpack snippets/ --budget 2048
```

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `--budget` | `2048` | token ceiling for the packed block |
| `--format` | `text` | `text` for a readable block, `json` for the struct |
| `--fetch` | `false` | treat `http(s)://` arguments as remote snippets |

Positional arguments are directories walked recursively. Only `.md` and `.txt` files are read, sorted by relative path.

## Sample run

Input layout:

```
snippets/
  auth.md
  retries.md
```

```
$ ./ctxpack snippets/ --budget 40
## auth.md (18 tokens)

Tokens are minted per session and expire after 15 minutes.

---

## retries.md (12 tokens)

Retry failed calls twice with a short backoff.

used 30 of 40 tokens, 0 snippets omitted
```

## Output format

`--format json` prints `budget`, `used`, `omitted`, and the kept snippets with their token estimates:

```json
{
  "budget": 40,
  "used": 30,
  "omitted": 0,
  "snippets": [
    { "path": "auth.md", "text": "...", "tokens": 18 }
  ]
}
```

Tokens are estimated as one per whitespace-separated word plus one per six characters of that word. It is rough, but stable across runs, so budgets stay comparable between machines.

## Exit codes

- `0` the block was printed
- `1` bad flags, unreadable source, or failed fetch

## Tests

```sh
go test ./...
```
