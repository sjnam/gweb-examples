// 미닫이 블록 퍼즐의 브라우저 쪽.
// 셈은 서버(sliding-ui.gw)가 하고, 여기서는 그리고 마우스를 받는다.
// 블록은 {t, r, c, id}: 조각 이름, 기준 칸의 행과 열, 화면에서 쓰는 번호.
"use strict";

const NAMES = "123456789abcdef";
const $ = (id) => document.getElementById(id);
const sleep = (ms) => new Promise((ok) => setTimeout(ok, ms));

// ---------------------------------------------------------------- 상태

const state = {
  puzzle: null,         // {title, rows, cols, pieces:[{name, pattern, cells}], obst, start, goal}
  style: 2,
  tab: "examples",
  edit: { which: "start", tool: "place", piece: "1" },
  solve: null,          // 지금 보여 주는 풀이 {moves, positions, steps, counts, from}
  replay: { index: 0, blocks: [], busy: false, playing: false },
  play: null,           // {blocks, selected, moves, units, cur, history, done}
  hint: null,           // 손으로 두다가 물어 얻은 풀이
  running: null,        // 도는 풀이 요청의 AbortController
};

let nextId = 1;
const withIds = (bs) => bs.map((b) => ({ t: b.t, r: b.r, c: b.c, id: nextId++ }));
const bare = (bs) => bs.map((b) => ({ t: b.t, r: b.r, c: b.c }));
const canonical = (bs) => bs.slice().sort((x, y) => x.r - y.r || x.c - y.c);
const configKey = (bs) => canonical(bs).map((b) => `${b.t}${b.r},${b.c}`).join(" ");

// 무늬 "111/01"을 기준 칸에서 잰 (행, 열) 변위들로 바꾼다. 서버의 shapeMap과 같다.
function patternCells(pattern) {
  const cells = [];
  let r = 0, c = 0, base = null;
  for (const ch of pattern) {
    if (ch === "1") {
      if (!base) base = [r, c];
      cells.push([r - base[0], c - base[1]]);
      c++;
    } else if (ch === "0") c++;
    else if (ch === "/") { r++; c = 0; }
  }
  return cells;
}

// 서버의 빈 목록은 JSON에서 null로 온다.
function normalize(p) {
  for (const k of ["pieces", "obst", "start", "goal"]) p[k] = p[k] || [];
  for (const q of p.pieces) q.cells = patternCells(q.pattern);
  return p;
}

function shapeOf(t) {
  const p = state.puzzle.pieces.find((q) => q.name === t);
  return p ? p.cells : [];
}

function cellsOf(b, dr = 0, dc = 0) {
  return shapeOf(b.t).map(([er, ec]) => [b.r + er + dr, b.c + ec + dc]);
}

// 판의 칸마다 무엇이 있는지: undefined는 빈칸, "x"는 막힌 칸, 그 밖은 블록.
function occupancy(blocks, skip) {
  const { rows, cols, obst } = state.puzzle;
  const own = new Array(rows * cols);
  for (const [r, c] of obst) own[r * cols + c] = "x";
  for (const b of blocks) {
    if (skip && skip.has(b.id)) continue;
    for (const [r, c] of cellsOf(b)) {
      if (r >= 0 && r < rows && c >= 0 && c < cols) own[r * cols + c] = b;
    }
  }
  return own;
}

// 블록들 movers를 (dr, dc)만큼 옮겨도 되는가?
function fits(blocks, movers, dr, dc) {
  const { rows, cols } = state.puzzle;
  const own = occupancy(blocks, new Set(movers.map((b) => b.id)));
  for (const b of movers) {
    for (const [r, c] of cellsOf(b, dr, dc)) {
      if (r < 0 || r >= rows || c < 0 || c >= cols || own[r * cols + c] !== undefined) return false;
    }
  }
  return true;
}

// ---------------------------------------------------------------- 서버

async function api(path, body) {
  const opt = body === undefined ? {} : {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
  const res = await fetch(path, opt);
  const j = await res.json();
  if (!res.ok) throw new Error(j.error || res.statusText);
  return j;
}

function modelOf(p, start) {
  return {
    title: p.title, rows: p.rows, cols: p.cols,
    pieces: p.pieces.map((q) => ({ name: q.name, pattern: q.pattern })),
    obst: p.obst,
    start: bare(start || p.start),
    goal: bare(p.goal),
  };
}

// 엔진을 부르고, 한 줄짜리 JSON 알림이 올 때마다 onEvent를 부른다.
async function solve(model, style, onEvent, signal) {
  const res = await fetch("/api/solve", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ puzzle: model, style }),
    signal,
  });
  if (!res.ok) {
    const j = await res.json().catch(() => ({}));
    throw new Error(j.error || res.statusText);
  }
  const reader = res.body.getReader();
  const dec = new TextDecoder();
  let buf = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buf += dec.decode(value, { stream: true });
    let i;
    while ((i = buf.indexOf("\n")) >= 0) {
      const line = buf.slice(0, i);
      buf = buf.slice(i + 1);
      if (line) onEvent(JSON.parse(line));
    }
  }
}

// ---------------------------------------------------------------- 판 그리기

class Board {
  constructor(el, { maxW, maxH, minCell, maxCell }) {
    this.el = el;
    this.limits = { maxW, maxH, minCell, maxCell };
    this.els = new Map(); // 블록 번호 -> div
    this.ghost = null;
  }

