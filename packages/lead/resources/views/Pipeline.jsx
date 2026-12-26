import { useEffect, useRef, useState } from "react";
import { Check, Flag } from "lucide-react";
import { money } from "@admin/api";

export function Pipeline({ lead, pipeline, options, editable, move }) {
  const [closing, setClosing] = useState(null);
  const stages = options.lead_pipeline_stages.filter(
    (s) => s.lead_pipeline_id === lead.lead_pipeline_id,
  );
  const current = stages.findIndex((s) => s.id === lead.lead_pipeline_stage_id);
  function select(stage) {
    if (["won", "lost"].includes(stage.code)) setClosing(stage);
    else move(stage.id);
  }
  return (
    <section className="panel space-y-4" aria-label="Lead pipeline">
      <div className="flex items-center justify-between gap-2">
        <h2 className="flex items-center gap-2">
          <Flag size={17} className="text-sky-700" />
          {pipeline.name} pipeline
        </h2>
        <span className="muted">
          {lead.closed_at
            ? "Closed " + lead.closed_at.slice(0, 10)
            : stages[current]?.label}
        </span>
      </div>
      <div className="flex flex-wrap gap-1.5">
        {stages.map((stage, i) => {
          const active = i === current;
          let color = "bg-slate-100 text-slate-600";
          if (i < current && stage.code !== "won")
            color = "bg-sky-100 text-sky-800";
          if (stage.code === "won") color = "bg-emerald-50 text-emerald-800";
          if (stage.code === "lost") color = "bg-rose-50 text-rose-800";
          if (active)
            color =
              ({ won: "bg-emerald-700", lost: "bg-rose-700" }[stage.code] ||
                "bg-sky-700") + " text-white";
          return (
            <button
              key={stage.id}
              aria-current={active ? "step" : undefined}
              disabled={active || !editable}
              onClick={() => select(stage)}
              className={
                "flex min-h-11 flex-1 items-center justify-center gap-1 rounded-lg px-3 py-2 text-sm font-semibold whitespace-nowrap enabled:hover:ring-2 enabled:hover:ring-sky-300 disabled:opacity-100 " +
                color
              }
            >
              {active && <Check size={16} />}
              {stage.label}
            </button>
          );
        })}
      </div>
      {lead.closed_at && (
        <p className="text-sm">
          {pipeline.code === "won"
            ? "Won value · " + money(lead.lead_value)
            : lead.lost_reason}
        </p>
      )}
      {closing && (
        <CloseLead
          stage={closing}
          lead={lead}
          close={() => setClosing(null)}
          move={move}
        />
      )}
    </section>
  );
}
function CloseLead({ stage, lead, close, move }) {
  const dialog = useRef();
  const [busy, setBusy] = useState(false);
  const won = stage.code === "won";
  useEffect(() => {
    dialog.current.showModal();
  }, []);
  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    await move(stage.id, Object.fromEntries(new FormData(e.currentTarget)));
    close();
  }
  return (
    <dialog
      ref={dialog}
      onCancel={close}
      className="m-auto w-full max-w-sm rounded-xl p-6 shadow-xl backdrop:bg-slate-950/40"
    >
      <form className="space-y-4 text-sm" onSubmit={submit}>
        <h2>Mark as {stage.label}</h2>
        {won ? (
          <label className="block">
            Won value
            <input
              className="field"
              name="lead_value"
              type="number"
              min="0"
              step="0.0001"
              required
              defaultValue={lead.lead_value || 0}
            />
          </label>
        ) : (
          <label className="block">
            Lost reason
            <textarea
              className="field h-24"
              name="lost_reason"
              maxLength="1000"
              required
            />
          </label>
        )}
        <label className="block">
          Closed at (UTC)
          <input
            className="field"
            name="closed_at"
            type="datetime-local"
            required
            defaultValue={new Date().toISOString().slice(0, 16)}
          />
        </label>
        <div className="flex justify-end gap-3">
          <button type="button" className="secondary" onClick={close}>
            Cancel
          </button>
          <button disabled={busy} className="primary">
            Save
          </button>
        </div>
      </form>
    </dialog>
  );
}
