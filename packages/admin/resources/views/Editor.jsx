import { useState, useEffect, useRef } from "react";
import { Plus, Trash2, X } from "lucide-react";
import { api, title, parse, money } from "./api";

export const refKey = (t) =>
  t === "staff"
    ? "users"
    : t === "participants"
      ? "persons"
      : t === "linkWarehouse"
        ? "warehouses"
        : t === "linkProduct"
          ? "products"
          : t === "linkLead"
            ? "leads"
            : t === "linkPerson"
              ? "persons"
              : t.replace(/^@/, "");
export function choices(f, d) {
  if (f.Type.includes("|"))
    return f.Type.split("|").map((id) => ({ id, label: id }));
  if (f.Type === "check")
    return [
      { id: "1", label: "Yes" },
      { id: "0", label: "No" },
    ];
  const opts = d.options[refKey(f.Type)] || [];
  if (f.Type === "@lead_pipeline_stages")
    return opts.map((o) => ({
      ...o,
      label:
        (d.pipelines?.find((p) => p.id === o.lead_pipeline_id)?.name || "") +
        " · " +
        o.label,
    }));
  return opts;
}
const permissions = [
  "dashboard",
  ...[
    "leads",
    "contacts",
    "activities",
    "quotes",
    "products",
    "warehouses",
    "tags",
  ].flatMap((k) => [k, k + ".create", k + ".edit", k + ".delete"]),
];
const defaults = {
  quantity: "0",
  allocated: "0",
  in_stock: "0",
  status: "1",
  view_permission: "individual",
  permission_type: "custom",
  type: "call",
  color: "#1684b5",
  rotten_days: "30",
  submit_button_label: "Send",
  submit_success_content: "Thank you for contacting us.",
};

