"use strict";
const $ = (s) => document.querySelector(s);
const specs = {
  cpu: [
    "CPU",
    "CPU 使用率",
    "逻辑核心",
    "#64eed1",
    "使用率",
    "M5 5h14v14H5z M9 9h6v6H9z M9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3M19 9h3m-3 6h3",
  ],
  gpu: [
    "GPU",
    "GPU 使用率",
    "图形设备",
    "#79d7ff",
    "使用率",
    "M2 5h20v14H2z M6 9h7v6H6z M17 9h2m-2 4h2",
  ],
  memory: [
    "内存",
    "内存使用率",
    "内存分配",
    "#ad97ff",
    "使用率",
    "M2 6h20v11H2z M6 10v3m4-3v3m4-3v3m4-3v3M6 17v2m4-2v2m4-2v2m4-2v2",
  ],
  disk: [
    "磁盘 I/O",
    "磁盘吞吐量",
    "块设备",
    "#ffb46b",
    "读取",
    "M2 13l3-9h14l3 9v6H2z M2 13h20M6 16h1m3 0h1",
    "写入",
  ],
  sensors: [
    "传感器",
    "传感器趋势",
    "温度与转速",
    "#fc927e",
    "读数",
    "M9 14V5a3 3 0 0 1 6 0v9a5 5 0 1 1-6 0 M12 9v9 M18 6h3m-3 4h2",
  ],
  network: [
    "网络",
    "网络吞吐量",
    "网络接口",
    "#69adff",
    "下载",
    "M7 3v17m-5-5 5 5 5-5M17 21V4m-5 5 5-5 5 5",
    "上传",
  ],
  battery: [
    "电池",
    "剩余电量",
    "电池状态",
    "#aed87d",
    "电量",
    "M2 6h17v12H2z M22 10v4M6 10v4m4-4v4",
  ],
};
const keys = Object.keys(specs),
  historyData = {},
  cards = {};
