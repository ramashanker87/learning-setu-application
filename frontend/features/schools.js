import { api, session } from "../api.js";
import { el, dataEl, field, form, action, message } from "../ui.js";

export async function schools(root) {
  root.append(el("h1", "Schools"));
  const role = session.me.memberships.find(m => m.orgId === session.org)?.role;
  const { items } = await api("/tenant/schools");
  root.append(el("p", "Schools added here are available in the New student dropdown for this organization."));
  if (items.length) {
    const scroll = el("div", undefined, { class: "review-table-scroll", tabindex: "0", role: "region", "aria-label": "Organization schools" });
    const table = el("table", undefined, { class: "review-table" });
    table.append(el("caption", `${items.length} schools`));
    const head = el("thead"), row = el("tr");
    for (const label of ["School name", "Block", "District", "State", ...(role === "ORG_ADMIN" ? ["Actions"] : [])]) row.append(el("th", label, { scope: "col" }));
    head.append(row); table.append(head);
    const body = el("tbody");
    for (const school of items) {
      const row = el("tr");
      row.append(dataEl("th", school.name, { scope: "row" }));
      for (const key of ["block", "district", "state"]) row.append(dataEl("td", school[key]));
      if (role === "ORG_ADMIN") {
        const actions = el("td", undefined, { class: "school-actions" });
        const edit = action("Edit school", () => editSchool(root, school));
        edit.className = "quiet-button";
        const remove = action("Delete school", () => deleteSchool(root, school));
        remove.className = "danger-outline-button";
        actions.append(edit, remove);
        row.append(actions);
      }
      body.append(row);
    }
    table.append(body); scroll.append(table); root.append(scroll);
  } else root.append(el("p", "No schools have been added yet."));
  if (role !== "ORG_ADMIN") return;
  const { f, finish } = form(root, "Add school", async data => {
    await api("/tenant/schools", "POST", data);
    root.replaceChildren(); await schools(root); message("School added. It is now available when adding students.");
  });
  f.append(el("h2", "Add school"));
  for (const [key, label] of [["name", "School name"], ["block", "Block"], ["district", "District"], ["state", "State"]])
    field(f, key, label).maxLength = 200;
  finish();
}

function editSchool(root, school) {
  root.replaceChildren(el("h1", "Edit school"), dataEl("p", school.name));
  const { f, finish } = form(root, "Save school changes", async data => {
    await api(`/tenant/schools/${school.sk}`, "PUT", data);
    root.replaceChildren(); await schools(root); message("School updated.");
  });
  for (const [key, label] of [["name", "School name"], ["block", "Block"], ["district", "District"], ["state", "State"]])
    field(f, key, label, school[key]).maxLength = 200;
  finish();
  const cancel = action("Cancel", async () => { message(""); root.replaceChildren(); await schools(root); });
  cancel.className = "quiet-button"; f.append(cancel);
}

function deleteSchool(root, school) {
  root.replaceChildren(el("h1", "Delete school"), dataEl("p", school.name), el("p", "Ask a teacher to move or delete students linked to this school before deleting it.", { class: "notice" }));
  const { f, finish } = form(root, "Delete school permanently", async data => {
    if (data.confirmName !== school.name) throw new Error("Enter the school name exactly to confirm deletion.");
    await api(`/tenant/schools/${school.sk}`, "DELETE", {});
    root.replaceChildren(); await schools(root); message("School deleted.");
  });
  const confirmation = field(f, "confirmName", "Type the school name to confirm");
  confirmation.autocomplete = "off";
  finish();
  const remove = f.querySelector('[type="submit"]'); remove.className = "danger-button"; remove.disabled = true;
  confirmation.oninput = () => { remove.disabled = confirmation.value !== school.name; };
  const cancel = action("Cancel", async () => { message(""); root.replaceChildren(); await schools(root); });
  cancel.className = "quiet-button"; f.append(cancel);
}
