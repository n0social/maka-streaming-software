# MakaLight window / game audio — Windows test matrix

Manual sign-off for **P0** WASAPI window audio on real Windows hardware. Builds on [#103](https://github.com/n0social/maka-studio-streaming-software/pull/103) (merged).

```bash
npm run test:window-audio
npm run test:makalight-window-audio
```

See [makalight-debug-step-2-audio.md](./makalight-debug-step-2-audio.md).

## Matrix W1–W12

| ID | Scenario | Expected |
| --- | --- | --- |
| W1 | Window source + in-app audio | Game meter moves; desktop meter shows full mix |
| W2 | Screen source | Game meter 0%; desktop OK |
| W3 | Re-select window | New `session`; game meter resumes |
| W4 | Game-audio gear refresh | Re-bind OK |
| W5 | Rapid A/B/A source flip | No stuck meters; no stray node worker |
| W6 | Mute game channel label | Meter live; stream game track muted |
| W7 | Missing `window-audio/` folder | *Window audio capture is unavailable in this build.* |
| W8 | Worker with live PID | `WINDOW_AUDIO_READY` on stderr |
| W9 | Worker with bad PID | `WINDOW_AUDIO_ERROR`; exit 3 |
| W10 | Staged/packaged layout | `window-audio/` + loopback-capture present |
| W11 | Failure copy vs Electron | Locked Go `TestElectronParityFailureStrings` |
| W12 | Quit app while capturing | Worker exits; no zombie node |
