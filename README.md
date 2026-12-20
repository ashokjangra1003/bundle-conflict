# Bundle Conflict

Find Markdown page paths that collide with a directory index in a static site.

**Go 1.22+** · Standard library · Path normalization

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a page and an index. To try your own data, send one JSON object to standard input.

```json
{"files":["guide.md","guide/index.md","file.jpg"]}
```

The result is written to standard output.

```json
{"/guide":["guide.md","guide/index.md"]}
```

## How it works

Provide repository-relative slash-separated paths. Under the sample routing rules, guide.md and guide/index.md both map to /guide. Index files at the root map to /. Exact duplicates are ignored. The model handles lowercase .md files and preserves case elsewhere.

Read [the implementation](routes.go) and [the test cases](routes_test.go) together. The tests also cover a repeated file and an absolute path. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add a language-specific suffix such as .th.md and report per-language conflicts.