  setup(puzzle) {
    const { rows, cols, obst } = puzzle;
    const { maxW, maxH, minCell, maxCell } = this.limits;
    const w = typeof maxW === "function" ? maxW() : maxW;
    this.cell = Math.max(minCell, Math.min(maxCell, Math.floor(Math.min(w / cols, maxH / rows))));
    this.gap = Math.max(1, Math.round(this.cell * 0.06));
    this.rows = rows; this.cols = cols;
    this.el.textContent = "";
    this.el.style.width = `${cols * this.cell + 4}px`;
    this.el.style.height = `${rows * this.cell + 4}px`;
    const bg = document.createElement("div");
    bg.className = "bg";
    const blocked = new Set(obst.map(([r, c]) => r * cols + c));
    for (let r = 0; r < rows; r++) {
      for (let c = 0; c < cols; c++) {
        const d = document.createElement("div");
        d.className = blocked.has(r * cols + c) ? "cell obst" : "cell";
        Object.assign(d.style, {
          left: `${c * this.cell}px`, top: `${r * this.cell}px`,
          width: `${this.cell}px`, height: `${this.cell}px`,
        });
        bg.appendChild(d);
      }
    }
    this.el.appendChild(bg);
    this.layer = document.createElement("div");
    this.el.appendChild(this.layer);
    this.els.clear();
    this.ghost = null;
  }

  // 블록 하나의 div를 짓는다. 이웃한 칸 쪽으로는 틈 없이 붙인다.
  makeBlock(b) {
    const cells = shapeOf(b.t);
    const on = new Set(cells.map(([r, c]) => `${r},${c}`));
    const has = (r, c) => on.has(`${r},${c}`);
    const { cell, gap } = this;
    const d = document.createElement("div");
    d.className = "block";
    d.style.setProperty("--pc", `var(--p${NAMES.indexOf(b.t) + 1})`);
    for (const [r, c] of cells) {
      const x = document.createElement("div");
      x.className = "bc";
      const l = has(r, c - 1) ? 0 : gap, rt = has(r, c + 1) ? 0 : gap;
      const t = has(r - 1, c) ? 0 : gap, bt = has(r + 1, c) ? 0 : gap;
      Object.assign(x.style, {
        left: `${c * cell + l}px`, top: `${r * cell + t}px`,
        width: `${cell - l - rt}px`, height: `${cell - t - bt}px`,
        borderRadius: `${t && l ? 3 : 0}px ${t && rt ? 3 : 0}px ${bt && rt ? 3 : 0}px ${bt && l ? 3 : 0}px`,
      });
      d.appendChild(x);
    }
    if (cell >= 16) {
      const lab = document.createElement("div");
      lab.className = "label";
      lab.textContent = b.t;
      Object.assign(lab.style, {
        left: "0px", top: "0px", width: `${cell}px`, height: `${cell}px`,
        fontSize: `${Math.round(cell * 0.38)}px`,
      });
      d.appendChild(lab);
    }
    return d;
  }

  // 블록들을 그린다. 번호가 같은 div는 다시 써서 움직임이 이어지게 한다.
  render(blocks, ms = 0, marks = {}) {
    const seen = new Set();
    for (const b of blocks) {
      let d = this.els.get(b.id);
      if (!d || d.dataset.t !== b.t) {
        if (d) d.remove();
        d = this.makeBlock(b);
        d.dataset.t = b.t;
        d.dataset.id = b.id;
        this.layer.appendChild(d);
        this.els.set(b.id, d);
      }
      d.style.transitionDuration = `${ms}ms`;
      d.style.transform = `translate(${b.c * this.cell}px, ${b.r * this.cell}px)`;
      d.classList.toggle("selected", !!(marks.selected && marks.selected.has(b.id)));
      d.classList.toggle("bad", !!(marks.bad && marks.bad.has(b.id)));
      seen.add(b.id);
    }
    for (const [id, d] of this.els) {
      if (!seen.has(id)) { d.remove(); this.els.delete(id); }
    }
  }

  showGhost(b, ok) {
    if (!this.ghost || this.ghost.dataset.t !== b.t) {
      if (this.ghost) this.ghost.remove();
      this.ghost = this.makeBlock(b);
      this.ghost.classList.add("ghost");
      this.ghost.dataset.t = b.t;
      this.layer.appendChild(this.ghost);
    }
    this.ghost.classList.toggle("bad", !ok);
    this.ghost.style.transform = `translate(${b.c * this.cell}px, ${b.r * this.cell}px)`;
  }

  hideGhost() {
    if (this.ghost) { this.ghost.remove(); this.ghost = null; }
  }

  cellAt(ev) {
    const box = this.el.getBoundingClientRect();
    const x = ev.clientX - box.left - 2, y = ev.clientY - box.top - 2;
    const r = Math.floor(y / this.cell), c = Math.floor(x / this.cell);
    return r >= 0 && r < this.rows && c >= 0 && c < this.cols ? [r, c] : null;
  }

  blockIdAt(ev) {
    const d = ev.target.closest(".block:not(.ghost)");
    return d ? Number(d.dataset.id) : null;
  }

  shake() {
    this.el.classList.remove("shake");
    void this.el.offsetWidth;
    this.el.classList.add("shake");
  }
}

const board = new Board($("board"), {
  maxW: () => Math.min(620, $("board").parentElement.clientWidth - 200),
  maxH: 560, minCell: 18, maxCell: 72,
});
const thumb = new Board($("thumb"), { maxW: 150, maxH: 170, minCell: 6, maxCell: 28 });

// ---------------------------------------------------------------- 화면 고르기

function setStatus(text, cls = "") {
  const s = $("status");
  s.textContent = text;
  s.className = `status ${cls}`;
}

function setMsg(id, text, cls = "") {
  $(id).textContent = text;
  $(id).className = `msg ${cls}`;
}

