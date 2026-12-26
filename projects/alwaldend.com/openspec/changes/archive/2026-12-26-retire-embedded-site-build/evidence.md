## Migration checks

- The website's production profile and shared Yandex image script landed
  while this change was in progress. The production mock reproduced the
  missing profile dependency. Both mock plans now test the addresses and
  retained disks, including the production origin. The test target omits
  the HTTP backend so it can run locally without credentials.
- No website target depends on `//tools/ops:ops`. The separate XO tool
  still links the NanoVMs filesystem library to seed existing VM volumes.
  The Pages script publishes Hugo archives. The legacy Proxmox diagram
  documents the old build only.
- The website builds independently. The Yandex Cloud and XCP-ng diagrams
  render with the prebuilt image workflow. Existing guests need compatible
  disks until they migrate to a different hosting model.
