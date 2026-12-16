![Exile Mind — Path of Exile 2 Companion — Windows / macOS / Steam Deck](docs/banner.png)

[Русский](README.md) · **English**

# Exile Mind

By [Morewen7](https://github.com/Morewen7) and [Narkskor](https://t.me/narkskor69).

A companion for **Path of Exile 2** on Windows, macOS and Steam Deck. Follow a route one step at a time and track farming sessions without leaving the game.

| Platform | Status |
| --- | --- |
| Windows | Planned · No installer yet |
| macOS | Planned · No app bundle yet |
| Steam Deck · SteamOS | In development · Experimental Decky plugin |

## Steam Deck preview

The current build puts a timer, map and boss counters, and route instructions in a compact HUD. Controls live in Decky’s Quick Access menu.

[![Release](https://img.shields.io/github/v/release/Morewen7/ExileMind-Decky?label=Decky&color=22655e&style=flat-square)](https://github.com/Morewen7/ExileMind-Decky/releases/latest)
[**Download for Steam Deck**](https://github.com/Morewen7/ExileMind-Decky/releases/latest) · [Example route](examples/en/ExileMind.json) · [Report an issue](https://github.com/Morewen7/ExileMind-Decky/issues/new)

> **Experimental Gaming Mode support.** The plugin loads in Decky. In-game visibility is still being tested. The previews below use sample data rendered by the HUD.

| Session stats | Route progress |
| --- | --- |
| ![Session timer and counters](docs/HUD-en.png) | ![First route step](docs/Step-en.png) |
| Elapsed time, maps, bosses and maps per hour | Current step and instruction |

The 320 × 32 window requests an empty input region to let clicks pass through. The plugin does not read game memory, capture the screen or send game inputs. You record maps, bosses and completed steps manually.

## Install

Install [Decky Loader](https://github.com/SteamDeckHomebrew/decky-loader) first.

1. Open **Quick Access → Decky → [Sideloader](https://github.com/ZacharyQin/decky-sideloader)**.
2. Choose **Install from GitHub** and enter `Morewen7/ExileMind-Decky`.
3. Select the release ZIP named `ExileMind-Decky-<version>.zip` and confirm in Decky.

Already installed? Use **Manage repository link** to save the same address and choose **Check for updates**.

<details>
<summary>Manual ZIP installation</summary>

Download the installation ZIP from the [latest release](https://github.com/Morewen7/ExileMind-Decky/releases/latest). The Source code archives are for building from source. In Decky settings enable **General → Developer mode**, then choose **Developer → Install Plugin from ZIP File**. Leave the ZIP intact.

</details>

## Switch to English

Open **••• → Decky → Exile Mind** and press **Язык · English**. The plugin saves your preference on the device. **Language · Русский** switches back to Russian. Imported instructions stay in the author's language.

## First session

Select **Show HUD**, start the timer and close Quick Access. Tap **Map +1** after each map. The hourly rate uses elapsed timer time. Hiding the HUD keeps the timer running, so pause before putting your Deck to sleep.

### Follow a route

Save the [English example](https://raw.githubusercontent.com/Morewen7/ExileMind-Decky/main/examples/en/ExileMind.json) as `~/Downloads/ExileMind.json` on the Deck. Choose **Load ExileMind.json**. The HUD now shows your current step. Read longer instructions in the menu.

Use **Complete step** and **Previous step** to navigate. **Remove route** clears progress and returns to session stats. Importing a different route replaces your active route and progress.

<details>
<summary>Write a route</summary>

Use UTF-8 JSON up to 32 KiB with 1–40 steps of at most 90 characters each.

```json
{
  "format": "exile-mind/1",
  "title": "First run",
  "author": "Exile Mind",
  "category": "Farming",
  "goal": "Time a single map",
  "steps": ["Start the timer", "Run one map", "Pause the timer"]
}
```

</details>

## Troubleshooting

Choose **Check status**. “Window mapped” confirms X11 created the window. Gamescope may still hide it. Try the alternate display and temporarily turn off Steam’s performance overlay.

If the problem persists, [open an issue](https://github.com/Morewen7/ExileMind-Decky/issues/new) with SteamOS, Decky and plugin versions, the diagnostic message and whether the HUD remains visible after closing Quick Access. Redact personal details from screenshots.

## Build the Steam Deck plugin

| File | Purpose |
| --- | --- |
| [internal/session](internal/session) | Shared session state and timer |
| [ui.js](ui.js) | Decky menu |
| [main.py](main.py) | Process control, route import and local state |
| [hud/main.go](hud/main.go) | Drawing and XWayland integration |
| [package.py](package.py) | Linux x86-64 installation ZIP |

On Linux or macOS install Node.js with npm, Python 3.10+ and the Go version listed in [go.mod](go.mod).

```sh
git clone https://github.com/Morewen7/ExileMind-Decky.git
cd ExileMind-Decky
npm ci
npm test
npm run package:decky
```

Find the ZIP in `build/`. Tests cover session controls, language persistence, process handling and drawing. Gamescope requires separate testing on a device.

Session data stays in `session.json` in the Decky plugin settings directory. No server is required.

---

Independent community project. Exile Mind is unaffiliated with Grinding Gear Games and Valve. [Dependency licenses](licenses/).
