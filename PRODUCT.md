# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

The interface is rendered as a web view inside the Windows desktop application.

## Users

Gym owners and administrators, along with front-desk staff, use GymPro to run
the gym's day-to-day operations.

## Product Purpose

GymPro brings member records, memberships and payments, attendance, sales,
inventory, reports, and administration into one application.

## Positioning

No distinct market positioning or comparative claim has been confirmed. Do not
invent one.

## Operating Context

GymPro is currently delivered as a Windows desktop application built with Wails
v3. Users manage routine front-desk and administrative work, including
member-facing payment and attendance workflows.

## Capabilities and Constraints

- The application includes member, payment, attendance, point-of-sale,
  inventory, reporting, settings, and administration workflows.
- The existing system includes biometric attendance, WhatsApp integration, a
  local database, and Cloudflare D1 synchronization. Preserve these behaviors
  when changing the interface.
- The application uses Go, Wails v3, and a Svelte frontend.
- Keep all user-facing application content in Spanish. Write all
  `AGENTS.md` content in English.
- The user requested a macOS-inspired interface. The application remains a
  Windows desktop product; do not imply native macOS support.

## Brand Commitments

- Preserve the GymPro name.
- Keep the product interface in Spanish.
- Use a macOS-inspired visual language for the application interface.

## Evidence on Hand

- `frontend/src/pages/` contains the dashboard, member, payment, attendance,
  sales, inventory, reporting, administration, settings, login, and activation
  surfaces.
- `frontend/src/components/layout/` contains the application shell, sidebar,
  top bar, and navigation tabs.
- The repository includes Go/Wails bindings and services for the existing
  product workflows and integrations.

## Product Principles

- Make routine gym operations easy to scan and complete.
- Preserve existing workflows, records, and integrations when improving the
  interface.
- Keep operational state and outcomes clear to staff.
