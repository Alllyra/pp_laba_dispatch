const $ = (id) => document.getElementById(id);
const esc = (s) =>
  String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
const skills = ["Бесстрашие", "Сила", "Мобильность", "Харизма", "Интеллект"];
const labels = {
  active: "Смена идёт",
  closed: "Закрыта",
  paused: "Пауза",
  closing: "Завершается",
  new: "Новый",
  running: "На задании",
  missed: "Пропущен",
  cancelled: "Отменён",
  completed: "Успех",
  failed: "Провал",
  free: "Свободен",
  rest: "Отдыхает",
};
const badge = (v, text = labels[v]) => '<span class="pill ' + v + '">' + text + "</span>";
const level = ["", "Лёгкий", "Средний", "Сложный"];
let state,
  heroes = [],
  chosen = [],
  report = {},
  mode = "login",
  busy = false,
  timer,
  lastView = "",
  version = 0;
function notice(msg) {
  $("notice").textContent = msg;
  $("notice").hidden = false;
  clearTimeout(timer);
  timer = setTimeout(() => ($("notice").hidden = true), 4000);
}
function signedIn(on) {
  $("login").hidden = on;
  for (const id of ["desk", "nav", "logout"]) $(id).hidden = !on;
  if (!on) {
    state = null;
    chosen = [];
    report = {};
    heroes = [];
    $("auth").reset();
    $("screen").innerHTML = "";
    $("controls").innerHTML = "";
    lastView = "";
    delete $("controls").dataset.last;
  }
}
async function api(path, data) {
  const res = await fetch(
    "/api/" + path,
    data === undefined
      ? {}
      : { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(data) },
  );
  if (res.status === 401) signedIn(false);
  if (!res.ok) throw Error(await res.text());
  return res.json();
}
$("auth").onclick = (e) => {
  const tab = e.target.dataset.tab;
  if (!tab) return;
  mode = tab;
  $("authError").textContent = "";
  document.querySelectorAll("[data-tab]").forEach((x) => x.classList.toggle("chosen", x === e.target));
  $("submit").textContent = tab === "register" ? "Создать аккаунт" : "Войти";
  $("auth").password.autocomplete = tab === "register" ? "new-password" : "current-password";
};
$("auth").onsubmit = async (e) => {
  e.preventDefault();
  $("submit").disabled = true;
  try {
    await api(mode, Object.fromEntries(new FormData(e.target)));
    $("authError").textContent = "";
    location.hash = "calls";
    await refresh();
  } catch (err) {
    $("authError").textContent = err.message;
  } finally {
    $("submit").disabled = false;
  }
};
function btn(text, act, primary = false, disabled = false) {
  return (
    '<button data-act="' +
    act +
    '" class="' +
    (primary ? "primary" : "") +
    '" ' +
    (disabled ? "disabled" : "") +
    ">" +
    text +
    "</button>"
  );
}
function table(head, rows, empty = "Нет данных") {
  const body = rows.length
    ? "<table><thead><tr>" +
      head.map((h) => "<th>" + h + "</th>").join("") +
      "</tr></thead><tbody>" +
      rows.join("") +
      "</tbody></table>"
    : '<div class="empty">' + empty + "</div>";
  return '<div class="box">' + body + "</div>";
}
function row(values, go = "", extra = "") {
  return (
    "<tr " +
    (go ? 'tabindex="0" data-go="' + go + '" ' : "") +
    extra +
    ">" +
    values.map((v, i) => '<td class="' + (go && i === 0 ? "title" : "") + '">' + v + "</td>").join("") +
    "</tr>"
  );
}
const statusOf = (h) => (h.mission ? "running" : h.ready > state.Now ? "rest" : "free");
const names = (ids) => ids?.map((id) => heroes.find((h) => h.id === id)?.name).join(", ") || "—";
const seconds = (c) => (c.Until ? Math.max(0, c.Until - (state.Shift.PausedAt || state.Now)) + " с" : "—");
function controls(s) {
  let actions = btn("Начать смену", "shift/start", true);
  if (["active", "paused"].includes(s.Status)) {
    actions = btn(
      "+ Получить вызов",
      "calls",
      true,
      s.Status === "paused" || state.Generating || state.Exhausted,
    );
    actions += s.Status === "active" ? btn("Пауза", "shift/pause") : btn("Продолжить", "shift/resume");
    actions += btn("Завершить", "shift/end");
  }
  if (s.Status === "closing") actions = "Ожидаем возвращения команды";
  return (
    '<div class="line"><div><b>' +
    esc(state.Login) +
    "</b> · " +
    (s.Number ? "Смена №" + s.Number + " " + badge(s.Status) : "Смена не начата") +
    "<br><small>Свободно " +
    heroes.filter((h) => statusOf(h) === "free").length +
    " из 8 · " +
    (state.AI ? "DeepSeek с резервом" : "Локальные вызовы") +
    '</small></div><div class="actions">' +
    actions +
    "</div></div>"
  );
}
function callsView(calls) {
  const counts = ["new", "running", "completed", "failed", "missed", "cancelled"].map(
    (k) => labels[k] + " " + calls.filter((c) => c.Status === k).length,
  );
  const s = state.Shift;
  const next =
    s.Status !== "active"
      ? ""
      : state.Generating
        ? "Готовим вызов…"
        : state.Exhausted
          ? "Все сюжеты смены использованы"
          : "Следующий вызов через " + Math.max(0, s.Next - state.Now) + " с";
  return (
    '<div class="line"><h1>Происшествия</h1><small>' +
    next +
    '</small></div><div class="muted">' +
    counts.join(" · ") +
    "</div>" +
    table(
      ["Вызов", "Район", "Уровень", "Статус", "Осталось", "Команда", "Источник"],
      [...calls]
        .reverse()
        .map((c) =>
          row(
            [
              esc(c.Title),
              esc(c.District),
              level[c.Level],
              badge(c.Status),
              seconds(c),
              names(c.Team),
              c.Source,
            ],
            "calls/" + c.ID,
          ),
        ),
      state.Generating ? "Готовим вызов…" : "Начните смену, чтобы принять первый вызов.",
    )
  );
}
function roster(pick = false) {
  return table(
    [...(pick ? ["Взять"] : []), "Герой", ...skills, "Уровень", "Статус", "Способность"],
    heroes.map((h) => {
      const selected = chosen.includes(h.id);
      const ok = statusOf(h) === "free" && (selected || chosen.length < 3);
      const check =
        '<input aria-label="' +
        h.name +
        '" type="checkbox" ' +
        (selected ? "checked " : "") +
        (ok ? "" : "disabled") +
        ">";
      return row(
        [
          ...(pick ? [check] : []),
          "<b>" + h.name + "</b>",
          ...h.stats,
          1 + Math.floor((h.xp || 0) / 100) + (h.points ? " (+" + h.points + ")" : ""),
          badge(statusOf(h)) + (statusOf(h) === "rest" ? " " + (h.ready - state.Now) + " с" : ""),
          h.power + " · +2 " + skills[h.bonus || 0],
        ],
        pick ? "" : "heroes/" + h.id,
        pick && ok ? 'data-pick="' + h.id + '" class="' + (selected ? "selected" : "") + '"' : "",
      );
    }),
  );
}
function callView(c) {
  const back = '<a href="#calls" class="back">← Все вызовы</a>';
  if (!c) return back;
  const missed = c.Status === "missed";
  const out =
    back +
    '<div class="line"><h1>' +
    esc(c.Title) +
    "</h1>" +
    (missed ? badge(c.Status, "Вызов пропущен") : badge(c.Status)) +
    "</div><p>" +
    esc(c.Text) +
    '</p><div class="muted">' +
    esc(c.District) +
    " · " +
    level[c.Level] +
    " · " +
    c.Source +
    (c.Until ? " · Осталось " + seconds(c) : "") +
    "</div>";
  if (missed) return out;
  if (c.Status !== "new")
    return (
      out +
      '<div class="box pad">Команда · ' +
      names(c.Team) +
      "　 Шанс · " +
      c.Chance +
      "%　 Опыт · +" +
      c.XP +
      "</div>" +
      (c.Status === "running" && state.Shift.Status === "active"
        ? btn("Отозвать команду", "calls/" + c.ID + "/cancel")
        : "")
    );
  chosen = chosen.filter((id) => heroes.some((h) => h.id === id && statusOf(h) === "free"));
  const sum = skills.map((_, i) =>
    heroes
      .filter((h) => chosen.includes(h.id))
      .reduce((n, h) => n + h.stats[i] + ((h.bonus || 0) === i ? 2 : 0), 0),
  );
  const percent = Math.floor(
    (100 * c.Need.reduce((n, v, i) => n + Math.min(v, sum[i]), 0)) / c.Need.reduce((a, b) => a + b),
  );
  const paused = state.Shift.Status !== "active";
  return (
    out +
    table(
      ["Навыки", ...skills],
      [
        row(["Нужно", ...c.Need]),
        row([
          "В команде",
          ...sum.map((v, i) => '<b class="' + (v < c.Need[i] ? "bad" : "good") + '">' + v + "</b>"),
        ]),
      ],
    ) +
    '<div class="line"><h2>Команда · ' +
    chosen.length +
    " из 3</h2><b>Шанс успеха " +
    percent +
    "%</b></div>" +
    roster(true) +
    '<div class="actions assign">' +
    btn(
      "Отправить на " + (10 + 10 * c.Level) + " с",
      "calls/" + c.ID + "/assign",
      true,
      paused || !chosen.length,
    ) +
    btn("Отменить вызов", "calls/" + c.ID + "/cancel", false, paused) +
    "</div>"
  );
}
function heroView(h) {
  if (!h) return roster();
  return (
    '<a class="back" href="#heroes">← Все герои</a><h1>' +
    h.name +
    "</h1><p>" +
    h.power +
    " · +2 " +
    skills[h.bonus || 0] +
    " на задании</p><b>Опыт " +
    (h.xp || 0) +
    " · Свободных очков " +
    (h.points || 0) +
    "</b>" +
    table(
      ["Навык", "Значение", "Повышение"],
      skills.map((v, i) =>
        row([
          v,
          h.stats[i],
          btn("+1", "heroes/" + h.id + "/upgrade/" + i, false, !h.points || h.stats[i] >= 10),
        ]),
      ),
    ) +
    "<h2>История героя</h2>" +
    historyTable((report.History || []).filter((e) => e.Team?.includes(h.id)))
  );
}
function historyTable(events) {
  return table(
    ["Смена", "Вызов", "Команда", "Исход", "Опыт"],
    [...events].reverse().map((e) => row([e.Shift, esc(e.Title), names(e.Team), badge(e.Status), e.XP])),
  );
}
function statsView() {
  const rating = heroes
    .map((h) => {
      const { Total = 0, Success = 0 } = report.Ranking?.[h.id] || {};
      return { h, Total, Success };
    })
    .sort((a, b) => b.Success - a.Success);
  return (
    '<h1>Статистика за все смены</h1><p class="muted">Рейтинг по числу успешных выездов. Итоги поступают через Kafka.</p>' +
    table(
      ["Герой", "Выезды", "Успехи", "Эффективность"],
      rating.map(({ h, Total, Success }) =>
        row(
          [h.name, Total, Success, Total ? Math.round((100 * Success) / Total) + "%" : "—"],
          "heroes/" + h.id,
        ),
      ),
    ) +
    "<h2>История</h2>" +
    historyTable(report.History || [])
  );
}
function render() {
  if (!state) return;
  const [tab, id] = (location.hash.slice(1) || "calls").split("/");
  document.querySelectorAll("nav a").forEach((a) => a.classList.toggle("active", a.hash === "#" + tab));
  const s = state.Shift,
    calls = s.Calls || [];
  const bar = controls(s);
  if ($("controls").dataset.last !== bar) {
    $("controls").innerHTML = bar;
    $("controls").dataset.last = bar;
  }
  const html =
    tab === "stats"
      ? statsView()
      : tab === "heroes"
        ? id
          ? heroView(heroes.find((h) => h.id === Number(id)))
          : "<h1>Супергерои</h1>" + roster()
        : id
          ? callView(calls.find((c) => c.ID === id))
          : callsView(calls);
  if (html !== lastView) {
    const scroll = [...document.querySelectorAll("#screen .box")].map((x) => x.scrollLeft);
    $("screen").innerHTML = html;
    lastView = html;
    document.querySelectorAll("#screen .box").forEach((x, i) => (x.scrollLeft = scroll[i] || 0));
  }
}
async function refresh() {
  const rev = ++version;
  try {
    const s = await api("state");
    const [team, stats] = await Promise.all([
      api("heroes"),
      /^#(stats|heroes)/.test(location.hash)
        ? api("statistics").catch((e) => {
            notice(e.message);
            return null;
          })
        : null,
    ]);
    if (rev !== version) return;
    state = s;
    heroes = team.heroes;
    if (stats) report = stats;
    signedIn(true);
    render();
  } catch (err) {
    if (state) notice(err.message);
    else {
      signedIn(false);
      if (!err.message.includes("Войдите")) $("authError").textContent = err.message;
    }
  }
}
async function action(act) {
  if (busy) return;
  if (act === "shift/end" && !confirm("Завершить смену и отменить непринятые вызовы?")) return;
  busy = true;
  version++;
  try {
    let body = {};
    if (act.endsWith("/assign")) body = { ids: chosen };
    if (act.includes("/upgrade/")) {
      body.skill = Number(act.split("/").pop());
      act = act.slice(0, -2);
    }
    const origin = location.hash;
    await api(act, body);
    if (act === "logout") {
      signedIn(false);
      location.hash = "";
      return;
    }
    if (act === "shift/start" || act === "shift/end" || act.startsWith("calls")) {
      chosen = [];
      if (origin === location.hash) location.hash = "calls";
    }
    await refresh();
  } catch (err) {
    notice(err.message);
  } finally {
    busy = false;
  }
}
$("logout").onclick = () => action("logout");
$("desk").onclick = (e) => {
  const el = e.target.closest("[data-go],[data-pick],[data-act]");
  if (!el) return;
  const { go, pick, act } = el.dataset;
  if (go) location.hash = go;
  if (act) action(act);
  if (pick) {
    const id = Number(pick);
    chosen = chosen.includes(id) ? chosen.filter((x) => x !== id) : [...chosen, id];
    render();
  }
};
$("desk").onkeydown = (e) => {
  if (e.key === "Enter" && e.target.dataset.go) e.target.click();
};
window.onhashchange = () => {
  chosen = [];
  lastView = "";
  window.scrollTo(0, 0);
  if (state) {
    render();
    refresh();
  }
};
refresh();
async function poll() {
  if (state && !busy && !document.hidden) await refresh();
  setTimeout(poll, 1000);
}
setTimeout(poll, 1000);
