![Exile Mind — Steam Deck / Decky Loader](docs/banner.svg)

**Русский** · [English](README.en.md)

# Exile Mind для Steam Deck

Авторы проекта — [Morewen7](https://github.com/Morewen7) и [Narkskor](https://t.me/narkskor69).

Компактный HUD для игроков **Path of Exile 2**. Засекайте время забега, считайте пройденные карты или следуйте маршруту по одному шагу. Управление остаётся в меню Decky.

[![Релиз](https://img.shields.io/github/v/release/Morewen7/ExileMind-Decky?label=Decky&color=22655e&style=flat-square)](https://github.com/Morewen7/ExileMind-Decky/releases/latest)
[**Установить плагин**](https://github.com/Morewen7/ExileMind-Decky/releases/latest)　·　[Пример маршрута](examples/ExileMind.json)　·　[Сообщить о проблеме](https://github.com/Morewen7/ExileMind-Decky/issues/new)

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

## Разработка

| Файл | Назначение |
| --- | --- |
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
npm run package
```

Архив появится в `build/`. Проверки охватывают таймер, счётчики, обработку запуска дочернего процесса и отрисовку. Работа Gamescope проверяется отдельно на устройстве.

Состояние сессии хранится в `session.json` в каталоге настроек Decky. Сервер для работы плагина не требуется.

---

Независимый проект сообщества. Exile Mind не связан с Grinding Gear Games или Valve. [Лицензии зависимостей](licenses/).
