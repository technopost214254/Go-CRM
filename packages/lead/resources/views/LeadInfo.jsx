import {
  Mail,
  Paperclip,
  StickyNote,
  CalendarPlus,
  Pencil,
  UserRound,
} from "lucide-react";
import { money, parse, title } from "@admin/api";

export function LeadInfo({ view, meta, open }) {
  const { lead, person, rights, panels } = view;
  const tags = (meta.options.tags || []).filter((t) =>
    parse(lead.tags).includes(t.id),
  );
  function activity(type) {
    open("activities", {
      type,
      lead: lead.id,
      person: person?.id || "",
      is_done: ["note", "file"].includes(type) ? "1" : "0",
    });
  }
  function compose() {
    open("emails", {
      lead_id: lead.id,
      person_id: person?.id || "",
      recipient: person?.emails || "",
    });
  }
  const fields = meta.fields.filter(
    (f) =>
      [
        "lead_source_id",
        "lead_type_id",
        "expected_close_date",
        "user_id",
      ].includes(f.Name) || f.Name.startsWith("attr_"),
  );
  return (
    <aside className="min-w-0 space-y-4">
      <section className="panel space-y-4">
        <div className="flex items-start justify-between gap-3">
          <h1 className="break-words">{lead.title}</h1>
          {meta.edit && (
            <button
              className="icon shrink-0"
              aria-label="Edit lead"
              onClick={() => open("leads", lead)}
            >
              <Pencil />
            </button>
          )}
        </div>
        <p className="text-xl font-semibold text-sky-800">
          {money(lead.lead_value)}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          {tags.map((t) => (
            <span key={t.id} className="rounded bg-slate-100 px-2 py-1 text-xs">
              <span style={{ color: t.color }}>●</span> {t.label}
            </span>
          ))}
          {meta.edit && !!meta.options.tags?.length && (
            <button
              className="link"
              onClick={() => open("leads", lead, "tags")}
            >
              {tags.length ? "Manage tags" : "+ Add tags"}
            </button>
          )}
        </div>
        {rights.tags?.create && !meta.options.tags?.length && (
          <button className="link" onClick={() => open("tags")}>
            Create first tag
          </button>
        )}
        <div className="grid grid-cols-2 gap-2">
          {rights.emails?.create && (
            <button className="secondary" onClick={compose}>
              <Mail />
              Mail
            </button>
          )}
          {rights.activities?.create && (
            <>
              <button className="secondary" onClick={() => activity("file")}>
                <Paperclip />
                File
              </button>
              <button className="secondary" onClick={() => activity("note")}>
                <StickyNote />
                Note
              </button>
              <button className="secondary" onClick={() => activity("call")}>
                <CalendarPlus />
                Activity
              </button>
            </>
          )}
        </div>
      </section>
      {panels.map((p) => (
        <section key={p.Key} className="panel">
          <h2>{p.Title}</h2>
          <p className="muted">{p.Text}</p>
        </section>
      ))}
      <section className="panel">
        <h2 className="mb-3">Lead details</h2>
        <dl>
          {fields.map((f) => {
            let value = lead[f.Name];
            if (f.Type.startsWith("@"))
              value = meta.options[f.Type.slice(1)]?.find(
                (o) => o.id === value,
              )?.label;
            if (f.Type === "check") value = value === "1" ? "Yes" : "No";
            return (
              <div key={f.Name} className="line justify-between">
                <dt className="muted">{title(f)}</dt>
                <dd className="max-w-1/2 text-right break-words">
                  {value || "—"}
                </dd>
              </div>
            );
          })}
          <div className="line justify-between">
            <dt className="muted">Created</dt>
            <dd>{lead.created_at.slice(0, 10)}</dd>
          </div>
        </dl>
      </section>
      {rights.persons && (
        <section className="panel space-y-2 text-sm">
          <h2 className="flex items-center gap-2">
            <UserRound size={17} />
            Contact person
          </h2>
          {person ? (
            <>
              <button className="link" onClick={() => open("persons", person)}>
                {person.name}
              </button>
              <p>
                {[person.job_title, person.organization]
                  .filter(Boolean)
                  .join(" · ")}
              </p>
              {person.emails && (
                <a
                  className="link block break-all"
                  href={"mailto:" + person.emails}
                >
                  {person.emails}
                </a>
              )}
              {person.contact_numbers && (
                <a
                  className="link block"
                  href={"tel:" + person.contact_numbers}
                >
                  {person.contact_numbers}
                </a>
              )}
            </>
          ) : (
            <p className="muted">No visible contact</p>
          )}
          {meta.edit && !!meta.options.persons?.length && (
            <button
              className="link block"
              onClick={() => open("leads", lead, "person_id")}
            >
              {person ? "Change contact" : "Link contact"}
            </button>
          )}
        </section>
      )}
    </aside>
  );
}
