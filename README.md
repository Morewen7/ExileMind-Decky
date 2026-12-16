![Exile Mind — Path of Exile 2 Companion — Windows / macOS / Steam Deck](docs/banner.png)

<details name="exile-language">
<summary><strong>English</strong></summary>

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

</details>

<details name="exile-language" open>
<summary><strong>Русский</strong></summary>

# Exile Mind

Авторы проекта — [Morewen7](https://github.com/Morewen7) и [Narkskor](https://t.me/narkskor69).

Помощник для игроков **Path of Exile 2** на Windows, macOS и Steam Deck. Цель проекта — показывать шаги стратегии и статистику забега прямо во время игры.

| Платформа | Готовность |
| --- | --- |
| Windows | В планах · Установщика пока нет |
| macOS | В планах · Приложения пока нет |
| Steam Deck · SteamOS | В разработке · Тестовый плагин Decky |

## Тестовая версия для Steam Deck

В компактной строке можно посмотреть время забега, число карт и боссов или текущий шаг маршрута. Управление находится в меню Decky.

[![Релиз](https://img.shields.io/github/v/release/Morewen7/ExileMind-Decky?label=Decky&color=22655e&style=flat-square)](https://github.com/Morewen7/ExileMind-Decky/releases/latest)
[**Скачать для Steam Deck**](https://github.com/Morewen7/ExileMind-Decky/releases/latest)　·　[Пример маршрута](examples/ExileMind.json)　·　[Сообщить о проблеме](https://github.com/Morewen7/ExileMind-Decky/issues/new)

> **Тестовая версия для Gaming Mode.** На Steam Deck плагин загружается в Decky. Отображение строки поверх игры ещё проверяется. Превью ниже отрисованы модулем HUD с тестовыми данными.

| Статистика сессии | Текущий шаг |
| --- | --- |
| ![Таймер, карты, боссы и карты в час](docs/HUD.png) | ![Счётчик шагов и подсказка](docs/Step.png) |
| Таймер, карты, боссы и темп прохождения | Номер шага и короткая подсказка |

Строка занимает **320 × 32 пикселя**. У окна пустая область ввода, чтобы нажатия проходили в игру. Плагин не читает память игры, не снимает экран и не нажимает кнопки за игрока. Карты, боссы и шаги отмечаются вручную.

## Установка

Понадобится [Decky Loader](https://github.com/SteamDeckHomebrew/decky-loader).

### Через Sideloader

1. В меню быстрого доступа откройте **Decky → [Sideloader](https://github.com/ZacharyQin/decky-sideloader)**.
2. Выберите **Install from GitHub** и введите `Morewen7/ExileMind-Decky`.
3. Выберите установочный архив `ExileMind-Decky-<версия>.zip` и подтвердите установку в Decky.

Если Exile Mind уже установлен, в **Manage repository link** сохраните тот же адрес и нажмите **Check for updates**.

<details>
<summary>Установка вручную через ZIP</summary>

Скачайте файл `ExileMind-Decky-<версия>.zip` из [последнего релиза](https://github.com/Morewen7/ExileMind-Decky/releases/latest). Архивы Source code предназначены для сборки. В настройках Decky включите **General → Developer mode**, затем выберите **Developer → Install Plugin from ZIP File**. Распаковывать файл не нужно.

</details>

## Выбор языка

В меню Exile Mind нажмите **Язык · English**. Для возврата выберите **Language · Русский**. Выбор сохраняется на устройстве. Текст маршрута остаётся на языке автора.

## Первый забег

1. Откройте **••• → Decky → Exile Mind** и нажмите **Показать HUD**.
2. Запустите таймер и закройте меню. После каждой карты открывайте плагин и нажимайте **Карта +1**. Темп рассчитывается по времени таймера.
3. Перед перерывом поставьте таймер на паузу. Скрытие HUD не останавливает отсчёт.

### Как пройти маршрут

Скачайте [пример на десять карт](https://raw.githubusercontent.com/Morewen7/ExileMind-Decky/main/examples/ExileMind.json) и сохраните его на Steam Deck как `~/Downloads/ExileMind.json`. В плагине нажмите **Загрузить ExileMind.json**. Строка переключится на маршрут. Полный текст длинного шага виден в меню.

**Шаг выполнен** продвигает маршрут, **Назад на шаг** возвращает к предыдущему этапу. **Убрать маршрут** удаляет прогресс и возвращает статистику. Сохранена только одна активная стратегия. При импорте другого маршрута она заменяется.

<details>
<summary>Формат собственного маршрута</summary>

Сохраните JSON в UTF-8. Поддерживается до 40 шагов по 90 символов, размер файла до 32 КиБ.

```json
{
  "format": "exile-mind/1",
  "title": "Пробный забег",
  "author": "Exile Mind",
  "category": "Фарм",
  "goal": "Измерить время прохождения одной карты",
  "steps": ["Запусти таймер", "Пройди карту", "Останови таймер"]
}
```

</details>

## Если строка не видна

Нажмите **Проверить состояние**. Сообщение «окно открыто» подтверждает создание окна X11. Gamescope может не вывести его поверх игры. Попробуйте другой дисплей через меню плагина и временно выключите системный монитор производительности.

Если это не помогло, [откройте задачу](https://github.com/Morewen7/ExileMind-Decky/issues/new). Укажите версии SteamOS, Decky и плагина, текст диагностики и видна ли строка после закрытия меню. Скройте личные данные на снимках.

## Сборка плагина для Steam Deck

| Файл | Назначение |
| --- | --- |
| [internal/session](internal/session) | Общая модель сессии и таймер |
| [ui.js](ui.js) | Меню быстрого доступа Decky |
| [main.py](main.py) | Управление процессом HUD, импорт и локальное сохранение |
| [hud/main.go](hud/main.go) | Отрисовка строки и взаимодействие с XWayland |
| [package.py](package.py) | Сборка установочного ZIP для Linux x86-64 |

Для сборки на Linux или macOS нужны Node.js с npm, Python 3.10+ и Go версии из [go.mod](go.mod).

```sh
git clone https://github.com/Morewen7/ExileMind-Decky.git
cd ExileMind-Decky
npm ci
npm test
npm run package:decky
```

Архив появится в `build/`. Проверки охватывают таймер, счётчики, обработку запуска дочернего процесса и отрисовку. Работа Gamescope проверяется отдельно на устройстве.

Состояние сессии хранится в `session.json` в каталоге настроек Decky. Сервер для работы плагина не требуется.

---

Независимый проект сообщества. Exile Mind не связан с Grinding Gear Games или Valve. [Лицензии зависимостей](licenses/).

</details>
