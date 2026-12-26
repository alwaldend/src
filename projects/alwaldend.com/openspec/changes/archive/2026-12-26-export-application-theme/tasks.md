## 1. Shared theme export

- [x] 1.1 Export the shared palette partial and application Sass entry point;
      retain one Sass compiler rule and Mermaid compatibility.
- [x] 1.2 Validate site compilation and the cleaner's rendered light/dark/mobile
      acceptance artifacts, and document the application theme consumer contract.

- [x] 1.3 Own filled primary buttons and visible checked/focused checkbox states
      in shared controls; verify both palettes and the public-site build.

## Current behavior at archive

Shared Sass and control rules moved to internal/assets/web. Both Hugo and the
cleaner consume those sources. The site retains its landing layouts.