// 퍼즐이나 방식이 바뀌었다. 도는 풀이를 멈추고, 풀이와 손으로 둔 것을 버린다.
function clearSolveView() {
  if (state.running) { state.running.stale = true; state.running.abort(); state.running = null; }
  stopClock();
  state.solve = null;
  state.hint = null;
  state.play = null;
  stopReplay();
  drawChart([], null);
  setMsg("s-msg", "");
  $("s-clock").textContent = "";
}

// 퍼즐을 통째로 바꾸었다.
function puzzleChanged() {
  for (const q of state.puzzle.pieces) q.cells = patternCells(q.pattern);
  clearSolveView();
  specEdited = false;
  $("ptitle").textContent = state.puzzle.title || "제목 없는 퍼즐";
  board.setup(state.puzzle);
  thumb.setup(state.puzzle);
  refresh();
}

function refresh() {
  const tab = state.tab;
  document.querySelectorAll(".tabs button").forEach((b) => {
    b.setAttribute("aria-selected", String(b.dataset.tab === tab));
  });
  document.querySelectorAll(".tabpanel").forEach((p) => { p.hidden = p.id !== `tab-${tab}`; });
  board.el.classList.toggle("edit", tab === "edit");
  board.hideGhost();
  const p = state.puzzle;
  if (!p) return;
  let label = "", thumbOf = p.goal, thumbLabel = "마지막 배치";
  if (tab === "edit") {
    const which = state.edit.which;
    label = which === "start" ? "처음 배치를 고치는 중" : "마지막 배치를 고치는 중";
    board.render(withStableIds(p[which]), 0, { bad: badBlocks(p[which]) });
    if (which === "goal") { thumbOf = p.start; thumbLabel = "처음 배치"; }
    refreshEdit();
  } else if (tab === "solve") {
    label = state.solve ? `풀이 ${state.replay.index} / ${state.solve.moves}수` : "처음 배치";
    if (state.solve) board.render(state.replay.blocks);
    else board.render(withStableIds(p.start));
    refreshSolve();
  } else if (tab === "play") {
    if (!state.play) resetPlay();
    label = "손으로 두는 중";
    board.render(state.play.blocks, 0, { selected: state.play.selected });
    refreshPlay();
  } else {
    label = "처음 배치";
    board.render(withStableIds(p.start));
  }
  $("mode-label").textContent = label;
  $("thumb-label").textContent = thumbLabel;
  thumb.render(withStableIds(thumbOf));
}

// 편집 화면에서는 블록 목록이 자주 바뀌므로, 배열의 자리로 번호를 매긴다.
const stableIds = new WeakMap();
function withStableIds(bs) {
  return bs.map((b) => {
    if (!stableIds.has(b)) stableIds.set(b, nextId++);
    return { t: b.t, r: b.r, c: b.c, id: stableIds.get(b) };
  });
}

function selectTab(tab) {
  if (state.tab === "solve" && tab !== "solve") stopReplay();
  state.tab = tab;
  refresh();
  if (tab === "edit" && !specEdited) formatNow();
}

// ---------------------------------------------------------------- 예제

async function loadExamples() {
  let list;
  try {
    list = await api("/api/examples");
  } catch (e) {
    setStatus(`예제를 받지 못했다: ${e.message}`, "err");
    return;
  }
  const ul = $("example-list");
  ul.textContent = "";
  for (const ex of list) {
    normalize(ex.puzzle);
    const li = document.createElement("li");
    const mini = document.createElement("div");
    mini.className = "board small mini";
    const name = document.createElement("b");
    name.textContent = `${ex.name} · 방식 ${ex.style}`;
    const note = document.createElement("span");
    note.textContent = ex.note;
    li.append(mini, name, note);
    li.addEventListener("click", () => {
      state.puzzle = structuredClone(ex.puzzle);
      setStyle(ex.style);
      puzzleChanged();
      state.tab = "solve";
      refresh();
      setStatus(`예제 ‘${ex.name}’. ‘풀기’를 누르면 엔진이 푼다.`);
    });
    ul.appendChild(li);
    // 작은 그림
    const save = state.puzzle;
    state.puzzle = ex.puzzle;
    const b = new Board(mini, { maxW: 90, maxH: 90, minCell: 5, maxCell: 18 });
    b.setup(ex.puzzle);
    b.render(withIds(ex.puzzle.start));
    state.puzzle = save;
  }
  if (!state.puzzle && list.length) {
    state.puzzle = structuredClone(list[0].puzzle);
    setStyle(list[0].style);
    puzzleChanged();
    setStatus("예제를 하나 고르거나, ‘편집’에서 퍼즐을 그려 보라.");
  }
}

// ---------------------------------------------------------------- 방식

function setStyle(s) {
  state.style = s;
  $("style").value = String(s);
}

$("style").addEventListener("change", () => {
  state.style = Number($("style").value);
  clearSolveView();
  refresh();
  setStatus(`방식 ${state.style}로 바꾸었다.`);
});

// ---------------------------------------------------------------- 편집

function badBlocks(bs) {
  // 판 밖으로 나가거나 겹치거나 막힌 칸에 놓인 블록
  const { rows, cols } = state.puzzle;
  const own = new Map();
  const bad = new Set();
  const obst = new Set(state.puzzle.obst.map(([r, c]) => r * cols + c));
  const ids = withStableIds(bs);
  for (const b of ids) {
    for (const [r, c] of cellsOf(b)) {
      const k = r * cols + c;
      if (r < 0 || r >= rows || c < 0 || c >= cols || obst.has(k)) { bad.add(b.id); continue; }
      if (own.has(k)) { bad.add(b.id); bad.add(own.get(k)); } else own.set(k, b.id);
    }
  }
  return bad;
}

