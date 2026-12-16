# Exile Mind

Exile Mind targets Windows, macOS and Steam Deck. Current implementation work focuses on Steam Deck with Decky Loader and Gamescope. Track release status independently for each platform.

- Keep both languages in README.md and the standalone README.en.md in sync. Distinguish planned clients, experimental packages and tested releases. Label downloads with their target platform.
- Preserve the repository address Morewen7/ExileMind-Decky and Decky plugin name Exile Mind for Sideloader compatibility. Credit Narkskor via https://t.me/narkskor69.
- Share session state and timing in internal/session. Keep the exile-mind/1 route format compatible with both examples. Keep window management, input, storage paths and installers platform-specific.
- The current root plugin files, hud/ and package.py target Steam Deck. Give future desktop clients separate build targets and package names. Keep the Decky archive allowlist isolated from desktop files.
- Run npm test and npm run package:decky for Decky changes. Verify shared code builds for Windows, macOS and Linux. Cross-compiling a library does not verify an overlay on a device.
