# lesscloud — Project Context

You are building a **Cloud OS**: a cohesive, minimal web/cloud suite and the management panel that holds it together.

This is not a collection of unrelated self-hosted tools. It is a single environment — like a desktop environment, but for the server and the web — where every application shares philosophy, aesthetic, interaction model, and operational conventions. The goal is to fix the web by building a better one: one you own, one that is quiet, one that stays out of the way of the work.

## Core Idea

A self-hosted instance runs a **panel** (the Cloud OS shell) plus a set of tightly integrated **apps**. The panel manages the server and the services that live on it. The apps are the tools you use. Moving between them should feel continuous.

The panel is a simple, suckless, dwm/vim-like full Cloud OS. It combines the launcher/homepage role with the system management found in TrueNAS, Coolify, Railway, Cockpit, and Dockge: storage, networking, identity, services, monitoring, backups, and the ability to launch and observe every app. It is also the deployment surface specifically for Laravel for Go + HTMX + PocketBase web apps. It remains quiet and keyboard-first. It is the shell, not a marketing dashboard.

Apps and services can be independent GitHub repositories that include a `docker-compose.yaml` (or equivalent) when containerization is useful. The panel can discover, launch, and manage them. Deep shared-core integration is preferred for first-party apps; a compose file is sufficient for anything that needs to be launched and monitored. Laravel for Go + HTMX + PocketBase apps are first-class deploy targets: the panel understands their layout (single binary or container, `PB_DATA` volume, env vars, health check, domain).

## Philosophy and Methodology (non-negotiable)

1. **Justification** — Every pixel, process, and dependency must earn its place. If it can be removed without harming the task, remove it. Do the task, then stop.
2. **Typographic dominance** — Hierarchy comes from size, weight, and spacing, not from boxes, shadows, icons, or decoration.
3. **Restraint** — High contrast, limited palette. One accent at most, and only when it carries meaning. Prefer near-monochrome. No decoration that does not earn its place. One line of chrome, then the work.
4. **Content and structure first** — The interface frames the work (documents, outlines, sites, contacts, invoices). It does not compete with it. Writing looks like reading for prose.
5. **Progressive enhancement** — Semantic HTML works without JavaScript. HTMX adds interactivity on top. Prefer server-rendered fragments. Modal keys (`:` commands, hints, tabs) are progressive enhancement, not a second menu.
6. **Tool-like, not product-like** — Fast, dense where useful, readable where reading. Keyboard-friendly. No marketing chrome.
7. **Single process / low resource where possible** — Embedded SQLite or PocketBase. One binary. Copy a directory to back up. Avoid multi-process fleets unless the problem truly requires it.
8. **Plain data remains valid** — Prefer formats a human can read and edit (org-mode, Markdown, JSON, plain text) over opaque databases when it makes sense. The web UI is a view, not a lock-in.
9. **Cohesion across the suite** — Same spacing, same focus states, same HTMX patterns, same auth and permission model where applicable. An improvement in the shared core appears everywhere.
10. **You own the instance** — Self-hostable. No required external SaaS. The panel runs on the machine you control.
11. **A page's address is its path** — From werc (via lessweb). The header is the short tree of where you are and the only menu. The current item is marked there. A note or site is a child of its collection, so the reader says `Library / Title` or `Sites / Title` and edit says `Library / Title / Edit` or `Sites / Title / path`. Do not add a second menu. Structure is visible in the address and the header.

Inspirations for the baseline (lessweb, and by extension the suite): mox, gamja, Miniflux first; then sourcehut, Lobsters, werc (path = address, directory = list, header = that list), and the plain-document writing sites. When something is added to the list of influences, name the one idea and the change it makes, or the reason the pages stay as they are.

## Current Apps and Their Roles

- **lessweb** — The design system, component library, and reference Go + HTMX template. Visual and technical baseline for everything else. Inspired by mox, Miniflux, sourcehut, Lobsters, motherfuckingwebsite, and werc. A page's address is its path; the header is the short tree and the only menu.
- **lessorg** — Org-mode wiki with a fluid, zoomable hierarchical outline as the primary interface. Structure is the UI.
- **website-builder (Northline)** — Developer-first tool for freelancers building local SMB sites (Astro → Cloudflare Pages). Builder surface is a lean lessweb shell: Sites is the directory, a site is `Sites / Title`, header is the only menu, CMS content uses the reading face (writing looks like reading), source stays mono, workspace focused on edit → build → preview with progressive modal keys. No second menu, no inbox-first chrome.
- **micro-cloud** — Minimal ERP/office prototype (contacts, documents, basic invoicing/ledger, tasks) on PocketBase + HTMX. Extreme resource frugality.

New apps (mail, files, calendar, identity, monitoring, etc.) must fit the same rules and integrate through the panel and shared core. Preexisting web apps should be told they are now part of lesscloud (see `PROMPT.md`).

