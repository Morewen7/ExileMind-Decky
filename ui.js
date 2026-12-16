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
  if (!s) return h("div", null, error || "Загрузка…");
  return h(
    DFL.PanelSection,
    { title: "Exile Mind · __VERSION__" },
    btn(s.visible ? "Скрыть HUD" : "Показать HUD", "hud"),
    h(
      "div",
      { style: { padding: "8px 0", fontSize: 14, overflowWrap: "anywhere" } },
      error || s.error || "Карт " + s.Maps + " · Боссов " + s.Boss,
    ),
    h("div", { style: { fontSize: 14, overflowWrap: "anywhere" } }, s.diag),
    btn("Проверить состояние", "status"),
    h(
      "div",
      { style: { fontSize: 13, opacity: 0.8 } },
      "Sideloader · Morewen7/ExileMind-Decky",
    ),
    btn(
      "Попробовать дисплей " + (s.display === ":1" ? ":0" : ":1"),
      "alternate",
    ),
    btn("Загрузить ExileMind.json", "import"),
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
          : "Маршрут завершён",
      ),
    s.route && s.index < s.route.steps.length && btn("Шаг выполнен", "next"),
    s.route && s.index > 0 && btn("Назад на шаг", "prev"),
    s.route && btn("Убрать маршрут", "drop"),
    btn(
      s.Start ? "Пауза" : s.Elapsed ? "Продолжить" : "Запустить таймер",
      "timer",
    ),
    btn("Карта +1", "Maps+"),
    btn("Босс +1", "Boss+"),
    btn("Карта −1", "Maps-"),
    btn("Босс −1", "Boss-"),
    check
      ? btn("Подтвердить сброс", "reset")
      : h(
          DFL.PanelSectionRow,
          null,
          h(
            DFL.ButtonItem,
            { layout: "below", onClick: () => ask(true) },
            "Сбросить таймер и счётчики",
          ),
        ),
    h(
      "div",
      { style: { fontSize: 14 } },
      "Скрытие HUD не останавливает таймер. Перед сном поставь его на паузу.",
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
