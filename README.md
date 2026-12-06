# af

Browse AI safety research on the Alignment Forum.

`af` is a single pure-Go binary. It talks to the Alignment Forum over its
public GraphQL endpoint, shapes the responses into clean records, and pipes
into the rest of your tools. No API key, nothing to run alongside it.

## Install

```bash
go install github.com/tamnd/alignmentforum-cli/cmd/af@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/alignmentforum-cli/releases), or run
the container image:

```bash
docker run --rm ghcr.io/tamnd/af:latest --help
```

## Commands

```
af top               top-scored posts from the last 30 days
af new               most recently published posts
af best              best posts of all time
af search <query>    full-text search over posts
af post <id>         single post by internal ID
af user <slug>       user profile and stats
af tags              curated AI safety research tags
af version           version information
```

### Flags

Every list command accepts:

```
-n, --limit N          number of results (command default if 0)
-o, --output FORMAT    table|json|jsonl|csv|tsv|url|raw (auto on tty)
    --fields a,b,c     select output columns
    --no-header        omit header row in table/csv/tsv
    --template TEXT    Go text/template applied per record
-q, --quiet            suppress progress on stderr
    --delay DURATION   minimum spacing between requests (default 500ms)
    --timeout DURATION per-request timeout (default 30s)
    --retries N        retry attempts on 429/5xx (default 3)
```

## Examples

```bash
# top 10 posts this month as a table
af top -n 10

# search for posts about inner alignment, piped as JSONL
af search "inner alignment" | jq .title

# get a post by ID as JSON
af post YPqN7v4CM44DRHXEM -o json

# a user profile
af user paul-christiano

# all tag URLs, one per line
af tags -o url

# CSV for import
af best -n 50 -o csv > best.csv
```

## Development

```
cmd/af/             thin main, wires cli.Root into fang
cli/                cobra command tree
alignmentforum/     library: GraphQL client, data models, wire types
pkg/render/         reflection renderer (table/json/jsonl/csv/tsv/url/raw)
docs/               documentation site
```

```bash
make build      # ./bin/af
make test       # go test -race ./...
make vet        # go vet ./...
```

## Releasing

Push a version tag and GitHub Actions runs GoReleaser, which builds archives,
Linux packages, the multi-arch GHCR image, checksums, SBOMs, and a cosign
signature:

```bash
git tag v0.1.0
git push --tags
```

The Homebrew and Scoop steps self-disable until their tokens exist, so the
first release works with no extra secrets.

## License

Apache-2.0. See [LICENSE](LICENSE).