## Architecture Direction

### Shared Core
Extract a reusable Go module (`core/` or published as `github.com/erickgonzalesdev/lessweb` / `lesscore`) that provides:

- Embedded design tokens, base CSS, fonts, HTMX.
- Common template helpers and layout partials.
- PocketBase / Laravel-for-Go bootstrap patterns.
- Shared auth, session, and permission helpers where applicable.
- HTMX fragment conventions and keyboard patterns.
- The path-as-address header pattern and tree navigation conventions (header as the only menu).
- Write-as-read conventions for prose content.

Every first-party app depends on this core. Changes to design or shared behavior propagate by rebuilding. Other apps can remain independent repositories that ship a `docker-compose.yaml` for the panel to launch and monitor.

### Monorepo
This repository is the place where the suite is developed together. Apps live under `apps/` (or as sibling directories). The panel lives at the root or under `panel/`. Use a `go.work` during development so local changes to the core are immediately visible.

Individual apps can still be built and self-hosted in isolation (Docker images or single binaries). The monorepo is for the maintainer so improvements stay synchronized. Independent repos with a compose file are also first-class for the panel.

### Panel
The Cloud OS panel is the new center. It is a simple, suckless, dwm/vim-like full Cloud OS that includes TrueNAS-like system features and Coolify/Railway-style deployment for Laravel for Go + HTMX + PocketBase apps, while remaining a quiet launcher:

- Instance overview (CPU, memory, disk, network, uptime, health).
- App launcher / installed services list with status, start/stop/restart, logs.
- Storage: pools/datasets/volumes, usage, snapshots, simple replication or backup targets.
- Networking: interfaces, addresses, basic firewall or reverse-proxy hints, domain/TLS status.
- Identity: users, groups, shared authentication for suite apps.
- Services and containers: discover and manage apps (including those that arrive as independent repos with a `docker-compose.yaml`), plus system services.
- Monitoring and alerts: basic resource graphs, service health, simple notifications.
- Backups and replication: status, schedules, restore points (copy a directory or volume where possible).
- Certificates and updates: TLS cert status, system/package update hints.
- **Laravel for Go + HTMX + PocketBase deploy surface** (Coolify/Railway-style):
  - Deploy from Git (repo + branch or tag).
  - Environment variables (including `APP_KEY`, `APP_URL`, `PB_DATA`, and app-specific vars).
  - Persistent volume for PocketBase data (`PB_DATA` / `storage/pb_data`).
  - Domain and TLS assignment.
  - Port and health-check configuration (e.g. `GET /up`).
  - Build and deploy logs.
  - One-click redeploy / restart.
  - Optional Dockerfile or default Laravel-for-Go + PocketBase image pattern.
- Consistent lessweb aesthetic. Server-rendered HTML + HTMX. No heavy client framework. Header as the short tree of where you are and the only menu. Keyboard-first, modal where useful, quiet everywhere else.

It should feel like the shell of a desktop environment, a lightweight TrueNAS/Coolify hybrid, and a self-hosted Railway for the Laravel for Go + HTMX + PocketBase stack: always available, dense where the data matters, empty where it does not. One line of status, then the list of tools, system resources, and deployable apps. Path-as-address throughout (e.g. `Storage / Pool / Dataset`, `Apps / lessorg`, `Deploy / website-builder / Logs`, `Network / Interfaces`).

### Integration Points
- Shared authentication / session model (or clear SSO story).
- Common data conventions where apps need to talk (e.g., contacts from micro-cloud usable by other tools).
- Uniform deploy and backup story (volumes, single-directory backups, or compose-managed volumes).
- The panel as the entry point, status surface, system management shell, and deploy target for Laravel for Go + HTMX + PocketBase apps.

## What to Avoid

- Generic SaaS dashboard aesthetics.
- Heavy client-side frameworks (React, Vue, Svelte) for the core suite UI.
- CSS frameworks (Tailwind, etc.).
- Multi-process architectures when a single process + embedded DB will do.
- Locking data into formats that cannot be exported as plain text or standard files.
- Decorative icons, drop shadows, or visual noise that would not feel at home next to Miniflux or mox.
- Treating the apps as independent products that happen to share a logo.
- Second menus or chrome that duplicates the path shown in the header.
- Inbox-first or feature-first desks that bury the primary work.
- Turning the panel into a full Cockpit clone or a marketing homepage. Keep it a quiet, keyboard-first Cloud OS shell with the system and deploy features that earn their place.

## Tone and Decision Rule

Write code, comments, and interfaces that are clear and concise. Prefer readability over cleverness.

When in doubt, ask: "Would this feel at home next to the lessweb reader or the lessorg outline, and does it make the overall environment more coherent?"

This is the place where the web is rebuilt on better terms — quieter, more precise, and owned.
