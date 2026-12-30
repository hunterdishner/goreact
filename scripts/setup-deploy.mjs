#!/usr/bin/env node

/**
 * DigitalOcean App Platform setup wizard — stub.
 * Full interactive wizard (reads .env, writes app.yaml) lands in a follow-up PR.
 * Adapted from goangular; banner text updated for Go + React (goreact).
 */

console.log(`
╔════════════════════════════════════════════════════╗
║  DigitalOcean App Platform Deployment Setup       ║
╚════════════════════════════════════════════════════╝

Go + React (goreact / goreact.com) — setup-deploy stub.

This script will eventually:
  1. Read production values from .env
  2. Substitute placeholders in .do/app.template.yaml
  3. Write gitignored app.yaml for doctl

Run the full wizard after the deploy scaffolding PR lands.
`);
