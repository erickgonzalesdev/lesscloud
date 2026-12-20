# lesscloud

**Cloud OS** — a cohesive, minimal web/cloud suite and management panel.

A desktop environment for the self-hosted web. One philosophy, one aesthetic, one way of working across every service that runs on your instance.

## What this is

lesscloud is the umbrella for an all-encompassing self-hosted suite:

- A **management panel** that is a simple, suckless, dwm/vim-like full Cloud OS: TrueNAS / Coolify / Railway / Cockpit / Dockge / homepage / launcher, plus the core system management needed to run the instance (storage, networking, identity, services, monitoring, backups). It is also the deployment surface for Laravel for Go + HTMX + PocketBase web apps.
- A family of tightly integrated applications that share design, interaction patterns, data conventions, and operational model.
- The foundation for building and running your own web — not renting someone else's.

Current and planned apps live here as siblings (or as independent GitHub repos that ship a `docker-compose.yaml` when needed). Improvements to shared pieces flow to everything. The panel is the launcher, status surface, system shell, and deploy target; the apps do the work.

## Included projects (current)

| Project | Role |
|---------|------|
| [lessweb](https://github.com/erickgonzalesdev/lessweb) | Minimal design system, component library, and Go + HTMX starter. The visual and technical baseline. A page's address is its path; the header is the only menu. |
| [lessorg](https://github.com/erickgonzalesdev/lessorg) | Self-hosted org-mode wiki with zoomable hierarchical outline. |
| [website-builder](https://github.com/erickgonzalesdev/website-builder) (Northline) | Developer-first Astro website builder / CMS + IDE. Lean lessweb shell: Sites / Title path, header as only menu, writing looks like reading for content, focused on edit → build → preview. |
| [micro-cloud](https://github.com/erickgonzalesdev/micro-cloud) | Super-minimal ERP/office suite prototype (contacts, documents, invoicing, ledger) on PocketBase + HTMX. |

Future services (mail, files, calendar, identity, etc.) will follow the same rules and integrate through the panel. Apps and services can be plain GitHub repositories that include a `docker-compose.yaml` (or equivalent) when containerization is useful; the panel can discover and launch them. Laravel for Go + HTMX + PocketBase apps are first-class deploy targets.

## Philosophy

- **Tool-like, not product-like.** Fast, quiet, trustworthy. The interface frames the work. Do the task, then stop.
- **Suckless aesthetic.** Typography and whitespace create hierarchy. High contrast, restrained palette, no decoration that does not earn its place. Borders and shadows are rare. One line of chrome, then the work.
- **Progressive enhancement.** Server-rendered HTML is the foundation. HTMX adds interactivity. Works without JavaScript where it matters. Modal keys and commands are progressive, not a second menu.
- **Single process where possible.** Embedded SQLite / PocketBase. Low resource use. Easy to backup (copy a directory). Easy to run.
- **Content and structure first.** Hierarchy, outlines, plain documents, and clear data models over dashboards and chrome. Writing looks like reading for prose.
- **A page's address is its path.** The header is the short tree of where you are and the only menu. A note or site is a child of its collection (`Library / Title`, `Sites / Title`). No second menu. (From werc, via lessweb.)
- **Cohesion across the suite.** Same spacing, same interaction model, same operational patterns. Moving from one app to another should feel like moving between tools on the same desk, not between different products.
- **You own the instance.** Self-hostable. The panel manages what runs on *your* machine/VPS.

See `CONTEXT.md` for the full design and architectural context. See `PROMPT.md` for the text to give preexisting web apps so they know they are now part of lesscloud.

## Repository structure (intended)

```
lesscloud/
├── panel files at the repository root   # Cloud OS management panel
├── apps/                               # suite apps, when they move in
├── core/                               # shared Go module, later
├── CONTEXT.md
├── PROMPT.md
└── README.md
```

The panel currently lives at the repository root so `go run .` matches the other suite apps. The individual apps still live in their own repositories. They will be brought into this monorepo (via move, subtree, or submodule) so shared improvements stay in lockstep, or remain independent repos that expose a `docker-compose.yaml` for the panel to manage.

## Run the panel

Go 1.27 or newer.

```
cp .env.example .env
go run . key:generate
go run .
```

Open http://127.0.0.1:8080. The panel binds to the loopback. `/` is the instance directory: Apps, Storage, and Network. The header is that path and the only menu.

Apps come from `storage/apps.json`. Each entry is observed with a short GET to its health path. Storage and network are read from this machine.

```
go test ./...
```

## Railway

`railway.json` builds the `Dockerfile` and checks `GET /up`. The container listens on `0.0.0.0` and Railway's `PORT`. Set `APP_KEY`, `APP_ENV=production`, and `APP_DEBUG=false`. The process trusts the generated `*.up.railway.app` name and Railway's health-check host.

The panel has no identity yet. A public Railway URL is reachable by anyone who has it. Use it to test the shell, then put identity in front before it manages a real instance.

## Status

The panel shell is runnable. It shows live instance status and the known suite apps. Start, stop, logs, identity, and deploy come later.

## License

MIT. See `LICENSE`. HTMX remains 0BSD (`public/static/js/htmx.LICENSE.txt`).
