# CalDAV CLI

A CLI that answers questions about your calendars. It fetches events from any
number of CalDAV servers into a SQLite cache, and prints them for any window.

## Local Development

```sh
CALDAV_SERVERS="personal=https://you:app-password@cal.example.com/dav" \
CACHE_PATH=./caldav.db \
go run ./cmd/caldav-cli sync
```

Or install the CLI:

```sh
go install github.com/wishmatic/caldav-mcp/cmd/caldav-cli@latest
```

It has two subcommands:

- `sync` fetches every server once and exits; run it from a timer to keep the
  cache fresh.
- `events [--days N] [--json]` prints the cached events without a network call.
  It reads only `CACHE_PATH`, defaults to the next 14 days, and `--json` prints
  the window and events as JSON.

`CACHE_PATH` is needed for local use: its default, `/data/caldav.db`, is the
container's volume mount and will not be writable from a working copy.

```sh
docker run --rm -v caldav-cache:/data \
  -e CALDAV_SERVERS="personal=https://you:app-password@cal.example.com/dav" \
  ghcr.io/wishmatic/caldav-mcp:latest sync
```

Use a named volume, as above. A bind mount takes the host directory's ownership,
and the container runs as uid 65532, which has to own the directory to write the
cache in it.

## Configuration

| Variable              | Default           | Meaning                                                                          |
| --------------------- | ----------------- | -------------------------------------------------------------------------------- |
| `CALDAV_SERVERS`      | none, required    | `name=url,name=url`. The name identifies the server in the cache and in results. |
| `CACHE_PATH`          | `/data/caldav.db` | The SQLite file the events are cached in. Set it for a local run.                |
| `SYNC_LOOKAHEAD_DAYS` | `60`              | How far ahead events are fetched.                                                |
| `LOG_LEVEL`           | `info`            | Log level.                                                                       |

Credentials go in the URL, as in the example above. Percent-encode anything
reserved in a password, such as `/` or `#`, as in `https://user:a%2Fb@host/dav`;
`@` and `:` need no encoding.

A URL may be:

- a server root, in which case every calendar the account holds is fetched;
- a single calendar collection;
- a published `.ics` feed, such as a subscription URL from Google Calendar or
  Outlook, which is read with a plain GET. Feeds need no credentials, and a
  secret in the query string is passed through untouched.

The shape is worked out from what the server answers, never from the address: a
feed needs no `.ics` on the end, and may be extensionless, sit behind a
redirect, or carry its token in the query string. A `webcal://` link is read as
`https://`. When a URL turns out to be neither CalDAV nor a feed, the debug log
names the content type it answered with.

## Fetching

A pass fetches every calendar of every server, expands each event's recurrence
rule into individual occurrences inside the lookahead window, and swaps the
result into the cache. Occurrences that have already ended are dropped, so the
cache holds the future and nothing else. `events` reads the cache and never
waits on a CalDAV server.

A feed is downloaded whole on each pass and its occurrences expanded from there,
so a feed spanning years costs one download of it per pass and nothing more.

To keep the cache fresh, run `sync` every so often from a timer of your own,
such as a Kubernetes CronJob or a cron container sharing the cache volume.

## Limitations

- An event's times are expanded in the zone the event names. A rule that crosses
  a daylight saving boundary keeps its wall-clock time, as calendars do.
- Only VEVENTs are fetched; tasks and journal entries are not.
- Results are UTC RFC 3339 timestamps. All-day events keep the date they were
  written with.
- This is, for now, fully vibe-coded for my use.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
