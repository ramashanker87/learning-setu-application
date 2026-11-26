export function el(tag, text, attrs = {}) {
  const n = document.createElement(tag);
  if (text !== undefined) n.textContent = text;
  for (const [k, v] of Object.entries(attrs))
    if (k === "class") n.className = v;
    else n.setAttribute(k, v);
  return n;
}
// API content must never be interpreted as interface copy, even if it happens
// to equal a label (for example a student named "Student").
export function dataEl(tag, text, attrs = {}) {
  return el(tag, text, { ...attrs, translate: "no" });
}
export function message(text, error = false) {
  const n = document.querySelector("#message");
  n.textContent = text;
  n.className = error ? "error" : "notice";
}
export function action(label, fn) {
  const b = el("button", label, { type: "button" });
  b.addEventListener("click", async () => {
    b.disabled = true;
    try {
      await fn();
    } catch (e) {
      message(e.message, true);
    } finally {
      b.disabled = false;
    }
  });
  return b;
}
export function field(
  parent,
  name,
  label,
  value = "",
  type = "text",
  required = true,
) {
  const l = el("label", label);
  const n = el(type === "textarea" ? "textarea" : "input", undefined, {
    name,
    ...(type === "textarea" ? {} : { type }),
  });
  if (type === "checkbox") n.checked = !!value;
  else n.value = value;
  n.required = required;
  l.append(n);
  parent.append(l);
  return n;
}
export function select(parent, name, label, options, value) {
  const l = el("label", label);
  const n = el("select", undefined, { name, "aria-label": label });
  for (const [v, t, verbatim] of options) {
    const o = el("option", t, { value: v, ...(verbatim ? { translate: "no" } : {}) });
    n.append(o);
  }
  if (value) n.value = value;
  l.append(n);
  parent.append(l);
  return n;
}
export function searchableSchoolSelect(parent, options, value) {
  const label = el("label", "School");
  const wrapper = el("div", undefined, { class: "school-combobox" });
  const list = el("div", undefined, { class: "school-options", role: "listbox" });
  const input = el("input", undefined, {
    type: "text", role: "combobox", autocomplete: "off", placeholder: options.find(([id]) => !id)?.[1] || "Select school",
    "aria-autocomplete": "list", "aria-expanded": "false", "aria-label": "School",
  });
  const schoolId = el("input", undefined, { type: "hidden", name: "schoolId" });
  const choices = options.filter(([id]) => id);
  const selected = choices.find(([id]) => id === value);
  if (selected) { input.value = selected[1]; schoolId.value = selected[0]; }
  const listId = `school-options-${Math.random().toString(36).slice(2)}`;
  list.id = listId;
  input.setAttribute("aria-controls", listId);
  list.hidden = true;
  let active = 0;
  let visible = [];
  function close() {
    list.hidden = true;
    input.setAttribute("aria-expanded", "false");
    input.removeAttribute("aria-activedescendant");
  }
  function choose(choice) {
    schoolId.value = choice[0];
    input.value = choice[1];
    input.setCustomValidity("");
    input.focus();
    close();
    input.dispatchEvent(new Event("change", { bubbles: true }));
  }
  function render(query = "") {
    visible = choices.filter(([, text]) => text.toLocaleLowerCase().includes(query.toLocaleLowerCase()));
    active = 0;
    list.replaceChildren(...visible.map((choice, index) => {
      const option = el("button", choice[1], { type: "button", role: "option", id: `${listId}-${index}`, translate: "no" });
      option.setAttribute("aria-selected", String(choice[0] === schoolId.value));
      option.addEventListener("mousedown", event => event.preventDefault());
      option.addEventListener("click", () => choose(choice));
      return option;
    }));
    if (!visible.length) list.append(el("p", "No schools found"));
    list.hidden = false;
    input.setAttribute("aria-expanded", "true");
    if (visible.length) input.setAttribute("aria-activedescendant", `${listId}-${active}`);
    else input.removeAttribute("aria-activedescendant");
  }
  input.addEventListener("focus", () => render());
  input.addEventListener("input", () => {
    schoolId.value = "";
    input.setCustomValidity(input.value ? "Select a school from the list." : "");
    render(input.value.trim());
  });
  input.addEventListener("keydown", event => {
    if (event.key === "Escape") { close(); return; }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (list.hidden) render();
      else if (visible.length) active = (active + (event.key === "ArrowDown" ? 1 : -1) + visible.length) % visible.length;
      if (visible.length) input.setAttribute("aria-activedescendant", `${listId}-${active}`);
    } else if (event.key === "Enter" && !list.hidden) {
      event.preventDefault();
      if (visible.length) choose(visible[active]);
    }
  });
  wrapper.addEventListener("focusout", event => {
    if (!wrapper.contains(event.relatedTarget)) close();
  });
  input.id = `${listId}-input`;
  label.htmlFor = input.id;
  wrapper.append(input, schoolId, list);
  parent.append(label, wrapper);
  return input;
}
export function form(parent, submit, callback) {
  const f = el("form");
  f.addEventListener("submit", async (e) => {
    e.preventDefault();
    const b = f.querySelector("[type=submit]");
    b.disabled = true;
    try {
      await callback(Object.fromEntries(new FormData(f)), f);
    } catch (err) {
      message(err.message, true);
    } finally {
      b.disabled = false;
    }
  });
  const b = el("button", submit, { type: "submit" });
  parent.append(f);
  return { f, finish: () => f.append(b) };
}
export function card(parent, title, text) {
  const c = el("section", undefined, { class: "card" });
  c.append(el("h2", title));
  if (text) c.append(el("p", text));
  parent.append(c);
  return c;
}
export const showJSON = (parent, value) =>
  parent.append(dataEl("pre", JSON.stringify(value, null, 2)));
