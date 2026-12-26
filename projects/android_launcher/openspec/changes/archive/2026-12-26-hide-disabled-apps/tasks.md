## 1. Application discovery

- [x] 1.1 Use enabled-only package queries, reconcile missing rows at startup and on package changes, and verify that both refresh paths use the same query.
- [x] 1.2 Build the Android launcher and run the existing launcher and OpenSpec checks.

## Archive review

LauncherManager uses enabled-only queries for both paths. MainActivity
reconciles before rendering and removes missing rows on current-user
callbacks.