function refreshEdit() {
  const p = state.puzzle;
  $("e-title").value = p.title;
  $("e-rows").value = p.rows;
  $("e-cols").value = p.cols;
  document.querySelectorAll("#e-which button").forEach((b) => {
    b.classList.toggle("on", b.dataset.which === state.edit.which);
  });
  document.querySelectorAll("#e-tool button").forEach((b) => {
    b.classList.toggle("on", b.dataset.tool === state.edit.tool);
  });
  renderPieces();
}

function renderPieces() {
  const ul = $("pieces");
  ul.textContent = "";
  const p = state.puzzle;
  for (const q of p.pieces) {
    const li = document.createElement("li");
    li.classList.toggle("on", q.name === state.edit.piece);
    li.style.setProperty("--pc", `var(--p${NAMES.indexOf(q.name) + 1})`);
    const nS = p.start.filter((b) => b.t === q.name).length;
    const nG = p.goal.filter((b) => b.t === q.name).length;
    const head = document.createElement("div");
    head.className = "pname";
    head.innerHTML = `<i></i><b></b>`;
    head.querySelector("b").textContent = `조각 ${q.name}`;
    const grid = document.createElement("div");
    grid.className = "pgrid";
    const on = patternMatrix(q.pattern);
    for (let r = 0; r < 5; r++) {
      for (let c = 0; c < 5; c++) {
        const s = document.createElement("span");
        s.classList.toggle("on", on[r][c]);
        s.title = "누르면 칸을 켜고 끈다";
        s.addEventListener("click", (ev) => {
          ev.stopPropagation();
          on[r][c] = !on[r][c];
          const pat = matrixPattern(on);
          if (!pat) { setMsg("e-msg", "조각에는 칸이 하나는 있어야 한다.", "err"); return; }
          q.pattern = pat;
          q.cells = patternCells(pat);
          edited();
        });
        grid.appendChild(s);
      }
    }
    const count = document.createElement("span");
    count.className = `pcount${nS !== nG ? " bad" : ""}`;
    count.textContent = `${nS} / ${nG}개`;
    count.title = "처음 배치 / 마지막 배치의 블록 수";
    const del = document.createElement("button");
    del.className = "pdel";
    del.textContent = "지우기";
    del.addEventListener("click", (ev) => {
      ev.stopPropagation();
      p.pieces = p.pieces.filter((x) => x !== q);
      p.start = p.start.filter((b) => b.t !== q.name);
      p.goal = p.goal.filter((b) => b.t !== q.name);
      if (state.edit.piece === q.name) state.edit.piece = p.pieces[0] ? p.pieces[0].name : "";
      edited();
    });
    li.append(head, grid, count, del);
    li.addEventListener("click", () => {
      state.edit.piece = q.name;
      state.edit.tool = "place";
      refreshEdit();
    });
    ul.appendChild(li);
  }
}

function patternMatrix(pattern) {
  const m = Array.from({ length: 5 }, () => new Array(5).fill(false));
  let r = 0, c = 0;
  for (const ch of pattern) {
    if (ch === "/") { r++; c = 0; continue; }
    if (ch === "1" && r < 5 && c < 5) m[r][c] = true;
    c++;
  }
  return m;
}

function matrixPattern(m) {
  let r0 = 5, r1 = -1, c0 = 5;
  m.forEach((row, r) => row.forEach((v, c) => {
    if (v) { r0 = Math.min(r0, r); r1 = Math.max(r1, r); c0 = Math.min(c0, c); }
  }));
  if (r1 < 0) return "";
  const rows = [];
  for (let r = r0; r <= r1; r++) {
    const last = m[r].lastIndexOf(true);
    rows.push(last < c0 ? "" : m[r].slice(c0, last + 1).map((v) => (v ? "1" : "0")).join(""));
  }
  return rows.join("/");
}

// 무언가 고쳤다. 다시 그리고, 서버에게 명세로 적어 달라고 한다.
let formatTimer = 0;
let specEdited = false;
function edited() {
  clearSolveView();
  $("ptitle").textContent = state.puzzle.title || "제목 없는 퍼즐";
  board.setup(state.puzzle);
  thumb.setup(state.puzzle);
  refresh();
  clearTimeout(formatTimer);
  formatTimer = setTimeout(formatNow, 150);
}

async function formatNow() {
  try {
    const { spec } = await api("/api/format", modelOf(state.puzzle));
    if (!specEdited) $("spec").value = spec;
    setMsg("e-msg", "좋다. 엔진이 받을 수 있는 퍼즐이다.", "good");
  } catch (e) {
    setMsg("e-msg", `${e.message}. 아래 글은 마지막으로 옳았던 때의 것이다.`, "err");
  }
}

$("board").addEventListener("pointermove", (ev) => {
  if (state.tab !== "edit" || state.edit.tool !== "place" || !state.edit.piece) return;
  const at = board.cellAt(ev);
  if (!at || board.blockIdAt(ev) !== null) { board.hideGhost(); return; }
  const b = { t: state.edit.piece, r: at[0], c: at[1] };
  board.showGhost(b, canPlace(b));
});
$("board").addEventListener("pointerleave", () => board.hideGhost());

function canPlace(b) {
  const bs = state.puzzle[state.edit.which];
  const { rows, cols } = state.puzzle;
  const own = occupancy(withStableIds(bs));
  return cellsOf(b).every(([r, c]) =>
    r >= 0 && r < rows && c >= 0 && c < cols && own[r * cols + c] === undefined);
}

