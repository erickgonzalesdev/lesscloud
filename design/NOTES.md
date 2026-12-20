# lesscloud panel

The panel is the Cloud OS shell. It uses the lessweb baseline: system sans, Georgia only if a document needs it, lessweb tokens, HTMX on server-rendered HTML.

## Path

A page's address is its path. The header is that path and the only menu.

- `/` is the instance. The wordmark is the current place. The directory is Apps, Storage, and Network.
- `/apps` is `lesscloud / Apps`.
- `/apps/lessorg` is `lesscloud / Apps / lessorg`.
- `/storage` and `/network` are the same shape.

There is no second row of section links. To change branch, use the path or the directory on `/`.

## Data

The overview, storage, and network pages read the live Linux host. They do not invent pools or graphs. Apps come from `storage/apps.json`. A health probe is a short GET to the app's health path.

## Later

Start, stop, logs, identity, and deploy earn a place when they do the work. Until then the panel observes.
