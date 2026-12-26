import { useEffect, useState } from "react";
import { ArrowLeft } from "lucide-react";
import { api } from "@admin/api";
import { Editor } from "@admin/Editor";
import { LeadInfo } from "./LeadInfo";
import { Pipeline } from "./Pipeline";
import { Timeline } from "./Timeline";
import { Products, Quotes } from "./Sales";

export function LeadView({ id, info, items }) {
  const [data, setData] = useState(null);
  const [editor, edit] = useState(null);
  const [error, fail] = useState("");
  const [busy, setBusy] = useState(false);
  async function run(fn) {
    if (busy) return;
    setBusy(true);
    fail("");
    try {
      await fn();
    } catch (e) {
      fail(e.message);
    } finally {
      setBusy(false);
    }
  }
  async function refresh() {
    const view = await api("leadView", { resource: "leads", id });
    const meta = await api("editor", { resource: "leads" });
    document.title = view.lead.title + " · mahi-go-crm";
    setData({ view, meta });
  }
  useEffect(() => {
    run(refresh);
  }, [id]);
  function open(resource, row = {}, focus) {
    run(async () => {
      const d =
        resource === "leads" ? data.meta : await api("editor", { resource });
      if (row.id) row = await api("detail", { resource, id: +row.id });
      edit({ resource: items[resource], d, row, focus });
    });
  }
  function act(action, resource, record, value, values) {
    if (
      action.startsWith("unlink") &&
      !confirm("Unlink this record from the lead?")
    )
      return;
    if (action === "delete" && !confirm("Permanently delete this record?"))
      return;
    if (action === "queue" && !confirm("Queue this message for delivery?"))
      return;
    return run(async () => {
      await api(action, { resource, id: +record, value, values });
      await refresh();
    });
  }
  function move(stage, values) {
    return act("move", "leads", id, stage, {
      previous: data.view.lead.lead_pipeline_stage_id,
      ...values,
    });
  }
  if (!data) return <p role="status">{error || "Loading lead…"}</p>;
  const { view, meta } = data;
  const query = new URLSearchParams(location.search);
  const key =
    query.get("tab") || (query.get("from") === "quotes" ? "quotes" : "all");
  const tabs = { all: "Activity", description: "Description" };
  if (view.rights.products) tabs.products = "Products";
  if (view.rights.quotes) tabs.quotes = "Quotes";
  const tab = Object.hasOwn(tabs, key) ? key : "all";
  return (
    <>
      <a className="link inline-flex items-center gap-2" href="/admin/leads">
        <ArrowLeft size={16} />
        Leads
      </a>
      {error && (
        <p className="text-rose-700" role="alert">
          {error}
        </p>
      )}
      <div className="grid items-start gap-5 lg:grid-cols-[300px_minmax(0,1fr)]">
        <LeadInfo view={view} meta={meta} open={open} />
        <div className="min-w-0 space-y-4 max-lg:row-start-1">
          <Pipeline
            lead={view.lead}
            pipeline={view.pipeline}
            options={meta.options}
            editable={meta.edit && !busy}
            move={move}
          />
          <section className="panel space-y-4">
            <div className="flex gap-5 overflow-x-auto border-b border-slate-200">
              {Object.entries(tabs).map(([k, label]) => (
                <a
                  key={k}
                  className="border-b-2 border-transparent pb-3 text-sm font-medium text-slate-500 aria-[current]:border-sky-700 aria-[current]:text-sky-700"
                  aria-current={tab === k ? "page" : undefined}
                  href={"?tab=" + k}
                >
                  {label}
                </a>
              ))}
            </div>
            {tab === "all" && <Timeline view={view} open={open} act={act} />}
            {tab === "description" && (
              <>
                <p className="whitespace-pre-wrap">
                  {view.lead.description || "No description"}
                </p>
                {meta.edit && (
                  <button
                    className="link"
                    onClick={() => open("leads", view.lead, "description")}
                  >
                    Edit description
                  </button>
                )}
              </>
            )}
            {tab === "products" && (
              <Products view={view} meta={meta} open={open} />
            )}
            {tab === "quotes" && (
              <Quotes meta={meta} view={view} open={open} act={act} run={run} />
            )}
          </section>
        </div>
      </div>
      {editor && (
        <Editor
          {...editor}
          info={info}
          close={() => edit(null)}
          saved={() => {
            edit(null);
            run(refresh);
          }}
        />
      )}
    </>
  );
}
