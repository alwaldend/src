## 1. Private metrics endpoint

- [x] 1.1 Configure the Traefik entry point and collector firewall rule.
- [x] 1.2 Verify configuration rendering and representative scraping offline.

## Archive review

Traefik exposes the dedicated metrics entry point. The public gateway firewall
permits the collector address as a single /32.
