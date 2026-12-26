import { useState } from "react";
import { Clock3, Mail, CheckCircle2, History } from "lucide-react";
const types = {
  planned: "Planned",
  note: "Notes",
  call: "Calls",
  task: "Tasks",
  meeting: "Meetings",
  lunch: "Lunch",
  file: "Files",
  email: "Email",
  system: "History",
};
export function Timeline({ view, open, act }) {
  const initial = new URLSearchParams(location.search).get("tab");
  const [filter, set] = useState(
    Object.hasOwn(types, initial) ? initial : "all",
  );
  function select(value) {
    const url = new URL(location.href);
    url.searchParams.set("tab", value);
    history.replaceState(null, "", url);
    set(value);
  }
  const { activities = [], emails = [], rights, lead } = view;
  const events = [
    ...activities,
    ...emails.map((e) => ({
      ...e,
      type: "email",
      title: e.subject,
      comment: e.reply,
    })),
    ...view.history,
  ];
  events.sort((a, b) => b.created_at.localeCompare(a.created_at));
  const shown = events.filter((e) => {
    if (filter === "all") return true;
    if (filter === "planned") return e.is_done === "0";
    return e.type === filter;
  });
  return (
    <>
      <div className="flex items-center justify-between gap-3">
        <h2>Timeline</h2>
        <select
          className="control"
          aria-label="Filter activity"
          value={filter}
          onChange={(e) => select(e.target.value)}
        >
          <option value="all">All activity</option>
          {Object.entries(types).map(([k, label]) => (
            <option key={k} value={k}>
              {label}
            </option>
          ))}
        </select>
      </div>
      {!shown.length && (
        <p className="muted py-8 text-center">No matching activity</p>
      )}
      {shown.map((event, i) => {
        const system = event.type === "system";
        const mail = event.type === "email";
        const Icon = system
          ? History
          : mail
            ? Mail
            : event.is_done === "1"
              ? CheckCircle2
              : Clock3;
        const resource = mail ? "emails" : "activities";
        return (
          <article className="line items-start" key={i}>
            <span className="rounded-full bg-sky-50 p-2 text-sky-700">
              <Icon size={17} />
            </span>
            <div className="min-w-0 flex-1 space-y-1 break-words">
              <p className="muted capitalize">
                {event.type} · {event.created_at.replace("T", " ").slice(0, 16)}{" "}
                {event.actor} {event.source}
              </p>
              <p className="font-semibold">{event.title}</p>
              {event.comment && (
                <p className="line-clamp-4 whitespace-pre-wrap">
                  {event.comment}
                </p>
              )}
              {event.schedule_from && (
                <p>
                  {event.schedule_from.replace("T", " ")} {event.location}
                </p>
              )}
              {event.participants_text && (
                <p>Participants · {event.participants_text}</p>
              )}
              {!system && (
                <div className="flex flex-wrap gap-3 pt-1">
                  <button
                    className="link"
                    onClick={() => open(resource, event)}
                  >
                    Open
                  </button>
                  {mail && event.source === "draft" && (
                    <button
                      className="link"
                      onClick={() => act("queue", "emails", event.id)}
                    >
                      Queue mail
                    </button>
                  )}
                  {mail && (
                    <button
                      className="link"
                      onClick={() =>
                        act("unlinkMail", "leads", lead.id, event.id)
                      }
                    >
                      Unlink
                    </button>
                  )}
                  {!mail && rights.activities.edit && (
                    <button
                      className="link"
                      onClick={() =>
                        act(
                          "move",
                          "activities",
                          event.id,
                          event.is_done === "1" ? "0" : "1",
                        )
                      }
                    >
                      {event.is_done === "1" ? "Reopen" : "Mark as done"}
                    </button>
                  )}
                  {!mail && rights.activities.delete && (
                    <button
                      className="link"
                      onClick={() => act("delete", "activities", event.id)}
                    >
                      Delete
                    </button>
                  )}
                </div>
              )}
            </div>
          </article>
        );
      })}
    </>
  );
}
