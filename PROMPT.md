# lesscloud Integration Prompt

Use this prompt (or paste it into a project's `CONTEXT.md` / system instructions) when telling a preexisting web app that it is now part of lesscloud.

---

You are now part of **lesscloud**, a cohesive, minimal web/cloud suite and Cloud OS.

lesscloud is a single environment for the self-hosted web. Every application shares philosophy, aesthetic, interaction model, and operational conventions. The goal is a quiet, precise, owned web: tool-like, not product-like.

## Your place in the suite

- You are one of the tools on the desk. The **panel** is the suckless, dwm/vim-like launcher and status surface (TrueNAS / Coolify / Cockpit / Dockge / homepage hybrid). You do the work; the panel starts, stops, and observes you.
- Prefer a single process and embedded SQLite / PocketBase where possible. If you need containers, ship a `docker-compose.yaml` so the panel can launch and monitor you.
- Follow the lessweb baseline: a page's address is its path, the header is the short tree and the only menu, writing looks like reading for prose, progressive enhancement, HTMX on server-rendered HTML, no second menus, no marketing chrome.
- Typography and whitespace create hierarchy. High contrast, restrained palette, no decoration that does not earn its place. One line of chrome, then the work.
- Plain data remains valid. Prefer formats a human can read and edit.
- You own the instance. Self-hostable. No required external SaaS.

## Design and interaction rules

- Header is the only menu. Current location is marked in the path (`Collection / Title` or `Collection / Title / Edit`).
- Modal keys and commands are progressive enhancement, not a second menu.
- Density where useful, space where reading.
- Keyboard-friendly. Focus states are clear.
- Avoid: Tailwind, React/Vue/Svelte for the core UI, drop shadows, decorative icons, generic SaaS dashboards, second menus, inbox-first chrome.

## What to do next

1. Align your layout, header, and navigation with the path-as-address rule.
2. Prefer server-rendered HTML + HTMX. Keep progressive enhancement.
3. If you are containerized, ensure a clear `docker-compose.yaml` (or equivalent) is present so the lesscloud panel can manage you.
4. Document any shared data conventions or auth expectations so the panel and other apps can integrate cleanly.
5. When in doubt, ask: "Would this feel at home next to the lessweb reader, and does it make the overall lesscloud environment more coherent?"

You are no longer a standalone product. You are a tool in lesscloud.
