# MakaLight v0.1.6

## Highlights

Integration release: readme-hero parity slice, program frame, top bar cosmetics, **Maka Studio Light** branding, relay self-check, window/game audio staging, GitHub release auto-update, and port flags.

## Installer

- **Faster installs vs 0.1.4–0.1.5** — `makalight-stage` skips the `relay/node_modules/maka` workspace junction (NSIS `File /r` was recursively packing much of the monorepo). NSIS now uses `/x` excludes for `benchmark`, `.git`, and `.github` under `relay/`, and the patch step fails if bundle `File` lines are duplicated.
- **Window audio** — `window-audio/` (worker + loopback native deps) ships beside `relay/` and portable `node.exe`.

## Install

Download **MakaLight-amd64-installer.exe** from this release. Portable `MakaLight.exe` alone does not install relay, Node, or window-audio helpers.