function editClick(ev) {
  const p = state.puzzle;
  const bs = p[state.edit.which];
  const id = board.blockIdAt(ev);
  if (id !== null) {
    const k = withStableIds(bs).findIndex((b) => b.id === id);
    if (k >= 0) bs.splice(k, 1);
    edited();
    return;
  }
  const at = board.cellAt(ev);
  if (!at) return;
  const [r, c] = at;
  if (state.edit.tool === "obst") {
    const k = p.obst.findIndex(([y, x]) => y === r && x === c);
    if (k >= 0) p.obst.splice(k, 1);
    else {
      const used = [p.start, p.goal].some((list) =>
        withStableIds(list).some((b) => cellsOf(b).some(([y, x]) => y === r && x === c)));
      if (used) { setMsg("e-msg", "블록이 있는 칸은 막을 수 없다.", "err"); return; }
      p.obst.push([r, c]);
      p.obst.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
    }
    edited();
    return;
  }
  if (!state.edit.piece) { setMsg("e-msg", "먼저 조각을 더하라.", "err"); return; }
  const b = { t: state.edit.piece, r, c };
  if (!canPlace(b)) { board.shake(); return; }
  bs.push(b);
  edited();
}

document.querySelectorAll("#e-which button").forEach((b) => b.addEventListener("click", () => {
  state.edit.which = b.dataset.which;
  refresh();
}));
document.querySelectorAll("#e-tool button").forEach((b) => b.addEventListener("click", () => {
  state.edit.tool = b.dataset.tool;
  refresh();
}));

$("e-title").addEventListener("change", () => {
  state.puzzle.title = $("e-title").value;
  edited();
});

function resize() {
  const p = state.puzzle;
  const rows = Math.max(1, Math.min(16, Number($("e-rows").value) || 1));
  const cols = Math.max(1, Math.min(16, Number($("e-cols").value) || 1));
  if (rows * cols > 256) { setMsg("e-msg", "칸은 256개까지다.", "err"); refreshEdit(); return; }
  p.rows = rows; p.cols = cols;
  const inside = (b) => cellsOf(b).every(([r, c]) => r < rows && c < cols);
  p.start = p.start.filter(inside);
  p.goal = p.goal.filter(inside);
  p.obst = p.obst.filter(([r, c]) => r < rows && c < cols);
  edited();
}
$("e-rows").addEventListener("change", resize);
$("e-cols").addEventListener("change", resize);

$("e-add-piece").addEventListener("click", () => {
  const p = state.puzzle;
  const name = [...NAMES].find((n) => !p.pieces.some((q) => q.name === n));
  if (!name) { setMsg("e-msg", "조각은 열다섯 종류까지다.", "err"); return; }
  p.pieces.push({ name, pattern: "1", cells: [[0, 0]] });
  state.edit.piece = name;
  state.edit.tool = "place";
  edited();
});

$("e-copy").addEventListener("click", () => {
  state.puzzle.goal = state.puzzle.start.map((b) => ({ ...b }));
  state.edit.which = "goal";
  edited();
});

$("e-clear").addEventListener("click", () => {
  state.puzzle[state.edit.which] = [];
  edited();
});

$("spec").addEventListener("input", () => { specEdited = true; });

$("e-import").addEventListener("click", async () => {
  try {
    const p = await api("/api/parse", { spec: $("spec").value });
    specEdited = false;
    state.puzzle = normalize(p);
    state.edit.piece = p.pieces[0] ? p.pieces[0].name : "";
    puzzleChanged();
    formatNow();
    setMsg("e-msg", "읽어 들였다.", "good");
  } catch (e) {
    setMsg("e-msg", e.message, "err");
  }
});

$("e-copyspec").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText($("spec").value);
    setMsg("e-msg", "베꼈다.", "good");
  } catch {
    $("spec").select();
  }
});

// ---------------------------------------------------------------- 풀이

function refreshSolve() {
  const running = !!state.running;
  $("s-run").textContent = running ? "멈추기" : "풀기";
  $("s-run").classList.toggle("primary", !running);
  const sv = state.solve;
  $("s-replay").hidden = !sv || sv.moves === 0;
  if (sv) {
    const i = state.replay.index;
    $("r-slider").max = String(sv.moves);
    $("r-slider").value = String(i);
    $("r-pos").textContent = `${i} / ${sv.moves}수${sv.from ? ` · ${sv.from}` : ""}`;
    $("r-play").textContent = state.replay.playing ? "⏸" : "▶";
    $("mode-label").textContent = `풀이 ${i} / ${sv.moves}수`;
  }
}

let clockTimer = 0;
function startClock() {
  const t0 = performance.now();
  clearInterval(clockTimer);
  const tick = () => { $("s-clock").textContent = `${((performance.now() - t0) / 1000).toFixed(1)}초`; };
  tick();
  clockTimer = setInterval(tick, 100);
}
function stopClock() { clearInterval(clockTimer); }

$("s-run").addEventListener("click", async () => {
  if (state.running) { state.running.abort(); return; }
  const ctl = new AbortController();
  state.running = ctl;
  state.solve = null;
  stopReplay();
  const counts = [];
  let restarted = false;
  drawChart([], null);
  setMsg("s-msg", "엔진을 부른다…");
  startClock();
  refresh();
  let final = null;
  try {
    await solve(modelOf(state.puzzle), state.style, (e) => {
      switch (e.kind) {
        case "wait": setMsg("s-msg", "다른 풀이가 끝나기를 기다린다…"); break;
        case "start": setMsg("s-msg", "엔진이 너비 우선 탐색을 하고 있다…"); break;
        case "level":
          if (!restarted) setMsg("s-msg", `거리 ${e.d}의 배치를 찾고 있다…`);
          break;
        case "count": if (!restarted) counts[e.d] = e.count; break;
        case "restart":
          restarted = true;
          setMsg("s-msg", `기억이 모자라 거리 ${e.d}에 이르는 길을 다시 찾는다…`);
          break;
        default: final = e;
      }
    }, ctl.signal);
  } catch (err) {
    if (err.name === "AbortError") final = { kind: "abort" };
    else final = { kind: "error", text: err.message };
  }
  if (ctl.stale) return; // 퍼즐이 바뀌어 버린 풀이
  state.running = null;
  stopClock();
  finishSolve(final, counts);
});

