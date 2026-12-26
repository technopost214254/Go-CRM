import { useState, useEffect, useRef } from "react";
import {
  Search,
  Plus,
  Download,
  Upload,
  Trash2,
  Bookmark,
  ChevronRight,
  ChevronLeft,
  Columns3,
  List,
  ArrowDownUp,
  Send,
  ExternalLink,
  Check,
} from "lucide-react";
import { api, money, date, title, label, parse, download } from "./api";
import { Editor, choices } from "./Editor";

export function Records({ resource, info }) {
  const key = resource.Key,
    lead = key === "leads";
  const [d, set] = useState(null),
    [selected, select] = useState([]),
    [error, fail] = useState(""),
    [version, refresh] = useState(0),
    [query, update] = useState({ page: 1, search: "", filter: "", value: "" }),
    [row, edit] = useState(null),
    [board, show] = useState(lead);
  const input = useRef(),
    first = useRef(true);
  const request = (action, opts = {}) =>
    api(action, { resource: key, ...opts });
  function reload() {
    refresh((x) => x + 1);
  }
  function change(v) {
    update({ ...query, page: 1, ...v });
  }
  async function run(fn) {
    try {
      fail("");
      await fn();
    } catch (e) {
      fail(e.message);
    }
  }
  function open(id) {
    if (lead) return location.assign("/admin/leads/view/" + id);
    run(async () => edit(await request("detail", { id: +id })));
  }
  useEffect(() => {
    let alive = true;
    const timer = setTimeout(
      () =>
        run(async () => {
          const data = await request("list", query);
          if (!alive) return;
          set(data);
          select([]);
          if (first.current) {
            first.current = false;
            const q = new URLSearchParams(location.search);
            if (q.has("id")) open(q.get("id"));
            if (q.has("new") && data.create) edit({});
          }
        }),
      150,
    );
    return () => {
      alive = false;
      clearTimeout(timer);
    };
  }, [query, version]);
  function act(action, id, value) {
    run(async () => {
      await request(action, { id: +id, value });
      reload();
    });
  }
  function doExport() {
    run(async () => download(key, (await request("export", query)).csv));
  }
  function saveFilter() {
    const value = prompt("Filter name");
    if (value)
      run(async () => {
        await request("filter", {
          value,
          values: {
            search: query.search,
            filter: query.filter,
            value: query.value,
          },
        });
        reload();
      });
  }
  const filterFields =
    d?.fields.filter(
      (f) =>
        choices(f, d).length &&
        !["groups", "staff", "participants"].includes(f.Type) &&
        f.Type !== "tags" &&
        !f.Type.startsWith("link") &&
        !f.Name.startsWith("attr_"),
    ) || [];
  const field = filterFields.find((f) => f.Name === query.filter);
  const columns =
    d?.fields
      .filter(
        (f) =>
          ![
            "tags",
            "permissions",
            "items",
            "groups",
            "password",
            "linkLead",
            "linkPerson",
            "linkWarehouse",
            "linkProduct",
            "participants",
            "staff",
            "textarea",
          ].includes(f.Type) && !f.Name.startsWith("attr_"),
      )
      .slice(0, 6) || [];
  if (key === "quotes") columns.push({ Name: "grand_total", Type: "money" });
  if (key === "emails") columns.push({ Name: "source", Label: "Folder" });
  const value = (f, r) => {
    const x = r[f.Name];
    if (f.Type === "check") return x === "1" ? "Yes" : "No";
    if (!x) return "—";
    if (f.Type.startsWith("@"))
      return choices(f, d).find((o) => o.id === x)?.label || "—";
    if (f.Type === "money") return money(x);
    if (f.Type.startsWith("date"))
      return (
        date(x) + (f.Type === "datetime-local" ? " " + x.slice(11, 16) : "")
      );
    return x;
  };
  const bulk = lead && !board && d?.edit;
  const pipeline =
    query.filter === "lead_pipeline_stage_id"
      ? d?.options.lead_pipeline_stages?.find((p) => p.id === query.value)
          ?.lead_pipeline_id
      : null;
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1>
          {resource.Title} <span className="muted">{d?.total}</span>
        </h1>
        <div className="flex flex-wrap items-center gap-2">
          {lead && (
            <button className="secondary" onClick={() => show(!board)}>
              {board ? <List /> : <Columns3 />}
              {board ? "List" : "Board"}
            </button>
          )}
          {bulk && selected.length > 0 && (
            <select
              className="control"
              aria-label="Move selected leads"
              value=""
              onChange={(e) => {
                const value = e.target.value;
                if (value)
                  run(async () => {
                    await request("bulkMove", {
                      ids: selected.map(Number),
                      value,
                    });
                    reload();
                  });
              }}
            >
              <option value="">Move {selected.length} to…</option>
              {choices({ Type: "@lead_pipeline_stages" }, d).map((o) => (
                <option key={o.id} value={o.id}>
                  {o.label}
                </option>
              ))}
            </select>
          )}
          <button className="secondary" onClick={doExport}>
            <Download />
            CSV
          </button>
          {d?.create &&
            ["leads", "persons", "organizations", "products"].includes(key) && (
              <>
                <input
                  type="file"
                  accept=".csv"
                  hidden
                  ref={input}
                  onChange={(e) => {
                    const file = e.target.files[0];
                    e.target.value = "";
                    if (file)
                      run(async () => {
                        const csv = await file.text();
                        if (confirm("Create records from " + file.name + "?")) {
                          const { count } = await request("import", { csv });
                          reload();
                          alert(count + " imported");
                        }
                      });
                  }}
                />
                <button
                  className="secondary"
                  onClick={() => input.current.click()}
                >
                  <Upload />
                  Import
                </button>
              </>
            )}
          {d?.create && (
            <button className="primary gap-2" onClick={() => edit({})}>
              <Plus size={17} />
              {key === "emails" ? "Compose" : "Add new"}
            </button>
          )}
        </div>
      </div>
      {error && (
        <p className="rounded-lg bg-red-50 p-3 text-red-800" role="alert">
          {error}
        </p>
      )}
      {d && (
        <>
          <div className="flex flex-wrap items-center gap-2">
            <div className="relative min-w-48 flex-1">
              <Search
                className="absolute left-3 top-3 text-slate-400"
                size={18}
              />
              <input
                type="search"
                placeholder={"Search " + resource.Title.toLowerCase()}
                className="control w-full pl-10"
                value={query.search}
                onChange={(e) => change({ search: e.target.value })}
              />
            </div>
            {filterFields.length > 0 && (
              <select
                className="control"
                aria-label="Filter by"
                value={query.filter}
                onChange={(e) => change({ filter: e.target.value, value: "" })}
              >
                <option value="">All records</option>
                {filterFields.map((f) => (
                  <option key={f.Name} value={f.Name}>
                    {title(f)}
                  </option>
                ))}
              </select>
            )}
            {field && (
              <select
                className="control"
                aria-label="Filter value"
                value={query.value}
                onChange={(e) => change({ value: e.target.value })}
              >
                <option value="">Any</option>
                {choices(field, d).map((o) => (
                  <option value={o.id} key={o.id}>
                    {o.label}
                  </option>
                ))}
              </select>
            )}
            <button className="secondary" onClick={saveFilter}>
              <Bookmark />
              Save filter
            </button>
          </div>
          {d.filters.length > 0 && (
            <div className="flex flex-wrap gap-2">
              {d.filters.map((f) => (
                <div
                  className="flex items-center gap-2 rounded-lg bg-sky-100 px-3 py-1 text-sm text-sky-900"
                  key={f.id}
                >
                  <button onClick={() => change(parse(f.applied, {}))}>
                    {f.name}
                  </button>
                  <button
                    aria-label="Remove filter"
                    onClick={() => act("unfilter", f.id)}
                  >
                    ×
                  </button>
                </div>
              ))}
            </div>
          )}
          {key === "emails" && (
            <p className="muted">
              Compose a draft, then queue it for delivery. Sending requires a
              configured mail worker.
            </p>
          )}
          {board ? (
            d.pipelines
              .filter((p) => !pipeline || pipeline === p.id)
              .map((p) => (
                <section key={p.id}>
                  <h2 className="mb-3">{p.name}</h2>
                  <div className="flex gap-3 overflow-x-auto pb-3">
                    {d.options.lead_pipeline_stages
                      .filter((st) => st.lead_pipeline_id === p.id)
                      .map((st) => {
                        const cards = d.rows.filter(
                          (l) => l.lead_pipeline_stage_id === st.id,
                        );
                        return (
                          <div
                            className="w-60 shrink-0 rounded-xl bg-slate-200/70 p-2"
                            key={st.id}
                            onDragOver={(e) => e.preventDefault()}
                            onDrop={(e) => {
                              e.preventDefault();
                              const id = e.dataTransfer.getData("text/plain");
                              if (d.edit && d.rows.some((x) => x.id === id))
                                act("move", id, st.id);
                            }}
                          >
                            <div className="px-2 py-3">
                              <div className="flex items-center gap-2">
                                <span
                                  className={
                                    "size-2 rounded-full " +
                                    (st.code === "won"
                                      ? "bg-emerald-500"
                                      : st.code === "lost"
                                        ? "bg-red-500"
                                        : "bg-sky-600")
                                  }
                                />
                                <b className="flex-1 text-sm">{st.label}</b>
                                <span className="muted">{cards.length}</span>
                              </div>
                              <p className="mt-1 text-xs text-slate-500">
                                {money(
                                  cards.reduce(
                                    (sum, c) => sum + Number(c.lead_value),
                                    0,
                                  ),
                                )}
                              </p>
                            </div>
                            {cards.map((c) => (
                              <button
                                key={c.id}
                                className="mb-2 block w-full rounded-lg border border-slate-200 bg-white p-3 text-left shadow-sm hover:border-sky-500"
                                draggable={d.edit}
                                onDragStart={(e) =>
                                  e.dataTransfer.setData("text/plain", c.id)
                                }
                                onClick={() => open(c.id)}
                              >
                                <strong className="block truncate text-sm">
                                  {c.title}
                                </strong>
                                <span className="muted block truncate">
                                  {
                                    d.options.persons?.find(
                                      (o) => o.id === c.person_id,
                                    )?.label
                                  }
                                </span>
                                <span className="mt-4 flex flex-wrap items-center justify-between gap-2 text-xs">
                                  <b>{money(c.lead_value)}</b>
                                  {date(c.expected_close_date)}
                                </span>
                              </button>
                            ))}
                            {d.create && (
                              <button
                                className="flex w-full items-center justify-center gap-2 py-3 text-sm text-slate-600 hover:text-sky-800"
                                onClick={() =>
                                  edit({ lead_pipeline_stage_id: st.id })
                                }
                              >
                                <Plus size={15} />
                                Add lead
                              </button>
                            )}
                          </div>
                        );
                      })}
                  </div>
                </section>
              ))
          ) : (
            <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white shadow-xs">
              <table className="w-full whitespace-nowrap text-left text-sm">
                <thead className="bg-slate-50 text-xs text-slate-600">
                  <tr>
                    {bulk && (
                      <th>
                        <input
                          type="checkbox"
                          aria-label="Select page"
                          checked={
                            !!d.rows.length && selected.length === d.rows.length
                          }
                          onChange={(e) =>
                            select(
                              e.target.checked ? d.rows.map((r) => r.id) : [],
                            )
                          }
                        />
                      </th>
                    )}
                    {columns.map((f) => (
                      <th key={f.Name}>
                        <button
                          className="flex items-center gap-1"
                          onClick={() =>
                            change({
                              sort: f.Name,
                              desc: query.sort === f.Name ? !query.desc : false,
                            })
                          }
                        >
                          {title(f)}
                          <ArrowDownUp size={12} />
                        </button>
                      </th>
                    ))}
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {d.rows.map((r) => (
                    <tr
                      className="border-t border-slate-100 hover:bg-sky-50/50"
                      key={r.id}
                    >
                      {bulk && (
                        <td>
                          <input
                            type="checkbox"
                            aria-label={"Select " + r.title}
                            checked={selected.includes(r.id)}
                            onChange={(e) =>
                              select(
                                e.target.checked
                                  ? [...selected, r.id]
                                  : selected.filter((id) => id !== r.id),
                              )
                            }
                          />
                        </td>
                      )}
                      {columns.map((f, i) => (
                        <td className="max-w-56 truncate" key={f.Name}>
                          {i === 0 ? (
                            <button
                              className="link max-w-full truncate"
                              onClick={() => open(r.id)}
                            >
                              {value(f, r)}
                            </button>
                          ) : (
                            value(f, r)
                          )}
                        </td>
                      ))}
                      <td>
                        <div className="flex items-center gap-2">
                          <button className="link" onClick={() => open(r.id)}>
                            Open
                          </button>
                          {key === "web_forms" && (
                            <a
                              className="icon"
                              href={
                                "/web-forms/forms/" + r.form_id + "/form.html"
                              }
                              target="_blank"
                            >
                              <ExternalLink />
                            </a>
                          )}
                          {key === "activities" && d.edit && (
                            <button
                              className="icon"
                              aria-label="Toggle completed"
                              onClick={() =>
                                act("move", r.id, r.is_done === "1" ? "0" : "1")
                              }
                            >
                              <Check />
                            </button>
                          )}
                          {((key === "emails" && r.source === "draft") ||
                            (key === "marketing_campaigns" &&
                              r.status !== "1")) && (
                            <button
                              className="secondary"
                              onClick={() => {
                                if (confirm("Queue for delivery?"))
                                  act("queue", r.id);
                              }}
                            >
                              <Send />
                              Queue
                            </button>
                          )}
                          {d.delete && (
                            <button
                              className="icon hover:text-red-600"
                              aria-label="Delete"
                              onClick={() => {
                                if (confirm("Delete this record permanently?"))
                                  act("delete", r.id);
                              }}
                            >
                              <Trash2 />
                            </button>
                          )}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {!d.rows.length && (
                <div className="py-14 text-center text-sm text-slate-500">
                  No records found
                </div>
              )}
            </div>
          )}
          <footer className="flex items-center justify-between text-sm text-slate-600">
            <span>
              {d.total === 0 ? 0 : (query.page - 1) * 50 + 1}–
              {Math.min(query.page * 50, d.total)} of {d.total}
            </span>
            <div className="flex gap-2">
              <button
                aria-label="Previous"
                className="icon"
                disabled={query.page === 1}
                onClick={() => change({ page: query.page - 1 })}
              >
                <ChevronLeft />
              </button>
              <button
                aria-label="Next"
                className="icon"
                disabled={query.page * 50 >= d.total}
                onClick={() => change({ page: query.page + 1 })}
              >
                <ChevronRight />
              </button>
            </div>
          </footer>
          {row && (
            <Editor
              row={row}
              d={d}
              resource={resource}
              info={info}
              close={() => edit(null)}
              saved={() => {
                edit(null);
                reload();
              }}
            />
          )}
        </>
      )}
    </>
  );
}