export function Editor({ focus, row, d, info, resource, close, saved }) {
  const key = resource.Key;
  const [v, set] = useState(() =>
    Object.fromEntries(
      d.fields.map((f) => {
        let initial = defaults[f.Name] || "";
        if (f.Type.includes("|")) initial = f.Type.split("|")[0];
        if (f.Name === "user_id") initial = String(info.id);
        if (f.Name === "lead_pipeline_stage_id")
          initial = d.options.lead_pipeline_stages?.[0]?.id || "";
        return [f.Name, row[f.Name] ?? initial];
      }),
    ),
  );
  const [msg, say] = useState(""),
    [busy, wait] = useState(false);
  const dialog = useRef(),
    upload = useRef();
  const [files, setFiles] = useState(() => parse(row.files));
  async function fileAction(action, file) {
    try {
      if (
        action === "detach" &&
        !confirm("Permanently remove this attachment?")
      )
        return;
      const data = await api(action, {
        resource: key,
        id: +row.id,
        value: file.id,
      });
      if (action === "detach") {
        setFiles(files.filter((f) => f.id !== file.id));
        return;
      }
      const a = document.createElement("a");
      a.href = URL.createObjectURL(
        new Blob(
          [Uint8Array.from(atob(data.Content), (x) => x.charCodeAt(0))],
          { type: "application/octet-stream" },
        ),
      );
      a.download = data.Name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 30000);
    } catch (e) {
      say(e.message);
    }
  }
  useEffect(() => {
    dialog.current.showModal();
  }, []);
  const locked =
    row.id &&
    (!d.edit ||
      (key === "roles" && row.id === "1") ||
      (key === "users" && +row.id === info.id) ||
      (key === "marketing_campaigns" && row.status === "1") ||
      (key === "emails" && row.source !== "draft"));
  async function submit(e) {
    e.preventDefault();
    if (locked || busy) return;
    wait(true);
    try {
      const values = { ...v };
      if (key === "emails" && row.quote_id) values.quote_id = row.quote_id;
      const file = upload.current?.files[0];
      if (file) {
        if (!file.size || file.size > 1048576)
          throw Error("Select a nonempty file up to 1 MiB.");
        values.filename = file.name;
        values.file = await new Promise((ok, fail) => {
          const r = new FileReader();
          r.onload = () => ok(r.result.split(",")[1]);
          r.onerror = () => fail(Error("Cannot read attachment."));
          r.readAsDataURL(file);
        });
      }
      if (focus)
        await api("leadField", {
          resource: key,
          id: +row.id,
          filter: focus,
          value: v[focus],
        });
      else await api("save", { resource: key, id: +row.id || 0, values });
      saved();
    } catch (e) {
      say(e.message);
      wait(false);
    }
  }
  function field(f) {
    const k = f.Name,
      t = f.Type,
      val = v[k],
      required = f.Required || (k === "password" && !row.id);
    const update = (x) => set((old) => ({ ...old, [k]: x }));
    const attrs = {
      id: "input-" + k,
      className: "field",
      required,
      value: val,
      onChange: (e) => update(e.target.value),
    };
    if (t === "items")
      return (
        <Items
          key={k}
          products={d.options.products || []}
          value={val}
          update={update}
          quote={key === "quotes"}
        />
      );
    if (t === "check")
      return (
        <label key={k} className="flex items-center gap-2">
          <input
            type="checkbox"
            checked={val === "1"}
            onChange={(e) => update(e.target.checked ? "1" : "0")}
          />
          {title(f)}
        </label>
      );
    if (
      ["permissions", "groups", "tags", "staff", "participants"].includes(t)
    ) {
      if (t === "permissions" && v.permission_type !== "custom") return null;
      const opts =
        t === "permissions"
          ? permissions.map((id) => ({ id, label: id }))
          : d.options[refKey(t)] || [];
      if (!opts.length) return null;
      const selected = parse(val);
      return (
        <fieldset key={k} className="col-span-full">
          <legend className="mb-2">{title(f)}</legend>
          <div className="grid max-h-44 grid-cols-2 gap-2 overflow-auto rounded-lg border border-slate-200 p-3">
            {opts.map((o) => (
              <label
                className="flex items-center gap-2 break-all text-xs"
                key={o.id}
              >
                <input
                  type="checkbox"
                  checked={selected.includes(o.id)}
                  onChange={(e) =>
                    update(
                      JSON.stringify(
                        e.target.checked
                          ? [...selected, o.id]
                          : selected.filter((id) => id !== o.id),
                      ),
                    )
                  }
                />
                {o.label}
              </label>
            ))}
          </div>
        </fieldset>
      );
    }
    const select = t.startsWith("@") || t.startsWith("link") || t.includes("|");
    const opts = select ? choices(f, d) : [];
    if (select && !opts.length && !required) return null;
    const num = ["money", "percent", "adjust", "integer"].includes(t);
    const kind =
      t === "emails"
        ? "email"
        : num
          ? "number"
          : t === "phones"
            ? "tel"
            : t === "address"
              ? "text"
              : t;
    return (
      <div key={k} className={t === "textarea" ? "col-span-full" : ""}>
        <label htmlFor={attrs.id}>
          {title(f)}
          {required ? " *" : ""}
        </label>
        {select ? (
          <select {...attrs}>
            <option value="">Select…</option>
            {opts
              .filter(
                (o) =>
                  t !== "@warehouse_locations" ||
                  o.warehouse_id === v.warehouse_id,
              )
              .map((o) => (
                <option key={o.id} value={o.id}>
                  {o.label}
                </option>
              ))}
          </select>
        ) : t === "textarea" ? (
          <textarea {...attrs} className="field h-28 py-2" />
        ) : (
          <input
            {...attrs}
            type={kind}
            min={num && t !== "adjust" ? 0 : undefined}
            step={num && t !== "integer" ? 0.0001 : undefined}
            autoComplete={t === "password" ? "new-password" : "off"}
            placeholder={t === "password" ? "12–72 bytes" : ""}
          />
        )}
        {select && required && !opts.length && (
          <p className="muted mt-1">Create a linked record first.</p>
        )}
      </div>
    );
  }
  return (
    <dialog
      ref={dialog}
      onCancel={close}
      className="ml-auto h-dvh max-h-dvh w-full max-w-2xl bg-white text-slate-900 shadow-xl backdrop:bg-slate-950/35"
    >
      <form onSubmit={submit} className="flex h-full flex-col">
        <header className="flex items-center justify-between border-b border-slate-200 px-6 py-4">
          <h2>
            {row.id ? (locked ? "View" : "Edit") : "New"} · {resource.Title}
          </h2>
          <button
            className="icon"
            type="button"
            aria-label="Close"
            onClick={close}
          >
            <X />
          </button>
        </header>
        <div className="flex-1 overflow-auto p-6">
          <fieldset
            disabled={!!locked}
            className="grid gap-5 text-sm font-medium sm:grid-cols-2"
          >
            {d.fields.filter((f) => !focus || f.Name === focus).map(field)}{" "}
            {key === "emails" && row.quote_id && (
              <p>Attached · quote-{row.quote_id}.pdf</p>
            )}
          </fieldset>
          {["activities", "emails"].includes(key) && (
            <div className="mt-5 space-y-2 text-sm">
              {files.map((f) => (
                <div key={f.id} className="flex items-center gap-3">
                  <button
                    type="button"
                    className="link"
                    onClick={() => fileAction("download", f)}
                  >
                    {f.name}
                  </button>
                  {!locked && (
                    <button
                      type="button"
                      aria-label={"Remove " + f.name}
                      onClick={() => fileAction("detach", f)}
                    >
                      <Trash2 size={15} />
                    </button>
                  )}
                </div>
              ))}
              {!locked && files.length < 5 && (
                <label>
                  Attach a file (up to 1 MiB)
                  <input
                    className="field"
                    type="file"
                    required={
                      key === "activities" && v.type === "file" && !files.length
                    }
                    ref={upload}
                  />
                </label>
              )}
            </div>
          )}
          {key === "users" && +row.id === info.id && (
            <a href="/admin/account" className="link mt-4 block">
              Edit my profile
            </a>
          )}
          {key === "quotes" && row.id && (
            <button
              type="button"
              className="secondary mt-6"
              onClick={() => printQuote(row, d)}
            >
              Print / Save PDF
            </button>
          )}
        </div>
        <footer className="border-t border-slate-200 p-5">
          {msg && (
            <p role="alert" className="mb-3 text-sm text-red-700">
              {msg}
            </p>
          )}
          <div className="flex justify-end gap-3">
            <button className="secondary" type="button" onClick={close}>
              Cancel
            </button>
            {!locked && (
              <button className="primary" disabled={busy}>
                {busy ? "Saving…" : "Save"}
              </button>
            )}
          </div>
        </footer>
      </form>
    </dialog>
  );
}

