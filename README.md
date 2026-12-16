# lesscloud

**Cloud OS** — a cohesive, minimal web/cloud suite and management panel.

A desktop environment for the self-hosted web. One philosophy, one aesthetic, one way of working across every service that runs on your instance.

## What this is

lesscloud is the umbrella for an all-encompassing self-hosted suite:

- A **management panel** (inspired by Cockpit, but purpose-built for this ecosystem) that lets you manage the server/instance and the apps that run on it.
- A family of tightly integrated applications that share design, interaction patterns, data conventions, and operational model.
- The foundation for building and running your own web — not renting someone else's.

Current and planned apps live here as siblings. Improvements to shared pieces flow to everything.

## Included projects (current)

| Project | Role |
|---------|------|
| [lessweb](https://github.com/erickgonzalesdev/lessweb) | Minimal design system, component library, and Go + HTMX starter. The visual and technical baseline. A page's address is its path; the header is the only menu. |
| [lessorg](https://github.com/erickgonzalesdev/lessorg) | Self-hosted org-mode wiki with zoomable hierarchical outline. |
| [website-builder](https://github.com/erickgonzalesdev/website-builder) (Northline) | Developer-first Astro website builder / CMS + IDE. Lean lessweb shell: Sites / Title path, header as only menu, writing looks like reading for content, focused on edit → build → preview. |
| [micro-cloud](https://github.com/erickgonzalesdev/micro-cloud) | Super-minimal ERP/office suite prototype (contacts, documents, invoicing, ledger) on PocketBase + HTMX. |

Future services (mail, files, calendar, identity, etc.) will follow the same rules and integrate through the panel.

## Philosophy

- **Tool-like, not product-like.** Fast, quiet, trustworthy. The interface frames the work. Do the task, then stop.
- **Suckless aesthetic.** Typography and whitespace create hierarchy. High contrast, restrained palette, no decoration that does not earn its place. Borders and shadows are rare. One line of chrome, then the work.
- **Progressive enhancement.** Server-rendered HTML is the foundation. HTMX adds interactivity. Works without JavaScript where it matters. Modal keys and commands are progressive, not a second menu.
- **Single process where possible.** Embedded SQLite / PocketBase. Low resource use. Easy to backup (copy a directory). Easy to run.
- **Content and structure first.** Hierarchy, outlines, plain documents, and clear data models over dashboards and chrome. Writing looks like reading for prose.
- **A page's address is its path.** The header is the short tree of where you are and the only menu. A note or site is a child of its collection (`Library / Title`, `Sites / Title`). No second menu. (From werc, via lessweb.)
- **Cohesion across the suite.** Same spacing, same interaction model, same operational patterns. Moving from one app to another should feel like moving between tools on the same desk, not between different products.
- **You own the instance.** Self-hostable. The panel manages what runs on *your* machine/VPS.

See `CONTEXT.md` for the full design and architectural context.

## Repository structure (intended)

```
lesscloud/
├── panel/                 # Cloud OS management panel (Cockpit-like, but ours)
├── apps/
│   ├── lessweb/           # design system + reference app
│   ├── lessorg/
│   ├── website-builder/
│   └── micro-cloud/
├── core/                  # shared Go module: design tokens, base CSS, helpers, PocketBase bootstrap, HTMX patterns
├── docs/
├── CONTEXT.md
└── README.md
```

The individual apps currently live in their own repositories. They will be brought into this monorepo (via move, subtree, or submodule) so shared improvements stay in lockstep. The panel is the new center of gravity.

## Status

Early. The monorepo is the place where the suite is designed and assembled. Individual apps are usable on their own today; the panel and deep integration are the next layer.

## License

MIT (to be confirmed as code lands). Fonts remain SIL OFL; HTMX remains 0BSD.
