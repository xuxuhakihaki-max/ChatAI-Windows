function desktop(React, Markdown, download) {
  const { createElement: h, useState, useEffect } = React;
  const glyphs = {
    project: "M3 6q0-2 2-2h5l2 3h7q2 0 2 2v9q0 2-2 2H5q-2 0-2-2z M3 10h18",
    web: "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M3 12h18M12 3q8 9 0 18-8-9 0-18Z",
    edit: "M12 4H5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h13a2 2 0 0 0 2-2v-7M18 3l3 3-10 10-4 1 1-4Z",
    fork: "M6 8V5a2 2 0 1 0-4 0 2 2 0 0 0 4 0M4 7v8a4 4 0 0 0 4 4h9m0 0a2 2 0 1 1 4 0 2 2 0 1 1-4 0M4 15l7-8h6m0 0a2 2 0 1 1 4 0 2 2 0 1 1-4 0",
    review: "M8 3h8M6 5H4v16h16V5h-2M8 3h8v4H8zM8 14l3 3 5-6",
    photo: "M3 5h18v14H3z M3 15l5-5 6 6 3-3 4 4 M16 9a1 1 0 1 0 .01 0",
    pc: "M2 4h20v13H2z M12 17v4m-5 0h10",
    close: "M6 6l12 12M6 18 18 6"
  };
  function Icon({ name }) {
    return /* @__PURE__ */ h("svg", { "aria-hidden": "true", viewBox: "0 0 24 24", width: "20", height: "20", fill: "none", stroke: "currentColor", strokeWidth: "1.8", strokeLinecap: "round", strokeLinejoin: "round" }, /* @__PURE__ */ h("path", { d: glyphs[name] }));
  }
  function Wiki({ choose }) {
    const [text, set] = useState(""), [list, show] = useState([]), [status, note] = useState(""), [pending, wait] = useState(false);
    async function search(e) {
      e.preventDefault();
      if (!text.trim() || pending) return;
      wait(true);
      show([]);
      note("\u0110ang t\xECm tr\xEAn Wikipedia\u2026");
      try {
        const r = await fetch("/api/wiki", { method: "POST", body: JSON.stringify({ query: text.trim() }), headers: { "Content-Type": "application/json" } });
        if (!r.ok) throw Error(await r.text());
        const pages = await r.json();
        show(pages);
        note(pages.length ? "Ch\u1ECDn m\u1ED9t tr\xEDch \u0111o\u1EA1n \u0111\u1EC3 \u0111\xEDnh k\xE8m v\xE0o c\xE2u h\u1ECFi." : "Ch\u01B0a t\xECm th\u1EA5y b\xE0i vi\u1EBFt. H\xE3y th\u1EED t\u1EEB kh\xF3a ng\u1EAFn h\u01A1n.");
      } catch (e2) {
        note(e2.message);
      } finally {
        wait(false);
      }
    }
    return /* @__PURE__ */ h("div", { className: "pc-form" }, /* @__PURE__ */ h("p", { className: "note" }, "Ch\u1EC9 t\u1EEB kh\xF3a b\u1EA1n nh\u1EADp d\u01B0\u1EDBi \u0111\xE2y \u0111\u01B0\u1EE3c g\u1EEDi t\u1EDBi Wikipedia ti\u1EBFng Vi\u1EC7t khi nh\u1EA5n T\xECm. L\u1ECBch s\u1EED v\xE0 t\u1EC7p \u0111\xEDnh k\xE8m \u1EDF l\u1EA1i tr\xEAn m\xE1y."), /* @__PURE__ */ h("form", { onSubmit: search, className: "pc-row" }, /* @__PURE__ */ h("input", { autoFocus: true, value: text, onChange: (e) => set(e.target.value), maxLength: 180, placeholder: "Nh\u1EADp ch\u1EE7 \u0111\u1EC1, v\xED d\u1EE5 Tr\xED tu\u1EC7 nh\xE2n t\u1EA1o", "aria-label": "T\u1EEB kh\xF3a Wikipedia" }), /* @__PURE__ */ h("button", { className: "primary", disabled: pending || !text.trim() }, "T\xECm")), /* @__PURE__ */ h("p", { role: "status", className: "note" }, status), list.map((x) => /* @__PURE__ */ h("section", { key: x.Fullurl, className: "wiki-item" }, /* @__PURE__ */ h("a", { href: x.Fullurl, target: "_blank", rel: "noreferrer" }, x.Title, " \xB7 Wikipedia"), /* @__PURE__ */ h("p", null, x.Extract), /* @__PURE__ */ h("button", { className: "soft", onClick: () => choose({ name: x.Title + " \xB7 Wikipedia", url: x.Fullurl, text: x.Extract.slice(0, 1200), id: crypto.randomUUID(), page: 0, part: 1 }) }, "D\xF9ng ngu\u1ED3n n\xE0y"))), list.length > 0 && /* @__PURE__ */ h("small", null, "Tr\xEDch \u0111o\u1EA1n t\u1EEB Wikipedia \xB7 ", /* @__PURE__ */ h("a", { href: "https://creativecommons.org/licenses/by-sa/4.0/", target: "_blank", rel: "noreferrer" }, "CC BY-SA 4.0")));
  }
  function Editor({ msg, save, copy }) {
    const [text, set] = useState(msg.edited ?? msg.text), [notice, say] = useState(""), [preview, toggle] = useState(false);
    const sources = (msg.refs || []).map((s, i) => "[" + (i + 1) + "] " + s.name + (s.page ? ", trang " + s.page : "") + (s.url ? " \xB7 " + s.url : "")).join("\n");
    const full = text + (sources ? "\n\n## Ngu\u1ED3n tham kh\u1EA3o\n" + sources : "");
    async function word() {
      try {
        const r = await fetch("/api/docx", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ text: full }) });
        if (!r.ok) throw Error();
        download("ChatAI.docx", await r.arrayBuffer(), "application/vnd.openxmlformats-officedocument.wordprocessingml.document");
        say("\u0110\xE3 t\u1EA1o t\u1EC7p Word.");
      } catch {
        say("Ch\u01B0a xu\u1EA5t \u0111\u01B0\u1EE3c Word. Ki\u1EC3m tra k\u1EBFt n\u1ED1i v\u1EDBi ChatAI.");
      }
    }
    return /* @__PURE__ */ h("div", { className: "pc-form editor" }, /* @__PURE__ */ h("div", { className: "pc-row" }, /* @__PURE__ */ h("button", { className: "soft", onClick: () => toggle(!preview) }, preview ? "Ch\u1EC9nh s\u1EEDa" : "Xem tr\u01B0\u1EDBc"), /* @__PURE__ */ h("button", { disabled: text === msg.text, onClick: () => {
      set(msg.text);
      toggle(false);
    } }, "D\xF9ng b\u1EA3n g\u1ED1c"), /* @__PURE__ */ h("span", { className: "grow" }), /* @__PURE__ */ h("small", null, text.length.toLocaleString("vi-VN"), " k\xFD t\u1EF1")), preview ? /* @__PURE__ */ h("div", { className: "pc-preview" }, /* @__PURE__ */ h(Markdown, { text: full, copy })) : /* @__PURE__ */ h("textarea", { autoFocus: true, "aria-label": "N\u1ED9i dung b\u1EA3n th\u1EA3o", maxLength: 5e4, value: text, onChange: (e) => {
      set(e.target.value);
      say("");
    } }), /* @__PURE__ */ h("div", { className: "pc-row" }, /* @__PURE__ */ h("button", { className: "soft", disabled: !text.trim(), onClick: word }, "T\u1EA3i Word"), /* @__PURE__ */ h("button", { className: "soft", disabled: !text.trim(), onClick: () => download("ChatAI.md", full) }, "T\u1EA3i .md"), /* @__PURE__ */ h("button", { className: "soft", disabled: !text.trim(), onClick: () => copy(full) }, "Sao ch\xE9p"), /* @__PURE__ */ h("span", { className: "grow" }), /* @__PURE__ */ h("button", { className: "primary", disabled: !text.trim(), onClick: () => save(text) }, "L\u01B0u b\u1EA3n th\u1EA3o")), /* @__PURE__ */ h("small", { role: "status" }, notice || "L\u01B0u b\u1EA3n th\u1EA3o ri\xEAng \u0111\u1EC3 gi\u1EEF nguy\xEAn c\xE2u tr\u1EA3 l\u1EDDi g\u1ED1c."));
  }
  function Projects({ all, active, select, change, remove, prefs, savePrefs }) {
    const [item, edit] = useState(null), [intro, write] = useState(prefs || "");
    if (item) return /* @__PURE__ */ h("form", { className: "pc-form", onSubmit: (e) => {
      e.preventDefault();
      if (item.name.trim()) change({ ...item, name: item.name.trim() });
    } }, /* @__PURE__ */ h("label", null, "T\xEAn d\u1EF1 \xE1n", /* @__PURE__ */ h("input", { autoFocus: true, maxLength: 60, value: item.name, onChange: (e) => edit({ ...item, name: e.target.value }), placeholder: "V\xED d\u1EE5, H\u1ECDc JavaScript" })), /* @__PURE__ */ h("label", null, "H\u01B0\u1EDBng d\u1EABn ri\xEAng", /* @__PURE__ */ h("textarea", { rows: 5, maxLength: 1400, value: item.prompt, onChange: (e) => edit({ ...item, prompt: e.target.value }), placeholder: "Gi\u1EA3i th\xEDch b\u1EB1ng ti\u1EBFng Vi\u1EC7t, m\u1ED7i l\u1EA7n ch\u1EC9 cho m\u1ED9t b\xE0i t\u1EADp." })), /* @__PURE__ */ h("div", { className: "pc-row" }, /* @__PURE__ */ h("button", { type: "button", className: "soft", onClick: () => edit(null) }, "Quay l\u1EA1i"), /* @__PURE__ */ h("span", { className: "grow" }), all.some((p) => p.id === item.id) && /* @__PURE__ */ h("button", { type: "button", className: "danger", onClick: () => remove(item) }, "X\xF3a d\u1EF1 \xE1n"), /* @__PURE__ */ h("button", { className: "primary", disabled: !item.name.trim() }, "L\u01B0u")));
    return /* @__PURE__ */ h("div", { className: "pc-form" }, /* @__PURE__ */ h("p", { className: "note" }, "M\u1ED7i d\u1EF1 \xE1n nh\xF3m c\xE1c cu\u1ED9c tr\xF2 chuy\u1EC7n v\xE0 c\xF3 th\u1EC3 d\xF9ng h\u01B0\u1EDBng d\u1EABn ri\xEAng. T\u1EA1o cu\u1ED9c tr\xF2 chuy\u1EC7n sau khi ch\u1ECDn d\u1EF1 \xE1n."), /* @__PURE__ */ h("button", { className: "soft", onClick: () => select("") }, "Xem t\u1EA5t c\u1EA3 cu\u1ED9c tr\xF2 chuy\u1EC7n"), all.map((x) => /* @__PURE__ */ h("div", { key: x.id, className: "pc-row" }, /* @__PURE__ */ h("button", { className: "pc-project", onClick: () => select(x.id) }, /* @__PURE__ */ h(Icon, { name: "project" }), x.name, active === x.id ? " \u2713" : ""), /* @__PURE__ */ h("button", { className: "soft", onClick: () => edit(x) }, "S\u1EEDa"))), /* @__PURE__ */ h("button", { className: "primary", onClick: () => edit({ id: crypto.randomUUID(), name: "", prompt: "" }) }, "T\u1EA1o d\u1EF1 \xE1n"), /* @__PURE__ */ h("label", null, "H\u01B0\u1EDBng d\u1EABn chung", /* @__PURE__ */ h("textarea", { rows: 3, maxLength: 1200, value: intro, onChange: (e) => write(e.target.value), placeholder: "B\u1EA1n mu\u1ED1n ChatAI tr\u1EA3 l\u1EDDi nh\u01B0 th\u1EBF n\xE0o?" })), /* @__PURE__ */ h("button", { className: "soft", onClick: () => savePrefs(intro) }, "L\u01B0u h\u01B0\u1EDBng d\u1EABn chung"));
  }
  function Bar({ disabled, careful, toggle, search, selected }) {
    return /* @__PURE__ */ h(React.Fragment, null, /* @__PURE__ */ h("button", { disabled, className: "modeBtn pc-review", title: "T\u1EA1o b\u1EA3n nh\xE1p r\u1ED3i ki\u1EC3m tra l\u1EA1i tr\u01B0\u1EDBc khi tr\u1EA3 l\u1EDDi", "aria-pressed": careful, onClick: toggle }, /* @__PURE__ */ h(Icon, { name: "review" }), /* @__PURE__ */ h("span", null, careful ? "Ki\u1EC3m tra k\u1EF9" : "Nhanh")), /* @__PURE__ */ h("button", { className: "modeBtn pc-wiki", title: "Tra c\u1EE9u Wikipedia", "aria-pressed": selected, disabled, onClick: search }, /* @__PURE__ */ h(Icon, { name: "web" }), /* @__PURE__ */ h("span", null, "Tra c\u1EE9u")));
  }
  function Attachments({ photo, source, clearPhoto, clearSource, disabled }) {
    return /* @__PURE__ */ h("div", { className: "pc-files" }, photo && /* @__PURE__ */ h("span", null, /* @__PURE__ */ h("img", { alt: "\u1EA2nh \u0111\xEDnh k\xE8m", src: photo.url }), /* @__PURE__ */ h("span", null, photo.name), /* @__PURE__ */ h("button", { disabled, "aria-label": "G\u1EE1 \u1EA3nh", onClick: clearPhoto }, /* @__PURE__ */ h(Icon, { name: "close" }))), source && /* @__PURE__ */ h("span", null, /* @__PURE__ */ h(Icon, { name: "web" }), /* @__PURE__ */ h("span", null, source.name), /* @__PURE__ */ h("button", { disabled, "aria-label": "G\u1EE1 ngu\u1ED3n", onClick: clearSource }, /* @__PURE__ */ h(Icon, { name: "close" }))));
  }
  async function photoOf(file) {
    if (file.size > 15 * 1024 * 1024) throw Error("\u1EA2nh v\u01B0\u1EE3t qu\xE1 15 MB.");
    if (!["image/webp", "image/jpeg", "image/png"].includes(file.type)) throw Error("H\xE3y d\xF9ng \u1EA3nh JPG, PNG ho\u1EB7c WebP.");
    const img = await createImageBitmap(file);
    try {
      const scale = Math.min(1, 1280 / Math.max(img.width, img.height));
      const c = document.createElement("canvas");
      c.width = Math.max(1, Math.round(img.width * scale));
      c.height = Math.max(1, Math.round(img.height * scale));
      const g = c.getContext("2d");
      g.fillStyle = "white";
      g.fillRect(0, 0, c.width, c.height);
      g.drawImage(img, 0, 0, c.width, c.height);
      return { url: c.toDataURL("image/jpeg", 0.91), name: file.name.slice(0, 130) };
    } finally {
      img.close();
    }
  }
  function applyPhoto(history, img) {
    if (!img) return;
    const msg = history.at(-1);
    msg.content = [{ type: "text", text: msg.content }, { type: "image_url", image_url: { url: img.url } }];
  }
  const fold = (x) => x.toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/đ/g, "d").trim();
  function csvRows(txt) {
    const first = txt.split(/\r?\n/, 1)[0], sep = first.split(";").length > first.split(",").length ? ";" : ",";
    let quoted = false, row = [], field = "", rows = [];
    for (let i = 0; i <= txt.length; i++) {
      let c = txt[i] ?? "\n";
      if (c === '"') {
        if (quoted && txt[i + 1] === '"') {
          field += '"';
          i++;
        } else quoted = !quoted;
      } else if (!quoted && (c === sep || c === "\n")) {
        row.push(field.trim());
        field = "";
        if (c === "\n") {
          if (row.some(Boolean)) rows.push(row);
          row = [];
        }
      } else field += c;
    }
    return quoted || !rows.length || rows.some((x) => x.length !== rows[0].length) ? [] : rows;
  }
  function smart(question, files) {
    const q = fold(question).replace(/[?!.]$/, "");
    const wordQuery = /\b(dem(?: so)? tu|may tu|bao nhieu tu|so tu|bao nhieu tieng|may tieng|word count)\b/.test(q);
    const charQuery = /\b(dem(?: so)? ky tu|bao nhieu ky tu|may ky tu|so ky tu|bao nhieu chu cai)\b/.test(q);
    if ((wordQuery || charQuery) && /\bdem\b|\bbao nhieu\b|\bmay\b|\bword count\b/.test(q)) {
      const quoted = Array.from(question.matchAll(/["“]([^“”"]+)["”]/gu));
      const content = quoted.length === 1 ? quoted[0][1] : files.length === 1 && /\b(tep|file|tai lieu)\b/.test(q) ? files[0].pages.map((x) => x.text).join("\n") : null;
      if (content != null) {
        const value = content.normalize("NFC");
        const count = value.trim().split(/\s+/u).filter((v) => /[\p{L}\p{N}]/u.test(v)).length;
        const letters = Array.from(value.replace(/\s/gu, "")).length;
        const chars = Array.from(value).length;
        const letterOnly = (value.match(/\p{L}/gu) || []).length;
        const single = /chi (?:ghi|tra loi|viet)(?: mot| 1)? (?:con )?so/.test(q);
        const result = [];
        if (wordQuery) result.push(single ? String(count) : "C\xF3 **" + count + "** \u0111\u01A1n v\u1ECB khi t\xE1ch theo kho\u1EA3ng tr\u1EAFng v\xE0 b\u1ECF c\xE1c d\u1EA5u c\xE2u \u0111\u1EE9ng ri\xEAng.");
        if (charQuery) {
          const n = q.includes("chu cai") ? letterOnly : /khong (?:ke|tinh) (?:dau cach|khoang trang)/.test(q) ? letters : chars;
          result.push(single ? String(n) : q.includes("chu cai") ? "C\xF3 **" + letterOnly + "** ch\u1EEF c\xE1i." : "C\xF3 **" + chars + "** k\xFD t\u1EF1 k\u1EC3 c\u1EA3 kho\u1EA3ng tr\u1EAFng, **" + letters + "** khi b\u1ECF kho\u1EA3ng tr\u1EAFng.");
        }
        return { via: "\u0110\u1EBFm tr\u1EF1c ti\u1EBFp", text: result.join("\n\n") };
      }
    }
    if (!files.length) {
      let m2 = q.match(/^(?:tinh )?(?:tong|cong)(?: cac so(?: nguyen)?)? tu (-?\d{1,12}) (?:den|toi) (-?\d{1,12})$/);
      if (m2) {
        let a = BigInt(m2[1]), b = BigInt(m2[2]), n = (b > a ? b - a : a - b) + 1n;
        return { via: "M\xE1y t\xEDnh", text: "T\u1ED5ng t\u1EEB " + a + " \u0111\u1EBFn " + b + " l\xE0 **" + ((a + b) * n / 2n).toLocaleString("vi-VN") + "**.\n\nC\xF3 " + n + " s\u1ED1. L\u1EA5y (" + a + " + " + b + ") \xD7 " + n + " \xF7 2." };
      }
      return null;
    }
    if (files.length !== 1 || files[0].ext !== "csv") return null;
    const m = q.match(/^(?:hay )?(?:tinh )?(tong|trung binh|lon nhat|nho nhat)(?: cua)? cot (.+)$/);
    if (!m && !/^(?:dem so dong|bao nhieu dong|co bao nhieu dong|dem dong)$/.test(q)) return null;
    const [hdr, ...rows] = csvRows(files[0].pages.map((x) => x.text).join("\n"));
    const say = (text) => ({ via: "B\u1EA3ng CSV", text });
    if (!hdr) return say("Ch\u01B0a t\xE1ch \u0111\u01B0\u1EE3c c\xE1c c\u1ED9t. H\xE3y ki\u1EC3m tra h\xE0ng ti\xEAu \u0111\u1EC1, d\u1EA5u ph\u1EA9y ho\u1EB7c d\u1EA5u ch\u1EA5m ph\u1EA9y v\xE0 s\u1ED1 c\u1ED9t \u1EDF m\u1ED7i d\xF2ng.");
    if (!m) return say("C\xF3 **" + rows.length + " d\xF2ng d\u1EEF li\u1EC7u**, kh\xF4ng t\xEDnh h\xE0ng ti\xEAu \u0111\u1EC1.");
    const idx = hdr.findIndex((x) => fold(x) === m[2]);
    if (idx < 0 || hdr.filter((x) => fold(x) === m[2]).length !== 1) return say("C\u1EA7n m\u1ED9t t\xEAn c\u1ED9t duy nh\u1EA5t. C\xE1c c\u1ED9t hi\u1EC7n c\xF3 g\u1ED3m " + hdr.slice(0, 20).join(", ") + ".");
    const raw = rows.map((r) => r[idx]).filter(Boolean);
    if (!raw.length || raw.some((n) => !/^[-+]?\d+(?:[.,]\d+)?$/.test(n))) return say("C\u1ED9t c\xF3 d\u1EEF li\u1EC7u kh\xF4ng ph\u1EA3i s\u1ED1 ho\u1EB7c d\xF9ng d\u1EA5u ph\xE2n nh\xF3m. H\xE3y d\xF9ng s\u1ED1 thu\u1EA7n, kh\xF4ng k\xE8m \u0111\u01A1n v\u1ECB.");
    const nums = raw.map((x) => Number(x.replace(",", ".")));
    if (nums.some((x) => Math.abs(x) > Number.MAX_SAFE_INTEGER)) return say("C\xF3 s\u1ED1 qu\xE1 l\u1EDBn \u0111\u1EC3 t\xEDnh ch\xEDnh x\xE1c.");
    const sum = nums.reduce((v, n) => v + n, 0);
    const op = { "tong": ["T\u1ED5ng", sum], "trung binh": ["Trung b\xECnh", sum / nums.length], "lon nhat": ["Gi\xE1 tr\u1ECB l\u1EDBn nh\u1EA5t", nums.reduce((a, b) => Math.max(a, b))], "nho nhat": ["Gi\xE1 tr\u1ECB nh\u1ECF nh\u1EA5t", nums.reduce((a, b) => Math.min(a, b))] }[m[1]];
    return say(op[0] + " c\u1ED9t **" + hdr[idx] + "** l\xE0 **" + op[1].toLocaleString("vi-VN", { maximumSignificantDigits: 14 }) + "**.\n\n\u0110\xE3 t\xEDnh " + nums.length + " d\xF2ng, b\u1ECF qua " + (rows.length - nums.length) + " \xF4 tr\u1ED1ng. D\u1EA5u ch\u1EA5m ho\u1EB7c ph\u1EA9y trong m\u1ED9t s\u1ED1 \u0111\u01B0\u1EE3c hi\u1EC3u l\xE0 d\u1EA5u th\u1EADp ph\xE2n.");
  }
  return { Wiki, Editor, Projects, Icon, Bar, Attachments, photoOf, applyPhoto, smart };
}
export {
  desktop
};