export function Items({ value, products, update, quote }) {
  const rows = parse(value);
  const change = (i, patch) =>
    update(
      JSON.stringify(rows.map((r, j) => (i === j ? { ...r, ...patch } : r))),
    );
  return (
    <div className="col-span-full space-y-3">
      <div className="flex items-center justify-between">
        Products
        <button
          type="button"
          className="secondary"
          onClick={() =>
            update(
              JSON.stringify([
                ...rows,
                { product_id: "", quantity: "1", price: "", tax_percent: "0" },
              ]),
            )
          }
        >
          <Plus />
          Add item
        </button>
      </div>
      {rows.map((item, i) => (
        <div key={i} className="space-y-2 rounded-lg bg-slate-50 p-3">
          <div className="flex gap-2">
            <select
              className="field"
              aria-label="Product"
              required
              value={item.product_id}
              onChange={(e) =>
                change(i, {
                  product_id: e.target.value,
                  price:
                    products.find((p) => p.id === e.target.value)?.price || "0",
                })
              }
            >
              <option value="">Choose product</option>
              {products.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.sku} · {p.label}
                </option>
              ))}
            </select>
            <button
              type="button"
              aria-label="Remove item"
              className="icon"
              onClick={() =>
                update(JSON.stringify(rows.filter((_, j) => j !== i)))
              }
            >
              <Trash2 />
            </button>
          </div>
          <div className="flex gap-2">
            {["quantity", "price", ...(quote ? ["tax_percent"] : [])].map(
              (k) => (
                <label key={k}>
                  {k === "tax_percent" ? "Tax %" : k}
                  <input
                    className="field"
                    type="number"
                    min={k === "quantity" ? 1 : 0}
                    step={k === "quantity" ? 1 : 0.0001}
                    required
                    value={item[k]}
                    onChange={(e) => change(i, { [k]: e.target.value })}
                  />
                </label>
              ),
            )}
          </div>
        </div>
      ))}
      {!!rows.length && (
        <p className="text-right">
          Subtotal{" "}
          {money(rows.reduce((sum, r) => sum + r.price * r.quantity, 0))}
        </p>
      )}
    </div>
  );
}

export function printQuote(row, d) {
  const w = window.open("", "_blank");
  if (!w) return;
  const lines = [
    row.subject,
    "Quote #" + row.id,
    "Customer: " +
      d.options.persons?.find((p) => p.id === row.person_id)?.label,
    "Valid until: " + (row.expired_at || "—"),
    row.description,
    ...parse(row.items).map(
      (i) =>
        (d.options.products?.find((p) => p.id === i.product_id)?.label ||
          "Item") +
        " · " +
        i.quantity +
        " × " +
        money(i.price) +
        " · Tax " +
        Number(i.tax_percent) +
        "%",
    ),
    "Subtotal " + money(row.sub_total),
    "Discount " + money(row.discount_amount),
    "Tax " + money(row.tax_amount),
    "Adjustment " + money(row.adjustment_amount),
    "Total " + money(row.grand_total),
  ];
  for (const [i, line] of lines.entries()) {
    const p = w.document.createElement(i ? "p" : "h1");
    p.textContent = line;
    w.document.body.appendChild(p);
  }
  w.document.title = "Quote " + row.id;
  w.print();
}