function finishSolve(e, counts) {
  const total = counts.reduce((a, b) => a + (b || 0), 0);
  if (!e) e = { kind: "error", text: "엔진이 아무 말 없이 끝났다." };
  switch (e.kind) {
    case "solved":
      loadSolution(e, counts, "");
      setMsg("s-msg", e.d === 0
        ? "처음 배치가 이미 마지막 배치다."
        : `최단 ${e.d}수. 앞선 거리에서 배치 ${total.toLocaleString()}개를 보았다.`, "good");
      setStatus(`방식 ${state.style}로 ${e.d}수 만에 풀린다.`, "good");
      break;
    case "unsolvable":
      setMsg("s-msg", `답이 없다. 처음 배치에서 닿는 배치는 거리 ${e.d}까지 모두 ${total.toLocaleString()}개다.`, "err");
      setStatus(`방식 ${state.style}로는 마지막 배치에 닿을 수 없다.`, "err");
      break;
    case "giveup":
      setMsg("s-msg", `거리 ${e.d}까지 찾고도 답을 못 찾았다(엔진의 한도).`, "err");
      break;
    case "abort":
      setMsg("s-msg", "멈추었다.");
      break;
    default:
      setMsg("s-msg", e.text || "알 수 없는 잘못", "err");
  }
  drawChart(counts, e.kind === "solved" ? e.d : null);
  refresh();
}

function loadSolution(e, counts, from) {
  state.solve = { moves: e.d, positions: e.positions, steps: e.steps, counts, from };
  state.replay.index = 0;
  state.replay.blocks = withIds(e.positions[0]);
}

// 재생

function stopReplay() {
  state.replay.playing = false;
}

function speed() { return Number($("r-speed").value); }

async function stepForward() {
  const sv = state.solve, rp = state.replay;
  if (!sv || rp.busy || rp.index >= sv.moves) return false;
  rp.busy = true;
  const m = sv.steps[rp.index];
  if (m.path) {
    const movers = m.blocks.map((i) => rp.blocks[i]);
    const dt = Math.max(40, Math.min(speed(), 1400 / m.path.length));
    for (const [dr, dc] of m.path) {
      for (const b of movers) { b.r += dr; b.c += dc; }
      board.render(rp.blocks, dt);
      await sleep(dt + 15);
    }
  }
  rp.index++;
  rp.blocks = canonical(rp.blocks);
  if (!m.path || configKey(rp.blocks) !== configKey(sv.positions[rp.index])) {
    rp.blocks = withIds(sv.positions[rp.index]);
    board.render(rp.blocks);
  }
  rp.busy = false;
  refreshSolve();
  return true;
}

async function stepBack() {
  const sv = state.solve, rp = state.replay;
  if (!sv || rp.busy || rp.index === 0) return;
  rp.busy = true;
  const m = sv.steps[rp.index - 1];
  const prev = sv.positions[rp.index - 1];
  if (m.path) {
    const tot = m.path.reduce((a, [dr, dc]) => [a[0] + dr, a[1] + dc], [0, 0]);
    const used = new Set();
    const movers = m.blocks.map((i) => {
      const want = prev[i];
      const b = rp.blocks.find((x) => !used.has(x.id) && x.t === want.t &&
        x.r === want.r + tot[0] && x.c === want.c + tot[1]);
      if (b) used.add(b.id);
      return b;
    });
    if (movers.every(Boolean)) {
      const dt = Math.max(40, Math.min(speed(), 1400 / m.path.length));
      for (const [dr, dc] of m.path.slice().reverse()) {
        for (const b of movers) { b.r -= dr; b.c -= dc; }
        board.render(rp.blocks, dt);
        await sleep(dt + 15);
      }
    }
  }
  rp.index--;
  rp.blocks = canonical(rp.blocks);
  if (configKey(rp.blocks) !== configKey(prev)) {
    rp.blocks = withIds(prev);
    board.render(rp.blocks);
  }
  rp.busy = false;
  refreshSolve();
}

function jumpTo(k) {
  const sv = state.solve, rp = state.replay;
  if (!sv || rp.busy) return;
  rp.index = Math.max(0, Math.min(sv.moves, k));
  rp.blocks = withIds(sv.positions[rp.index]);
  board.render(rp.blocks);
  refreshSolve();
}

async function playAll() {
  const rp = state.replay;
  if (rp.playing) { rp.playing = false; refreshSolve(); return; }
  if (state.solve && rp.index >= state.solve.moves) jumpTo(0);
  rp.playing = true;
  refreshSolve();
  while (rp.playing && state.tab === "solve") {
    const moved = await stepForward();
    if (!moved) break;
    await sleep(speed() / 2);
  }
  rp.playing = false;
  refreshSolve();
}

$("r-first").addEventListener("click", () => { stopReplay(); jumpTo(0); });
$("r-last").addEventListener("click", () => { stopReplay(); jumpTo(state.solve ? state.solve.moves : 0); });
$("r-next").addEventListener("click", () => { stopReplay(); stepForward(); });
$("r-prev").addEventListener("click", () => { stopReplay(); stepBack(); });
$("r-play").addEventListener("click", playAll);
$("r-slider").addEventListener("input", () => { stopReplay(); jumpTo(Number($("r-slider").value)); });