const themeKey = "system-stats.palette.v1";
const defaults = {
  mode: "mix",
  mono: "#64eed1",
  ...Object.fromEntries(keys.map((k) => [k, specs[k][3]])),
  write: "#f38fb7",
  upload: "#f38fb7",
  filesystem: "#64eed1",
};
const labels = {
  cpu: "CPU",
  gpu: "GPU",
  sensors: "传感器",
  battery: "电池",
  memory: "内存",
  disk: "磁盘读取",
  write: "磁盘写入",
  network: "网络下载",
  upload: "网络上传",
  filesystem: "文件系统",
};
function loadTheme() {
  try {
    const stored = {
      ...defaults,
      ...JSON.parse(localStorage.getItem(themeKey)),
    };
    if (
      stored &&
      ["mono", "mix"].includes(stored.mode) &&
      Object.keys(defaults).every(
        (k) =>
          k === "mode" ||
          (typeof stored[k] === "string" && /^#[a-f0-9]{6}$/i.test(stored[k])),
      )
    )
      return stored;
  } catch {}
  return { ...defaults };
}
let theme = loadTheme();
function accent(key) {
  return theme.mode === "mono" ? theme.mono : theme[key];
}
function applyTheme() {
  document.documentElement.style.setProperty("--green", accent("cpu"));
  for (const k of keys) cards[k].style.setProperty("--accent", accent(k));
  render();
}
function saveTheme() {
  applyTheme();
  try {
    localStorage.setItem(themeKey, JSON.stringify(theme));
    $("#saved").textContent = "已保存到此浏览器";
  } catch {
    $("#saved").textContent = "仅本次页面有效";
  }
}
function buildPickers() {
  for (const button of document.querySelectorAll("#modes button")) {
    button.setAttribute("aria-pressed", button.dataset.mode === theme.mode);
    button.onclick = () => {
      theme.mode = button.dataset.mode;
      buildPickers();
      saveTheme();
    };
  }
  const root = $("#pickers");
  root.replaceChildren();
  for (const [key, label] of Object.entries(
    theme.mode === "mono" ? { mono: "统一强调色" } : labels,
  )) {
    const row = el("label", label, root);
    row.className = "line";
    const code = el("code", theme[key].toUpperCase(), row);
    const input = el("input", "", row);
    input.type = "color";
    input.value = theme[key];
    input.setAttribute("aria-label", label);
    input.oninput = () => {
      theme[key] = input.value;
      code.textContent = input.value.toUpperCase();
      saveTheme();
    };
  }
}
$("#reset").onclick = () => {
  theme = { ...defaults };
  buildPickers();
  saveTheme();
};

const page = location.pathname.split("/")[2] || "";
const metricPage = keys.includes(page);
const tools = { bluetooth: "蓝牙", clock: "时钟", remote: "远程" };
const selected = metricPage ? page : "cpu";
const query = new URLSearchParams(location.search);
let minutes = [5, 15, 60].includes(Number(query.get("minutes")))
    ? Number(query.get("minutes"))
    : 15,
  s = {},
  timer,
  busy = false,
  hover = null;
const valid = Number.isFinite;
const pct = (v) => (valid(v) ? v.toFixed(1) + "%" : "—");
function bytes(v, rate = false) {
  if (!valid(v)) return "—";
  const i = Math.min(5, Math.max(0, Math.floor(Math.log2(v || 1) / 10)));
  return (
    (v / 1024 ** i).toFixed(i ? 1 : 0) +
    " " +
    ["B", "KiB", "MiB", "GiB", "TiB", "PiB"][i] +
    (rate ? "/s" : "")
  );
}
const speed = (v) => bytes(v, true);
const clock = (t) => new Date(t).toTimeString().slice(0, 8);
function el(tag, text, parent) {
  const e = document.createElement(tag);
  e.textContent = text;
  parent.append(e);
  return e;
}
const groups = {
  cpu: "CPU 温度",
  gpu: "GPU 温度",
  memory: "内存温度",
  disk: "磁盘温度",
  other: "其他热区",
  fan: "风扇转速",
};
function hardware(k) {
  return ["gpu", "battery", "sensors"].includes(k);
}
function channels(k, data) {
  return Object.entries(data || {}).sort(([a, x], [b, y]) => {
    if (k === "sensors") {
      const order = Object.keys(groups);
      const diff = order.indexOf(x.group) - order.indexOf(y.group);
      if (diff) return diff;
    }
    return a.localeCompare(b, "en", { numeric: true });
  });
}
function primary(k, data) {
  const entries = channels(k, data);
  return (
    (entries.find(([, v]) => valid(v.value ?? v.percent)) || entries[0])?.[0] ||
    ""
  );
}
function unitValue(v, unit) {
  return !valid(v)
    ? "—"
    : unit === "RPM"
      ? Math.round(v) + " RPM"
      : unit === "°C"
        ? v.toFixed(1) + " °C"
        : pct(v);
}
function caption(k, id, v) {
  if (k !== "sensors") return id;
  const hw = id.split(":").at(-2);
  return v.label + " · " + hw;
}
function hardwareRows(k, parent) {
  const entries = channels(k, s[k]);
  const sections =
    k === "sensors" ? Object.entries(groups) : [["", specs[k][2]]];
  for (const [kind, title] of sections) {
    const section = el("section", "", parent);
    el("h3", title, section);
    const items = entries.filter(([, v]) => !kind || v.group === kind);
    if (!items.length) el("span", "未提供", section).className = "sub";
    for (const [id, v] of items) {
      const b = el("button", "", section);
      b.className = "sensorLine line";
      b.setAttribute("aria-pressed", id === inspecting);
      el("span", caption(k, id, v) + (v.state ? " · " + v.state : ""), b);
      const val = v.value ?? v.percent;
      el(
        "b",
        valid(val)
          ? unitValue(val, v.unit)
          : v.status === "denied"
            ? "无权限"
            : "无读数",
        b,
      );
      b.onclick = () => {
        chooseDevice(id);
        $("#pages").scrollIntoView();
        device.focus({ preventScroll: true });
      };
    }
  }
}
function utilities() {
  const adapters = Object.entries(s.bluetooth || {});
  $("#bt").textContent = adapters.length
    ? adapters.length + " 个适配器"
    : "未提供";
  $("#remote").textContent = $("#status").textContent;
  $("#localTime").textContent = clock(Date.now());
  const body = $("#utilityRows");
  if ($("#utility").hidden) return;
  body.replaceChildren();
  function line(a, b) {
    const r = el("div", "", body);
    r.className = "line";
    el("span", a, r);
    el("b", b, r);
  }
  const key = page;
  if (key === "bluetooth") {
    if (!adapters.length) line("蓝牙适配器", "未提供");
    for (const [name, v] of adapters) line(name, v.state || "已检测");
  } else if (key === "clock") {
    line("浏览器本地时间", clock(Date.now()));
    line("UTC", new Date().toISOString().slice(11, 19));
    line("最近采样 · UTC", s.sampled_at?.slice(11, 19) || "—");
  } else {
    line("当前主机", s.host?.hostname || "—");
    line("连接状态", $("#status").textContent);
    line("采样间隔", s.interval_seconds ? s.interval_seconds + " 秒" : "—");
    for (const [name, v] of Object.entries(s.modules || {}))
      line(specs[name]?.[0] || name, v.status);
  }
}
setInterval(() => {
  $("#localTime").textContent = clock(Date.now());
  if (page === "clock") utilities();
}, 1000);
function values(k, data) {
  if (hardware(k)) {
    const v = data?.[primary(k, data)];
    return [v?.value ?? v?.percent];
  }
  if (k === "cpu") return [data?.cpu?.usage_percent];
  if (k === "memory") return [data?.usage_percent];
  const fields = k === "disk" ? ["read", "write"] : ["rx", "tx"];
  return fields.map((f) => {
    const list = Object.values(data || {})
      .map((v) => v[f + "_bytes_per_second"])
      .filter(valid);
    return list.length ? list.reduce((a, b) => a + b) : null;
  });
}
for (const k of keys) {
  const [label, , , , , icon] = specs[k];
  const card = (cards[k] = el("a", "", $("#cards")));
  card.className = "card";

  card.innerHTML =
    '<span class="line"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="' +
    icon +
    '"/></svg>' +
    label +
    '</span><strong>—</strong><em></em><span class="sub">等待采样</span><canvas></canvas>';
  historyData[k] = [];
  card.href = "/stats/" + k + "/";
  card.title = "查看" + label + "详情";
}
const inspector = $("#inspector"),
  device = $("#device"),
  trend = $(".trend");
let inspecting = metricPage ? query.get("device") || "" : "";
const historyKeys = page ? (metricPage ? [selected] : []) : keys;
function syncURL() {
  const params = new URLSearchParams();
  if (inspecting) params.set("device", inspecting);
  if (minutes !== 15) params.set("minutes", String(minutes));
  history.replaceState(
    null,
    "",
    location.pathname + (params.size ? "?" + params : ""),
  );
}
function chooseDevice(id) {
  inspecting = id;
  hover = null;
  syncURL();
  render();
}
device.onchange = () => chooseDevice(device.value);
for (const btn of document.querySelectorAll("#ranges button"))
  btn.setAttribute("aria-pressed", Number(btn.dataset.min) === minutes);
if (page) {
  for (const selector of ["#cards", "#tools", ".grid"])
    $(selector).hidden = true;
  $(".fs").hidden = page !== "disk";
  const nav = $("#pages");
  nav.hidden = false;
  for (const key of ["", ...keys, ...Object.keys(tools)]) {
    const a = el("a", key ? specs[key]?.[0] || tools[key] : "← 总览", nav);
    a.href = key ? "/stats/" + key + "/" : "/stats/";
    if (key === page) {
      a.setAttribute("aria-current", "page");
      document.title = a.textContent + " · System Stats";
      nav.style.setProperty(
        "--accent",
        metricPage ? accent(key) : "var(--green)",
      );
      nav.scrollLeft =
        a.offsetLeft - nav.offsetLeft - nav.clientWidth / 2 + a.offsetWidth / 2;
    }
  }
  if (metricPage) {
    inspector.hidden = false;
    $("#inspectTitle").textContent = specs[selected][0] + " 详情";
    $("#focusChart").append(trend);
  } else {
    $("#utility").hidden = false;
    $("#utilityTitle").textContent = tools[page];
  }
}
function point(k, t, data) {
  const byDevice = Object.create(null);
  if (k !== "memory")
    for (const [name, v] of Object.entries(data || {})) {
      if (name === "cpu" && k === "cpu") continue;
      byDevice[name] =
        k === "cpu" ? [v.usage_percent] : values(k, { device: v });
    }
  return { t, v: values(k, data), byDevice };
}
function renderInspector() {
  if (!metricPage || !s.sampled_at) return;
  const k = selected,
    data = s[k],
    isCPU = k === "cpu",
    isMem = k === "memory";
  const names = isMem
    ? []
    : Object.keys(data || {})
        .filter((n) => !isCPU || /^cpu\d+$/.test(n))
        .sort((a, b) => a.localeCompare(b, "en", { numeric: true }));
  if (hardware(k)) {
    const entries = channels(k, data);
    if (!Object.hasOwn(data || {}, inspecting)) inspecting = primary(k, data);
    device.hidden = !entries.length;
    const signature = JSON.stringify([
      k,
      entries.map(([id, v]) => [id, v.label]),
    ]);
    if (device.dataset.source !== signature) {
      device.dataset.source = signature;
      device.replaceChildren();
      for (const [id, v] of entries)
        device.add(new Option(caption(k, id, v), id));
    }
    device.value = inspecting;
    inspector.style.setProperty("--accent", accent(k));
    $("#inspectTitle").textContent = specs[k][0] + " 详情";
    $("#stamp").textContent =
      $("#status").textContent + " · " + $("#updated").textContent;
    const root = $("#breakdown");
    root.replaceChildren();
    hardwareRows(k, root);
    return;
  }
  if (!names.includes(inspecting)) inspecting = "";
  device.hidden = !names.length;
  if (device.dataset.source !== JSON.stringify([k, names])) {
    device.dataset.source = JSON.stringify([k, names]);
    device.replaceChildren(new Option(isCPU ? "全部核心" : "全部设备", ""));
    for (const n of names)
      device.add(new Option(isCPU ? "CPU " + n.slice(3) : n, n));
  }
  device.value = inspecting;
  inspector.style.setProperty("--accent", accent(k));
  $("#inspectTitle").textContent = specs[k][0] + " 详情";
  $("#stamp").textContent = [
    $("#status").textContent,
    $("#updated").textContent,
  ].join(" · ");
  const list = $("#breakdown");
  list.replaceChildren();
  function group(label) {
    const box = el("section", "", list);
    el("h3", label, box);
    return box;
  }
  function stat(box, label, value, ratio) {
    const row = el("div", "", box);
    row.className = "row";
    el("span", label, row);
    if (valid(ratio)) bar(row, ratio);
    else el("span", "", row);
    el("b", value ?? "—", row);
  }
  if (!data || !Object.keys(data).length) {
    el(
      "p",
      data ? "未检测到设备" : s.modules?.[k] ? "暂时无法采集" : "该模块未启用",
      list,
    );
    return;
  }
  if (isCPU) {
    const v = data[inspecting || "cpu"],
      box = group("处理器时间分布");
    for (const [key, label] of Object.entries({
      user: "用户",
      system: "系统",
      idle: "空闲",
      iowait: "I/O 等待",
      nice: "低优先级",
      irq: "硬中断",
      softirq: "软中断",
      steal: "虚拟化等待",
    })) {
      const n = v[key + "_percent"];
      stat(box, label, pct(n), n);
    }
    const cores = group("逻辑核心 · " + names.length);
    for (const name of names) {
      const btn = el("button", "", cores);
      btn.type = "button";
      btn.className = "core";
      btn.setAttribute("aria-pressed", name === inspecting);
      el("span", "CPU " + name.slice(3), btn);
      bar(btn, data[name].usage_percent);
      el("b", pct(data[name].usage_percent), btn);
      btn.onclick = () => {
        chooseDevice(inspecting === name ? "" : name);
        $("#pages").scrollIntoView();
        device.focus({ preventScroll: true });
      };
    }
  } else if (isMem) {
    const ram = group("物理内存"),
      swap = group("交换空间");
    stat(ram, "使用率", pct(data.usage_percent), data.usage_percent);
    for (const [key, name] of Object.entries({
      total: "总容量",
      used: "已使用",
      available: "可用",
      cached: "缓存",
    }))
      stat(ram, name, bytes(data[key + "_bytes"]));
    stat(
      swap,
      "使用率",
      data.swap_total_bytes === 0 ? "未启用" : pct(data.swap_usage_percent),
      data.swap_usage_percent,
    );
    stat(swap, "总容量", bytes(data.swap_total_bytes));
    stat(swap, "已使用", bytes(data.swap_used_bytes));
    stat(swap, "可用", bytes(data.swap_total_bytes - data.swap_used_bytes));
  } else
    for (const n of inspecting ? [inspecting] : names) {
      const v = data[n],
        box = group(n),
        [a, b] = values(k, { device: v });
      stat(box, specs[k][4], speed(a));
      stat(box, specs[k][6], speed(b));
      if (k === "disk") {
        stat(box, "忙碌率", pct(v.busy_percent), v.busy_percent);
        stat(box, "读取 IOPS", v.read_iops?.toFixed(1));
        stat(box, "写入 IOPS", v.write_iops?.toFixed(1));
      } else {
        stat(box, "链路状态", v.state);
        stat(box, "累计接收", bytes(v.rx_bytes));
        stat(box, "累计发送", bytes(v.tx_bytes));
        stat(
          box,
          "错误 · 收 / 发",
          (v.rx_errors ?? "—") + " / " + (v.tx_errors ?? "—"),
        );
        stat(
          box,
          "丢包 · 收 / 发",
          (v.rx_dropped ?? "—") + " / " + (v.tx_dropped ?? "—"),
        );
      }
    }
}
function bar(parent, v) {
  const b = el("i", "", parent);
  b.style.setProperty(
    "--width",
    (valid(v) ? Math.min(100, Math.max(0, v)) : 0) + "%",
  );
}
function details() {
  const rows = $("#rows");
  rows.replaceChildren();
  const data = s[selected] || {};
  function row(label, value, percent) {
    const r = el("div", "", rows);
    r.className = "row";
    el("span", label, r);
    if (valid(percent)) bar(r, percent);
    else el("span", "", r);
    el("b", value, r);
  }
  if (selected === "cpu") {
    Object.keys(data)
      .filter((n) => /^cpu\d+$/.test(n))
      .sort((a, b) => a.slice(3) - b.slice(3))
      .forEach((n) =>
        row(
          "CPU " + n.slice(3),
          pct(data[n].usage_percent),
          data[n].usage_percent,
        ),
      );
  } else if (selected === "memory" && s.memory) {
    for (const [label, field] of [
      ["总容量", "total"],
      ["已使用", "used"],
      ["可用", "available"],
      ["缓存", "cached"],
      ["交换空间", "swap_total"],
      ["交换已用", "swap_used"],
    ])
      row(label, bytes(data[field + "_bytes"]));
  } else if (selected === "disk" || selected === "network") {
    for (const [name, v] of Object.entries(data)) {
      const [a, b] = values(selected, { device: v });
      row(
        name,
        selected === "disk" ? "忙碌 " + pct(v.busy_percent) : v.state,
        v.busy_percent,
      );
      row(
        specs[selected][4] + " / " + specs[selected][6],
        speed(a) + " / " + speed(b),
      );
    }
  }
  $("#count").textContent =
    selected === "cpu" ? rows.children.length + " 核" : "";
  if (!rows.children.length) el("p", "暂无可用数据", rows);
}
function render() {
  const h = s.host;
  $("#name").textContent = h?.hostname || "主机概览";
  $("#info").textContent = h
    ? [
        h.distribution,
        h.kernel,
        h.architecture,
        h.logical_cpus + " 逻辑核",
      ].join("   ·   ")
    : "暂无主机信息";
  $("#updated").textContent = s.sampled_at
    ? "更新于 " + clock(s.sampled_at)
    : "";
  $("#uptime").textContent = h
    ? "已运行 " +
      Math.floor(h.uptime_seconds / 86400) +
      " 天 " +
      Math.floor((h.uptime_seconds / 3600) % 24) +
      " 小时"
    : "";
  $("#rate").textContent = s.interval_seconds
    ? "每 " + s.interval_seconds + " 秒采样"
    : "";
  for (const k of keys) {
    const card = cards[k],
      cfg = specs[k],
      [a, b] = values(k, s[k]);
    card.classList.toggle("featured", k === selected);
    if (hardware(k)) {
      const id = primary(k, s[k]),
        v = s[k]?.[id];
      const [number, unit] = unitValue(a, v?.unit)
        .replace("%", " %")
        .split(" ");
      card.querySelector("strong").textContent = number;
      card.querySelector("em").textContent = unit || "";
      card.querySelector(".sub").textContent = v
        ? v.label || id + (v.state ? " · " + v.state : "")
        : s.modules?.[k]
          ? "未提供"
          : "未启用";
      continue;
    }
    const [number, unit] = (
      cfg[6] ? speed(a) : pct(a).replace("%", " %")
    ).split(" ");
    card.querySelector("strong").textContent = number;
    card.querySelector("em").textContent = unit || "";
    card.querySelector(".sub").textContent = !s[k]
      ? s.modules?.[k]
        ? "采集异常"
        : "未启用"
      : k === "cpu"
        ? "平均负载  " +
          (h?.load_average?.map((x) => x.toFixed(2)).join("   ") || "—")
        : k === "memory"
          ? bytes(s.memory.used_bytes) + " / " + bytes(s.memory.total_bytes)
          : cfg[4] + "  ·  " + cfg[6] + " " + speed(b);
  }
  const cfg = specs[selected];
  $(".grid").style.setProperty("--accent", accent(selected));
  $("#title").textContent = cfg[1];
  $("#detailTitle").textContent = cfg[2];
  if (!page) details();
  renderInspector();
  if (metricPage) $("#pages").style.setProperty("--accent", accent(selected));
  const body = $("tbody");
  body.replaceChildren();
  const mounts = Object.entries(s.filesystem || {});
  $("#mounts").textContent = mounts.length + " 个挂载点";
  for (const [path, v] of mounts) {
    const tr = el("tr", "", body);
    for (const t of [
      path,
      v.type,
      bytes(v.used_bytes) + " / " + bytes(v.total_bytes),
      bytes(v.available_bytes),
    ])
      el("td", t, tr);
    const cell = el("div", "", el("td", "", tr));
    cell.className = "line";
    cell.style.setProperty(
      "--accent",
      v.usage_percent >= 90 ? "#ff896e" : accent("filesystem"),
    );
    bar(cell, v.usage_percent);
    el("span", v.status === "denied" ? "无权限" : pct(v.usage_percent), cell);
  }
  utilities();
  drawAll();
}
function points(k) {
  const list = historyData[k],
    end = list.at(-1)?.t || 0;
  return list.filter((p) => p.t >= end - minutes * 60000);
}
function draw(canvas, k, large = false) {
  const w = canvas.clientWidth,
    h = canvas.clientHeight,
    dpr = window.devicePixelRatio || 1;
  canvas.width = w * dpr;
  canvas.height = h * dpr;
  const c = canvas.getContext("2d");
  c.scale(dpr, dpr);
  const cfg = specs[k],
    channelKey = large && inspecting ? inspecting : primary(k, s[k]),
    unit = s[k]?.[channelKey]?.unit,
    fmt = k === "sensors" ? (v) => unitValue(v, unit) : cfg[6] ? speed : pct,
    colors = [accent(k), accent(k === "disk" ? "write" : "upload")],
    list =
      (large && inspecting) || (hardware(k) && channelKey)
        ? points(k).map((p) => ({
            t: p.t,
            v: p.byDevice[channelKey] ?? (cfg[6] ? [null, null] : [null]),
          }))
        : points(k);
  const max = Math.max(1, ...list.flatMap((p) => p.v).filter(valid));
  const bottom =
    k === "sensors" ? Math.min(0, ...list.map((p) => p.v[0]).filter(valid)) : 0;
  const top = large && !cfg[6] && k !== "sensors" ? 100 : max * 1.18;
  const left = large ? (cfg[6] || unit === "RPM" ? 82 : 44) : 0,
    right = w - (large ? 9 : 0),
    base = h - (large ? 26 : 0);
  const first = list[0]?.t,
    last = list.at(-1)?.t,
    span = last - first || 1;
  const x = (t) => left + ((right - left) * (t - first)) / span,
    y = (v) => base - ((v - bottom) / (top - bottom)) * (base - 9);
  c.font = "11px system-ui";
  c.fillStyle = "#929db0";
  if (large) {
    const legend = $("#legend");
    legend.replaceChildren();
    legend.classList.toggle("dashed", !!cfg[6] && colors[0] === colors[1]);
    const numbers = list.map((p) => p.v[0]).filter(valid);
    const labels = cfg[6] ? [cfg[4], cfg[6]] : ["当前", "平均", "峰值"];
    const vals = cfg[6]
      ? list.at(-1)?.v
      : [
          list.at(-1)?.v[0],
          numbers.reduce((a, b) => a + b, 0) / numbers.length,
          Math.max(...numbers),
        ];
    labels.forEach((label, i) =>
      el("span", label + "  " + fmt(vals?.[i]), legend).style.setProperty(
        "--dot",
        cfg[6] ? colors[i] : colors[0],
      ),
    );
    for (let i = 0; i <= 4; i++) {
      const v = bottom + ((top - bottom) * i) / 4;
      c.fillText(
        k === "sensors"
          ? Math.round(v) + (unit || "")
          : cfg[6]
            ? speed(v)
            : Math.round(v) + "%",
        0,
        y(v) + 4,
      );
      c.strokeStyle = "#2b313c";
      c.setLineDash([3, 4]);
      c.beginPath();
      c.moveTo(left, y(v));
      c.lineTo(right, y(v));
      c.stroke();
    }
    c.setLineDash([]);
    if (list.length > 1) {
      const ticks = w < 430 ? 2 : 4;
      for (let i = 0; i <= ticks; i++) {
        const t = first + (span * i) / ticks;
        c.textAlign = i === 0 ? "left" : i === ticks ? "right" : "center";
        c.fillText(clock(t), x(t), h - 4);
      }
    }
    $("output").hidden = true;
    if (list.length < 2 || !list.some((p) => p.v.some(valid))) {
      c.textAlign = "center";
      c.fillText(
        !s[k] ? "该模块暂无数据" : "等待有效采样…",
        (left + right) / 2,
        base / 2 + 20,
      );
    }
  }
  for (let i = 0; i < (cfg[6] ? 2 : 1); i++) {
    const color = colors[i],
      grad = c.createLinearGradient(0, 0, 0, base);
    grad.addColorStop(0, color + "55");
    grad.addColorStop(1, color + "03");
    let start, prev;
    function finish() {
      if (!prev) return;
      c.setLineDash(i === 1 && colors[0] === colors[1] ? [5, 4] : []);
      c.strokeStyle = color;
      c.lineWidth = large ? 2.2 : 1.6;
      c.lineJoin = "round";
      c.stroke();
      c.lineTo(x(prev.t), base);
      c.lineTo(x(start.t), base);
      c.closePath();
      c.fillStyle = grad;
      c.fill();
      c.beginPath();
      c.arc(x(prev.t), y(prev.v[i]), large ? 3 : 1.8, 0, Math.PI * 2);
      c.fillStyle = color;
      c.fill();
      prev = null;
    }
    for (const p of list) {
      if (prev && p.t - prev.t > s.interval_seconds * 2000) finish();
      if (!valid(p.v[i])) {
        finish();
        continue;
      }
      if (!prev) {
        start = p;
        c.beginPath();
        c.moveTo(x(p.t), y(p.v[i]));
      } else c.lineTo(x(p.t), y(p.v[i]));
      prev = p;
    }
    finish();
  }
  if (large && hover !== null && list.length) {
    const p = list.reduce((a, b) =>
      Math.abs(x(a.t) - hover) < Math.abs(x(b.t) - hover) ? a : b,
    );
    c.setLineDash([]);
    c.strokeStyle = "#8490a4";
    c.beginPath();
    c.moveTo(x(p.t), 8);
    c.lineTo(x(p.t), base);
    c.stroke();
    const tip = $("output");
    tip.hidden = false;
    tip.textContent = [
      clock(p.t),
      ...p.v.map((v, i) => cfg[i ? 6 : 4] + "  " + fmt(v)),
    ].join("\n");
    tip.style.left =
      Math.max(0, Math.min(x(p.t) + 8, w - tip.offsetWidth)) + "px";
  }
}
function drawAll() {
  if (page && !metricPage) return;
  if (!page) for (const k of keys) draw(cards[k].querySelector("canvas"), k);
  draw($("#chart"), selected, true);
}
$("#chart").onpointermove = (e) => {
  hover = e.offsetX;
  draw(e.target, selected, true);
};
$("#chart").onpointerleave = () => {
  hover = null;
  draw($("#chart"), selected, true);
};
window.addEventListener("resize", drawAll);
for (const btn of document.querySelectorAll("#ranges button"))
  btn.onclick = () => {
    minutes = Number(btn.dataset.min);
    syncURL();
    for (const b of btn.parentNode.children)
      b.setAttribute("aria-pressed", b === btn);
    drawAll();
  };
async function get(path) {
  const r = await fetch("/api/v1/" + path, {
    signal: AbortSignal.timeout(8000),
  });
  if (!r.ok) throw Error();
  return r.json();
}
function status(text, live = false) {
  $("#status").textContent = text;
  utilities();
  if (metricPage)
    $("#stamp").textContent = text + " · " + $("#updated").textContent;
  $("#status").classList.toggle("live", live);
}
const interval = $("#interval");
const refreshButton = $("#refresh");
const refreshKey = "stats.refreshSeconds";
try {
  const saved = localStorage.getItem(refreshKey);
  if (Array.from(interval.options).some((option) => option.value === saved))
    interval.value = saved;
} catch {
  // Storage may be disabled.
}

async function refresh() {
  if (busy) return;
  clearTimeout(timer);
  const started = performance.now();
  refreshButton.disabled = true;
  busy = true;
  try {
    const next = await get("stats");
    await Promise.all(
      historyKeys.map(async (k) => {
        const module = next.modules[k],
          list = historyData[k];
        if (!module) {
          historyData[k] = [];
          return;
        }
        const at = Date.parse(module.sampled_at),
          prev = list.at(-1)?.t;
        const reset = !prev || at < prev || at - prev >= 3600000;
        if (reset || at - prev > next.interval_seconds * 1500) {
          const rows = await get(
            "history?module=" +
              k +
              "&from=" +
              new Date(reset ? at - 3600000 : prev).toISOString(),
          );
          const missing = rows
            .filter((p) => {
              const t = Date.parse(p.sampled_at);
              return t < at && (reset || t > prev);
            })
            .map((p) => point(k, Date.parse(p.sampled_at), p.data));
          historyData[k] = reset ? missing : list.concat(missing);
        }
        if (prev !== at) historyData[k].push(point(k, at, next[k]));
        historyData[k] = historyData[k].filter((p) => p.t >= at - 3600000);
      }),
    );
    s = next;
    render();
    if (s.stale) status("数据过期");
    else if (Object.values(s.modules).some((m) => m.status !== "ok"))
      status("部分异常");
    else showRefreshStatus();
  } catch {
    status("连接中断");
  } finally {
    busy = false;
    refreshButton.disabled = false;
    const period = Number(interval.value) * 1000;
    if (period)
      timer = setTimeout(
        refresh,
        Math.max(0, period - (performance.now() - started)),
      );
  }
}
function showRefreshStatus() {
  if (interval.value === "0") status("已暂停");
  else status("实时监控", true);
}
refreshButton.onclick = refresh;
interval.onchange = () => {
  try {
    localStorage.setItem(refreshKey, interval.value);
  } catch {
    // Keep the selection for this page.
  }
  clearTimeout(timer);
  if (interval.value !== "0") refresh();
  else if ($("#status").classList.contains("live")) showRefreshStatus();
};
buildPickers();
applyTheme();
refresh();
