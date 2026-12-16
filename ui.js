import { definePlugin, call } from "@decky/api";
const h = SP_REACT.createElement;
function Panel() {
  const [s, set] = SP_REACT.useState(null),
    [check, ask] = SP_REACT.useState(false),
    [error, fail] = SP_REACT.useState("");
  const busy = SP_REACT.useRef(false);
  async function run(a) {
    if (busy.current) return;
    busy.current = true;
    try {
      set(await call("control", a));
      fail("");
      ask(false);
    } catch (e) {
      fail(String(e));
    } finally {
      busy.current = false;
    }
  }
  SP_REACT.useEffect(() => {
    run("status");
  }, []);
  const btn = (label, a) =>
    h(
      DFL.PanelSectionRow,
      { key: a },
      h(DFL.ButtonItem, { layout: "below", onClick: () => run(a) }, label),
    );
  if (!s) return h("div", null, error || "Exile Mind…");
  const t = (ru, en) => s.lang === "en" ? en : ru;
  return h(
    DFL.PanelSection,
    { title: "Exile Mind · __VERSION__" },
    btn(t("Язык · English", "Language · Русский"), "language"),
    btn(s.visible ? t("Скрыть HUD", "Hide HUD") : t("Показать HUD", "Show HUD"), "hud"),
    h(
      "div",
      { style: { padding: "8px 0", fontSize: 14, overflowWrap: "anywhere" } },
      error || s.error || t("Карт ", "Maps ") + s.Maps + t(" · Боссов ", " · Bosses ") + s.Boss,
    ),
    h("div", { style: { fontSize: 14, overflowWrap: "anywhere" } }, s.diag),
    btn(t("Проверить состояние", "Check status"), "status"),
    h(
      "div",
      { style: { fontSize: 13, opacity: 0.8 } },
      "Sideloader · Morewen7/ExileMind-Decky",
    ),
    btn(
      t("Попробовать дисплей ", "Try display ") + (s.display === ":1" ? ":0" : ":1"),
      "alternate",
    ),
    btn(t("Загрузить ExileMind.json", "Load ExileMind.json"), "import"),
    s.route &&
      h(
        "div",
        { style: { padding: "8px 0", overflowWrap: "anywhere" } },
        h("b", null, s.route.title),
        h("p", null, s.route.goal),
        s.index < s.route.steps.length
          ? s.index +
              1 +
              " / " +
              s.route.steps.length +
              " · " +
              s.route.steps[s.index]
          : t("Маршрут завершён", "Route complete"),
      ),
    s.route && s.index < s.route.steps.length && btn(t("Шаг выполнен", "Complete step"), "next"),
    s.route && s.index > 0 && btn(t("Назад на шаг", "Previous step"), "prev"),
    s.route && btn(t("Убрать маршрут", "Remove route"), "drop"),
    btn(
      s.Start ? t("Пауза", "Pause") : s.Elapsed ? t("Продолжить", "Resume") : t("Запустить таймер", "Start timer"),
      "timer",
    ),
    btn(t("Карта +1", "Map +1"), "Maps+"),
    btn(t("Босс +1", "Boss +1"), "Boss+"),
    btn(t("Карта −1", "Map −1"), "Maps-"),
    btn(t("Босс −1", "Boss −1"), "Boss-"),
    check
      ? btn(t("Подтвердить сброс", "Confirm reset"), "reset")
      : h(
          DFL.PanelSectionRow,
          null,
          h(
            DFL.ButtonItem,
            { layout: "below", onClick: () => ask(true) },
            t("Сбросить таймер и счётчики", "Reset timer and counters"),
          ),
        ),
    h(
      "div",
      { style: { fontSize: 14 } },
      t("Скрытие HUD не останавливает таймер. Перед сном поставь его на паузу.", "Hiding the HUD keeps the timer running. Pause before putting the Deck to sleep."),
    ),
  );
}
export default definePlugin(() => ({
  name: "Exile Mind",
  titleView: h("div", null, "Exile Mind"),
  content: h(Panel),
  icon: h(
    "svg",
    {
      viewBox: "0 0 24 24",
      width: 20,
      height: 20,
      fill: "none",
      stroke: "currentColor",
    },
    h("path", { d: "M12 1L22 12 12 23 2 12Z M12 5V19 M6 12H18" }),
  ),
  onDismount() {},
}));