// 거리마다 새로 찾은 배치의 수. 막대 하나짜리 계열이라 색은 하나다.
function drawChart(counts, solvedAt) {
  const box = $("s-chart");
  box.textContent = "";
  const n = counts.length;
  if (!n) { box.hidden = true; return; }
  box.hidden = false;
  const h4 = document.createElement("h4");
  h4.textContent = "거리마다 새로 찾은 배치의 수";
  box.appendChild(h4);
  const W = 360, H = 130, padL = 44, padB = 18, padT = 6;
  const max = Math.max(...counts.map((x) => x || 0), 1);
  const slot = (W - padL) / n;
  const gap = slot >= 6 ? 2 : slot >= 3 ? 1 : 0;
  const bw = Math.max(0.5, slot - gap);
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", `0 0 ${W} ${H}`);
  svg.setAttribute("role", "img");
  svg.setAttribute("aria-label", `거리 0부터 ${n - 1}까지의 배치 수, 가장 많은 것은 ${max}개`);
  const el = (tag, attrs, text) => {
    const e = document.createElementNS(ns, tag);
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
    if (text !== undefined) e.textContent = text;
    svg.appendChild(e);
    return e;
  };
  const y0 = H - padB, ph = y0 - padT;
  el("line", { class: "axis", x1: padL, x2: W, y1: y0, y2: y0 });
  el("text", { x: padL - 6, y: padT + 8, "text-anchor": "end" }, max.toLocaleString());
  el("text", { x: padL - 6, y: y0, "text-anchor": "end" }, "0");
  const ticks = new Set([0, n - 1, Math.floor((n - 1) / 2)]);
  for (const k of ticks) {
    el("text", { x: padL + slot * k + bw / 2, y: H - 4, "text-anchor": "middle" }, String(k));
  }
  const tip = $("tip");
  counts.forEach((v, k) => {
    const x = padL + slot * k;
    const bh = Math.max(v ? 1 : 0, (ph * (v || 0)) / max);
    const r = Math.min(4, bw / 2, bh);
    const hit = el("rect", { class: "slot", x, y: padT, width: slot, height: ph });
    // 아래는 판판하고 위 끝만 둥근 막대
    el("path", {
      class: "bar",
      d: `M${x},${y0} V${y0 - bh + r} Q${x},${y0 - bh} ${x + r},${y0 - bh} H${x + bw - r} ` +
         `Q${x + bw},${y0 - bh} ${x + bw},${y0 - bh + r} V${y0} Z`,
    });
    hit.addEventListener("pointermove", (ev) => {
      tip.hidden = false;
      tip.textContent = `거리 ${k}: ${(v || 0).toLocaleString()}개`;
      tip.style.left = `${ev.clientX + 12}px`;
      tip.style.top = `${ev.clientY - 28}px`;
    });
    hit.addEventListener("pointerleave", () => { tip.hidden = true; });
  });
  box.appendChild(svg);
  const det = document.createElement("details");
  det.innerHTML = "<summary>표로 보기</summary>";
  const wrap = document.createElement("div");
  wrap.className = "tablewrap";
  const tbl = document.createElement("table");
  tbl.innerHTML = "<tr><th>거리</th><th>배치 수</th></tr>" +
    counts.map((v, k) => `<tr><td>${k}</td><td>${(v || 0).toLocaleString()}</td></tr>`).join("");
  wrap.appendChild(tbl);
  det.appendChild(wrap);
  box.appendChild(det);
  if (solvedAt !== null) {
    const p = document.createElement("p");
    p.className = "hint";
    p.textContent = `거리 ${solvedAt}에서 마지막 배치를 만나 탐색을 멈추었다.`;
    box.appendChild(p);
  }
}

// ---------------------------------------------------------------- 손으로 두기

function resetPlay() {
  state.play = {
    blocks: withIds(state.puzzle.start),
    selected: new Set(),
    moves: 0, units: 0,
    cur: null,          // 지금 이어지는 수: {key, dir}
    history: [],
    done: false,
  };
  $("p-show").hidden = true;
  setMsg("p-msg", "");
}

function refreshPlay() {
  const pl = state.play;
  $("p-moves").textContent = String(pl.moves);
  $("p-units").textContent = pl.units ? `(한 칸 걸음 ${pl.units}번)` : "";
  $("p-undo").disabled = pl.history.length === 0;
  $("p-show").hidden = !state.hint;
}

// 고른 블록들을 한 칸 민다. 몇 수째인지는 방식의 규칙으로 정한다.
function stepSelection(dr, dc) {
  const pl = state.play;
  const movers = pl.blocks.filter((b) => pl.selected.has(b.id));
  if (!movers.length) return false;
  if (!fits(pl.blocks, movers, dr, dc)) return false;
  pl.history.push({
    blocks: pl.blocks.map((b) => ({ ...b })), moves: pl.moves, units: pl.units, cur: pl.cur,
  });
  for (const b of movers) { b.r += dr; b.c += dc; }
  const key = movers.map((b) => b.id).sort((a, b) => a - b).join(",");
  const dir = `${dr},${dc}`;
  const kind = state.style % 3;
  const same = pl.cur && pl.cur.key === key && (kind === 2 || (kind === 1 && pl.cur.dir === dir));
  if (!same) pl.moves++;
  pl.cur = { key, dir };
  pl.units++;
  state.hint = null;
  board.render(pl.blocks, 110, { selected: pl.selected });
  checkWin();
  refreshPlay();
  return true;
}

function checkWin() {
  const pl = state.play;
  if (configKey(pl.blocks) === configKey(state.puzzle.goal)) {
    pl.done = true;
    const best = state.solve && !state.solve.from ? `최단은 ${state.solve.moves}수다.` : "";
    setMsg("p-msg", `마지막 배치에 닿았다! ${pl.moves}수. ${best}`, "good");
    setStatus(`손으로 ${pl.moves}수 만에 풀었다.`, "good");
  } else if (pl.done) {
    pl.done = false;
    setMsg("p-msg", "");
  }
}

let drag = null;

