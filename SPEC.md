# CalDAV CLI Specification

This is a CalDAV client that supports any number of CalDAV .ical feeds.

- The user supplies URLs in an environment variable CALDAV_SERVERS, with form name=url,name=url.
- Events are cached in an SQLite cache.
- A `sync` command fetches events, up to 60 days into the future (configurable in envars). It is
  meant to be run from an external timer, such as a cron job or Kubernetes CronJob.
- An `events [--days N] [--json]` command prints the cached events, defaulting to 14 days.
