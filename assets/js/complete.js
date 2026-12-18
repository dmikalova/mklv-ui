// The autocomplete of the complete package: a combobox with a list of
// suggestions under a field. Each field with data-mk-complete gets it. The
// attribute is the id of a JSON script with the data (complete.Data), and
// aria-controls is the id of the list.
//
// mklvComplete.suggest is the part without the page, so a test can run it.
(() => {
  // fold is a text without case and accents, for the matches.
  const fold = (s) =>
    String(s)
      .normalize("NFKD")
      .replace(/[̀-ͯ]/g, "")
      .toLowerCase()
      .replace(/æ/g, "ae")
      .replace(/œ/g, "oe")
      .replace(/ß/g, "ss")
      .replace(/ø/g, "o")
      .replace(/ł/g, "l")
      .replace(/[‘’]/g, "'")
      .replace(/[“”]/g, '"');

  const opRe = /(!=|<=|>=|=|:|<|>)/;

  // wordAt returns the word around the caret. A word ends at a space or a
  // parenthesis.
  const wordAt = (value, caret) => {
    const before = value.slice(0, caret);
    const after = value.slice(caret);
    const start = caret - (before.match(/[^\s()]*$/)?.[0].length ?? 0);
    const end = caret + (after.match(/^[^\s()]*/)?.[0].length ?? 0);
    return { start, end, word: value.slice(start, caret) };
  };

  // openParen returns the place of the parenthesis that the caret is in,
  // and whether the caret is in quotes. It skips the parentheses in quotes.
  const openParen = (before) => {
    const stack = [];
    let quote = -1;
    for (let i = 0; i < before.length; i++) {
      const c = before[i];
      if (c === '"') quote = quote < 0 ? i : -1;
      else if (quote >= 0) continue;
      else if (c === "(") stack.push(i);
      else if (c === ")") stack.pop();
    }
    return { paren: stack.length ? stack[stack.length - 1] : -1, quote };
  };

  // matchNames returns the names that start with the text, then the names
  // with a word that starts with it, then the names that have it.
  const matchNames = (names, text, max) => {
    const p = fold(text).trim();
    if (!p) return [];
    const starts = [];
    const words = [];
    const has = [];
    for (const n of names) {
      const f = fold(n);
      if (f.startsWith(p)) starts.push(n);
      else if (f.includes(" " + p) || f.includes("-" + p)) words.push(n);
      else if (f.includes(p)) has.push(n);
      if (starts.length >= max) break;
    }
    return starts.concat(words, has).slice(0, max);
  };

  const numItems = (base, rangeBase) =>
    [
      ["=", "Equal to"],
      ["!=", "Not equal to"],
      ["<", "Less than"],
      ["<=", "Less than or equal to"],
      [">", "More than"],
      [">=", "More than or equal to"],
    ]
      .map(([o, note]) => ({ text: o, insert: base + o, note, num: true }))
      .concat([
        {
          text: ":2..4",
          insert: rangeBase,
          note: "A range: type the low and the high number",
          num: true,
        },
      ]);

  const opItems = (p) =>
    [
      { text: "or", insert: "or ", note: "Either side matches" },
      { text: "not", insert: "not ", note: "The next term does not match" },
      { text: "(", insert: "(", note: "Start a group" },
    ].filter((o) => !p || o.text.startsWith(p));

  const fieldItems = (fields, p) =>
    fields
      .filter((f) => !p || f.name.startsWith(p) || (f.alias && f.alias.startsWith(p)))
      .map((f) => {
        const t = f.name + (f.sub ? "(" : ":");
        const alias = f.alias ? f.alias + (f.sub ? "(" : ":") : "";
        return {
          text: t,
          insert: t,
          note: alias ? `${alias} · ${f.desc || ""}` : f.desc || "",
          // After a number field, the comparisons come next.
          next: true,
        };
      });

  const nameItems = (names, text, max, quote) =>
    matchNames(names, text, max).map((n) => ({
      text: n,
      insert: quote ? `"${n.replace(/"/g, "")}"` : n,
      kind: "name",
    }));

  // suggest returns the suggestions for a value with the caret at caret:
  // { items, start, end }, where a taken item replaces start to end. It
  // returns { names: true } when it needs the name list, which names
  // holds once it is loaded.
  const suggest = (data, value, caret, names) => {
    const none = { items: [], start: caret, end: caret };
    const max = data.max || 0;
    if (data.mode === "names") {
      if (!names) return { names: true };
      return {
        items: nameItems(names, value.slice(0, caret), max || 20, false),
        start: 0,
        end: value.length,
      };
    }
    const fields = data.fields || [];
    const byName = (n) => fields.find((x) => x.name === n || x.alias === n);
    const before = value.slice(0, caret);

    // In the parentheses of a Sub field, the names: card("lib → "Library
    // Access". The quote can be open or not there yet.
    const { paren, quote } = openParen(before);
    if (paren >= 0) {
      const f = byName((before.slice(0, paren).match(/-?([A-Za-z]+)$/)?.[1] || "").toLowerCase());
      if (f && f.sub && data.names) {
        let start;
        let text;
        if (quote >= 0) {
          start = quote;
          text = before.slice(quote + 1);
        } else {
          const w = wordAt(value, caret);
          if (opRe.test(w.word) || w.word.length < 2) return none;
          start = w.start;
          text = w.word;
        }
        if (!text.trim()) return none;
        if (!names) return { names: true };
        // A closing quote right after the caret is part of the name.
        const tail = value.slice(caret).match(/^[^"()]*"/);
        const end = quote >= 0 && tail ? caret + tail[0].length : caret;
        return { items: nameItems(names, text, max || 20, true), start, end };
      }
    }

    const { start, end, word } = wordAt(value, caret);
    const neg = word.startsWith("-") ? 1 : 0;
    const w = word.slice(neg);
    const op = w.match(opRe);
    if (op) {
      const name = w.slice(0, op.index).toLowerCase();
      const f = byName(name);
      const rest = w.slice(op.index + op[0].length);
      const base = w.slice(0, op.index);
      if (f && op[0] === ":" && rest === "" && f.num) {
        return { items: numItems(base, base + ":"), start: start + neg, end };
      }
      if (f && op[0] === ":" && rest && (f.numkeys || []).some((k) => fold(k) === fold(rest))) {
        return { items: numItems(w, w + ":"), start: start + neg, end };
      }
      if (!f || !f.values || op[0] !== ":") return none;
      let vs = op.index + 1;
      if (f.list) {
        const comma = w.lastIndexOf(",");
        if (comma >= vs) vs = comma + 1;
      }
      const p = fold(w.slice(vs));
      const label = (v) => (f.labels && f.labels[v]) || "";
      const starts = f.values.filter((v) => fold(v).startsWith(p) || fold(label(v)).startsWith(p));
      const has = f.values.filter(
        (v) => !starts.includes(v) && (fold(v).includes(p) || fold(label(v)).includes(p)),
      );
      const items = starts
        .concat(has)
        .filter((v) => fold(v) !== p)
        .slice(0, max || 50)
        .map((v) => ({
          text: v,
          insert: v,
          note: label(v),
          icon: f.icons && f.icons[v],
          // A key that takes a number gets the comparisons next.
          next: (f.numkeys || []).includes(v),
        }));
      return { items, start: start + neg + vs, end };
    }
    const p = w.toLowerCase();
    const prev = value.slice(0, start).trim();
    // After a term, the operators come first. At the start, or after "(",
    // "or" or "not", only the fields make sense.
    const afterTerm = prev !== "" && !/(^|\s)(or|and|not)$|\($/i.test(prev);
    let items = fieldItems(fields, p);
    if (data.ops && afterTerm && !neg) items = opItems(p).concat(items);
    // A word that is a whole field name already needs no list.
    items = items.filter((it) => it.text !== w);
    return { items: items.slice(0, max || 50), start: start + neg, end };
  };


  // closes reports whether a "(" at the caret gets its ")": the caret is
  // not in quotes, and no word comes right after it.
  const closes = (value, caret) =>
    openParen(value.slice(0, caret)).quote < 0 && /^($|[\s)])/.test(value.slice(caret));

  // balanced reports whether each "(" of the value outside quotes has its
  // ")".
  const balanced = (value) => {
    let depth = 0;
    let quote = false;
    for (const c of value) {
      if (c === '"') quote = !quote;
      else if (quote) continue;
      else if (c === "(") depth++;
      else if (c === ")") depth--;
    }
    return depth === 0;
  };

  // paren returns the value and the caret after a key in the field, or null
  // when the key needs no help. "(" adds its ")", or puts a selection in
  // parentheses. ")" steps over a ")" that is already there. Backspace
  // between "(" and ")" removes both.
  const paren = (value, start, end, key) => {
    const before = value.slice(0, start);
    const after = value.slice(end);
    if (key === "(" && start !== end && openParen(before).quote < 0) {
      return { value: `${before}(${value.slice(start, end)})${after}`, caret: end + 2 };
    }
    if (start !== end) return null;
    if (key === "(" && closes(value, start)) {
      return { value: `${before}()${after}`, caret: start + 1 };
    }
    if (key === ")" && after[0] === ")" && balanced(value)) {
      return { value, caret: start + 1 };
    }
    if (key === "Backspace" && before.endsWith("(") && after[0] === ")" && balanced(value)) {
      return { value: before.slice(0, -1) + after.slice(1), caret: start - 1 };
    }
    return null;
  };

  globalThis.mklvComplete = { suggest, fold, matchNames, paren };

  if (typeof document === "undefined") return;

  // ---- The page ---------------------------------------------------------

  const loaded = new Map();
  const loadNames = (url) => {
    if (!loaded.has(url)) {
      const entry = { names: null };
      entry.promise = fetch(url)
        .then((r) => (r.ok ? r.text() : ""))
        .then((t) => {
          entry.names = t.split("\n").filter(Boolean);
        })
        .catch(() => {
          entry.names = [];
        });
      loaded.set(url, entry);
    }
    return loaded.get(url);
  };

  const dataOf = (input) => {
    if (input._mkData) return input._mkData;
    let d = {};
    try {
      d = JSON.parse(document.getElementById(input.dataset.mkComplete)?.textContent || "{}");
    } catch {
      d = {};
    }
    input._mkData = d;
    return d;
  };

  const field = (el) =>
    (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) && el.dataset.mkComplete
      ? el
      : null;
  const listOf = (input) => document.getElementById(input.getAttribute("aria-controls"));

  // The state of the open list. One list is open at a time.
  let state = null;

  // Only a combobox allows aria-expanded. The search bar field is a
  // searchbox, so it does not get it.
  const setExpanded = (input, open) => {
    if (input?.getAttribute("role") === "combobox") {
      input.setAttribute("aria-expanded", String(open));
    }
  };

  const close = (input) => {
    const ul = input && listOf(input);
    if (ul) {
      ul.hidden = true;
      ul.replaceChildren();
    }
    setExpanded(input, false);
    input?.removeAttribute("aria-activedescendant");
    state = null;
  };

  const render = (input) => {
    const ul = listOf(input);
    if (!ul || !state) return;
    ul.replaceChildren(
      ...state.items.map((it, i) => {
        const li = document.createElement("li");
        li.setAttribute("role", "option");
        li.id = `${ul.id}-${i}`;
        li.dataset.i = String(i);
        if (it.kind) li.dataset.kind = it.kind;
        li.setAttribute("aria-selected", String(i === state.at));
        if (it.icon) {
          const ic = document.createElement(it.icon.mask ? "span" : "img");
          ic.className = it.icon.mask ? "mk-ac-icon mask" : "mk-ac-icon";
          if (it.icon.mask) ic.style.setProperty("--mk-ac-icon", `url(${it.icon.url})`);
          else ic.src = it.icon.url;
          ic.setAttribute("aria-hidden", "true");
          if (!it.icon.mask) ic.alt = "";
          li.append(ic);
        }
        const t = document.createElement("span");
        t.className = "mk-ac-text";
        t.textContent = it.text;
        li.append(t);
        if (it.note) {
          const n = document.createElement("span");
          n.className = "mk-ac-note";
          n.textContent = it.note;
          li.append(n);
        }
        return li;
      }),
    );
    ul.hidden = false;
    setExpanded(input, true);
    if (state.at >= 0) {
      input.setAttribute("aria-activedescendant", `${ul.id}-${state.at}`);
      ul.children[state.at]?.scrollIntoView({ block: "nearest" });
    } else {
      input.removeAttribute("aria-activedescendant");
    }
  };

  const update = (input) => {
    if (document.activeElement !== input) return close(input);
    const data = dataOf(input);
    const caret = input.selectionStart ?? input.value.length;
    const entry = data.names ? loadNames(data.names) : null;
    const r = suggest(data, input.value, caret, entry?.names);
    if (r.names) {
      // The names come later: suggest again when they are here.
      entry.promise.then(() => update(input));
      return;
    }
    if (!r.items.length) return close(input);
    // No item is chosen at first, so Enter keeps its own work. Tab takes
    // the first item, and the arrow keys choose one.
    state = { input, items: r.items, start: r.start, end: r.end, at: -1 };
    render(input);
  };

  let quiet = false;

  const accept = (input, i) => {
    const it = state?.items[i];
    if (!it) return;
    const { start, end } = state;
    const after = input.value.slice(end);
    let value = input.value.slice(0, start) + it.insert;
    const caret = value.length;
    // A field that takes a query, and "(", get their ")" as a typed "("
    // does.
    if (it.insert.endsWith("(") && closes(value + after, caret)) value += ")";
    input.value = value + after;
    input.setSelectionRange?.(caret, caret);
    close(input);
    quiet = true;
    input.dispatchEvent(new Event("input", { bubbles: true }));
    quiet = false;
    // After a field or a key that takes a number, the next suggestions
    // come at once. After a value the user types on.
    if (it.next) update(input);
  };

  // The keys run in the capture phase, before a form's Enter and the keys
  // of ui.js, so the list can take Enter, Tab and Esc.
  document.addEventListener(
    "keydown",
    (e) => {
      const input = field(e.target);
      if (!input) return;
      const stop = () => {
        e.preventDefault();
        e.stopImmediatePropagation();
      };
      if (!e.isComposing && !e.ctrlKey && !e.metaKey && !e.altKey) {
        const p = paren(
          input.value,
          input.selectionStart ?? input.value.length,
          input.selectionEnd ?? input.value.length,
          e.key,
        );
        if (p) {
          stop();
          input.value = p.value;
          input.setSelectionRange?.(p.caret, p.caret);
          input.dispatchEvent(new Event("input", { bubbles: true }));
          return;
        }
      }
      const open =state && state.input === input && !listOf(input)?.hidden;
      if (open) {
        const n = state.items.length;
        if (e.key === "ArrowDown" || e.key === "ArrowUp") {
          stop();
          const d = e.key === "ArrowDown" ? 1 : -1;
          state.at = state.at < 0 ? (d > 0 ? 0 : n - 1) : (state.at + d + n) % n;
          render(input);
          return;
        }
        if (e.key === "Tab" && !e.shiftKey) {
          stop();
          accept(input, Math.max(state.at, 0));
          return;
        }
        if (e.key === "Enter" && state.at >= 0) {
          stop();
          accept(input, state.at);
          return;
        }
        if (e.key === "Enter") close(input);
        if (e.key === "Escape") {
          // Esc closes the list and keeps the text: a search field clears
          // its text on Esc.
          stop();
          close(input);
          return;
        }
      } else if (e.key === "ArrowDown" && !e.altKey) {
        stop();
        update(input);
      } else if (e.key === "Escape") {
        // With a dialog beside the page open, Esc closes it (ui.js), and the
        // field keeps the focus.
        if (document.querySelector("dialog[open][data-mk-beside]")) {
          e.preventDefault();
          return;
        }
        // A search field clears its text on Esc. Here Esc leaves the field
        // and keeps the text, as ui.js does for the other fields.
        stop();
        input.blur();
      }
    },
    true,
  );

  document.addEventListener("input", (e) => {
    const input = field(e.target);
    if (input && !quiet) update(input);
  });
  // The focus of the page load (data-mk-focus) does not open the list: it
  // opens after the first key or press of the reader.
  let acted = false;
  const act = () => (acted = true);
  document.addEventListener("keydown", act, true);
  document.addEventListener("pointerdown", act, true);
  document.addEventListener("focusin", (e) => {
    const input = field(e.target);
    if (input && acted) update(input);
  });
  document.addEventListener("focusout", (e) => {
    const input = field(e.target);
    if (input) setTimeout(() => document.activeElement !== input && close(input), 150);
  });
  document.addEventListener("keyup", (e) => {
    const input = field(e.target);
    if (input && ["ArrowLeft", "ArrowRight", "Home", "End"].includes(e.key)) update(input);
  });
  document.addEventListener("mouseup", (e) => {
    const input = field(e.target);
    if (input) update(input);
  });

  // A press on the list keeps the focus in the field, and a click takes
  // the item.
  document.addEventListener("mousedown", (e) => {
    if (e.target.closest?.(".mk-ac")) e.preventDefault();
  });
  document.addEventListener("click", (e) => {
    const li = e.target.closest?.(".mk-ac [role=option]");
    if (!li || !state) return;
    e.preventDefault();
    const input = state.input;
    accept(input, Number(li.dataset.i));
    input.focus();
  });

  // A press outside the field and the list closes the list. A phone keeps
  // the focus in the field after a tap on the page.
  document.addEventListener("pointerdown", (e) => {
    if (!state) return;
    if (e.target === state.input || e.target.closest?.(".mk-ac")) return;
    close(state.input);
  });
})();