function playDown(ev) {
  const pl = state.play;
  const id = board.blockIdAt(ev);
  if (id === null) {
    pl.selected.clear();
    board.render(pl.blocks, 0, { selected: pl.selected });
    return;
  }
  const multi = state.style >= 3 && (ev.shiftKey || ev.metaKey || ev.ctrlKey);
  if (multi) {
    if (pl.selected.has(id)) pl.selected.delete(id); else pl.selected.add(id);
  } else if (!pl.selected.has(id)) {
    pl.selected = new Set([id]);
  }
  board.render(pl.blocks, 0, { selected: pl.selected });
  if (!pl.selected.has(id)) return;
  drag = { x: ev.clientX, y: ev.clientY, dr: 0, dc: 0 };
  board.el.setPointerCapture(ev.pointerId);
}

function playMove(ev) {
  if (!drag) return;
  const cell = board.cell;
  const want = [Math.round((ev.clientY - drag.y) / cell), Math.round((ev.clientX - drag.x) / cell)];
  for (let guard = 0; guard < 64; guard++) {
    const rem = [want[0] - drag.dr, want[1] - drag.dc];
    if (!rem[0] && !rem[1]) break;
    // 남은 거리가 큰 축부터 한 칸 가 보고, 막히면 다른 축을 시도한다.
    const axes = Math.abs(rem[0]) >= Math.abs(rem[1]) ? [0, 1] : [1, 0];
    let moved = false;
    for (const a of axes) {
      if (!rem[a]) continue;
      const d = [0, 0];
      d[a] = Math.sign(rem[a]);
      if (stepSelection(d[0], d[1])) {
        drag.dr += d[0]; drag.dc += d[1];
        moved = true;
        break;
      }
    }
    if (!moved) break;
  }
}

function playUp() { drag = null; }

$("board").addEventListener("pointerdown", (ev) => {
  if (state.tab === "edit") editClick(ev);
  else if (state.tab === "play") playDown(ev);
});
$("board").addEventListener("pointermove", (ev) => { if (state.tab === "play") playMove(ev); });
$("board").addEventListener("pointerup", playUp);
$("board").addEventListener("pointercancel", playUp);

document.addEventListener("keydown", (ev) => {
  if (ev.target.closest("input, textarea, select")) return;
  if (ev.key === " " && ev.target.closest("button")) return; // 단추가 스스로 눌린다
  const dirs = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] };
  if (state.tab === "play" && dirs[ev.key]) {
    ev.preventDefault();
    if (!state.play.selected.size) { setMsg("p-msg", "먼저 블록을 눌러 고르라."); return; }
    if (!stepSelection(...dirs[ev.key])) board.shake();
  } else if (state.tab === "play" && ev.key === "Escape") {
    state.play.selected.clear();
    board.render(state.play.blocks, 0, { selected: state.play.selected });
  } else if (state.tab === "solve" && state.solve) {
    if (ev.key === "ArrowRight") { ev.preventDefault(); stopReplay(); stepForward(); }
    if (ev.key === "ArrowLeft") { ev.preventDefault(); stopReplay(); stepBack(); }
    if (ev.key === " ") { ev.preventDefault(); playAll(); }
  }
});

$("p-undo").addEventListener("click", () => {
  const pl = state.play;
  const h = pl.history.pop();
  if (!h) return;
  const byId = new Map(h.blocks.map((b) => [b.id, b]));
  for (const b of pl.blocks) Object.assign(b, byId.get(b.id));
  pl.moves = h.moves; pl.units = h.units; pl.cur = h.cur;
  state.hint = null;
  board.render(pl.blocks, 110, { selected: pl.selected });
  checkWin();
  refreshPlay();
});

$("p-reset").addEventListener("click", () => {
  resetPlay();
  refresh();
});

$("p-hint").addEventListener("click", async () => {
  if (state.running) return;
  const pl = state.play;
  const ctl = new AbortController();
  state.running = ctl;
  $("p-hint").disabled = true;
  setMsg("p-msg", "엔진에게 묻는 중…");
  let final = null;
  try {
    await solve(modelOf(state.puzzle, pl.blocks), state.style, (e) => {
      if (!["wait", "start", "level", "count", "restart"].includes(e.kind)) final = e;
    }, ctl.signal);
  } catch (err) {
    final = { kind: "error", text: err.message };
  }
  $("p-hint").disabled = false;
  if (ctl.stale) return;
  state.running = null;
  if (final && final.kind === "solved") {
    state.hint = final;
    setMsg("p-msg", final.d === 0 ? "이미 마지막 배치다."
      : `여기서 남은 최단 수는 ${final.d}수다. 지금까지 ${pl.moves}수를 두었다.`, "good");
  } else if (final && final.kind === "unsolvable") {
    setMsg("p-msg", "여기서는 마지막 배치에 닿을 수 없다. 되돌려 보라.", "err");
  } else {
    setMsg("p-msg", (final && final.text) || "엔진이 답하지 않았다.", "err");
  }
  refreshPlay();
});

$("p-show").addEventListener("click", () => {
  const h = state.hint;
  if (!h) return;
  loadSolution(h, [], `손으로 ${state.play.moves}수 둔 배치에서`);
  drawChart([], null);
  setMsg("s-msg", `손으로 둔 배치에서 남은 ${h.d}수의 수순이다.`, "good");
  selectTab("solve");
});

// ---------------------------------------------------------------- 시작

document.querySelectorAll(".tabs button").forEach((b) => {
  b.addEventListener("click", () => selectTab(b.dataset.tab));
});

window.addEventListener("resize", () => {
  if (!state.puzzle) return;
  const keep = state.tab === "solve" ? state.replay.blocks : null;
  board.setup(state.puzzle);
  refresh();
  if (keep) board.render(keep);
});

refresh();
loadExamples();
