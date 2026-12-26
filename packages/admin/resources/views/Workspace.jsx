import { useState, useEffect } from "react";
import {
  LayoutDashboard,
  ChartNoAxesCombined,
  Menu,
  X,
  LogOut,
  Users,
  UserRound,
  Building2,
  Boxes,
  Package,
  FileText,
  CalendarDays,
  Send,
  Inbox,
  Settings,
  Target,
  ChevronRight,
  ArrowUpRight,
  Check,
  SlidersHorizontal,
  Tags,
  Workflow,
  Warehouse,
  Shield,
  Columns3,
  Plus,
  Download,
} from "lucide-react";
import { api, money, date, download } from "./api";
import { LeadView } from "@packages/lead/resources/views/LeadView";
import { Records } from "./Records";

const groups = [
  [
    "Workspace",
    "dashboard",
    "leads",
    "persons",
    "organizations",
    "activities",
    "quotes",
    "reports",
  ],
  [
    "Catalog",
    "products",
    "warehouses",
    "warehouse_locations",
    "product_inventories",
  ],
  [
    "Outreach",
    "emails",
    "email_templates",
    "marketing_events",
    "marketing_campaigns",
    "web_forms",
    "workflows",
    "webhooks",
  ],
  [
    "Sales setup",
    "lead_pipelines",
    "lead_pipeline_stages",
    "lead_sources",
    "lead_types",
    "attributes",
    "tags",
  ],
  ["Administration", "users", "groups", "roles", "core_config"],
];
const icons = {
  dashboard: LayoutDashboard,
  leads: Target,
  persons: Users,
  activities: CalendarDays,
  quotes: FileText,
  organizations: Building2,
  products: Package,
  warehouses: Warehouse,
  product_inventories: Boxes,
  emails: Inbox,
  marketing_campaigns: Send,
  users: UserRound,
  groups: Users,
  roles: Shield,
  reports: ChartNoAxesCombined,
  tags: Tags,
  workflows: Workflow,
  attributes: SlidersHorizontal,
  lead_pipelines: Columns3,
};

export function Workspace({ name, token, title }) {
  const [info, set] = useState(null),
    [error, fail] = useState(""),
    [open, toggle] = useState(false);
  useEffect(() => {
    api("menu")
      .then(set)
      .catch((e) => fail(e.message));
  }, []);
  const items = Object.fromEntries(
    (info?.resources || []).map((r) => [r.Key, r]),
  );
  if (info?.dashboard) {
    items.dashboard = { Path: "dashboard", Title: "Dashboard" };
    items.reports = { Path: "reports", Title: "Reports" };
  }
  const leadId = location.pathname.match(/^\/admin\/leads\/view\/(\d+)$/)?.[1];
  const path = leadId ? "leads" : location.pathname.slice(7);
  const resource = info?.resources.find((r) => r.Path === path);
  useEffect(() => {
    document
      .querySelector("nav [aria-current]")
      ?.scrollIntoView({ block: "nearest" });
  }, [info]);
  return (
    <div className="min-h-dvh bg-[#f5f7fa] text-slate-900">
      {open && (
        <button
          className="fixed inset-0 z-30 bg-slate-950/40 lg:hidden"
          onClick={() => toggle(false)}
          aria-label="Close menu"
        />
      )}
      <aside
        className={
          "fixed inset-y-0 left-0 z-40 flex w-60 flex-col bg-[#122139] text-slate-300 lg:flex " +
          (open ? "flex" : "hidden")
        }
      >
        <div className="flex h-17 shrink-0 items-center gap-3 border-b border-white/10 px-5 text-lg font-semibold tracking-tight text-white">
          <span className="grid size-8 place-items-center rounded-lg bg-sky-600 font-extrabold">
            M
          </span>
          mahi-go-crm
          <button className="ml-auto lg:hidden" onClick={() => toggle(false)}>
            <X />
          </button>
        </div>
        <nav className="flex-1 overflow-auto px-3 pb-6">
          {groups.map(
            ([group, ...keys]) =>
              keys.some((k) => items[k]) && (
                <div key={group}>
                  <h2 className="mb-2 mt-6 px-3 text-[10px] font-bold uppercase tracking-[.16em] text-slate-400">
                    {group}
                  </h2>
                  {keys.map((k) => {
                    const r = items[k];
                    if (!r) return null;
                    const Icon = icons[k] || Settings;
                    return (
                      <a
                        key={k}
                        aria-current={r.Path === path ? "page" : undefined}
                        className="my-0.5 flex items-center gap-3 rounded-lg px-3 py-2 text-sm hover:bg-white/10 aria-[current]:bg-sky-700 aria-[current]:text-white"
                        href={"/admin/" + r.Path}
                      >
                        <Icon size={17} />
                        {r.Title}
                      </a>
                    );
                  })}
                </div>
              ),
          )}
        </nav>
        <form
          className="border-t border-white/10 p-3"
          action="/admin/logout"
          method="post"
        >
          <input type="hidden" name="_token" value={token} />
          <input type="hidden" name="_method" value="DELETE" />
          <button className="flex w-full items-center gap-3 rounded-lg p-3 text-sm hover:bg-white/10">
            <LogOut size={17} />
            Sign Out
          </button>
        </form>
      </aside>
      <div className="lg:pl-60">
        <header className="flex h-17 items-center gap-3 border-b border-slate-200 bg-white px-4 text-sm sm:px-8">
          <button
            className="lg:hidden"
            aria-label="Open menu"
            onClick={() => toggle(true)}
          >
            <Menu />
          </button>
          <span className="hidden text-slate-500 sm:inline">Workspace</span>
          <ChevronRight size={14} className="hidden text-slate-400 sm:block" />
          <b>{title}</b>
          <a
            className="ml-auto flex items-center gap-2 font-medium"
            href="/admin/account"
            title="My profile"
          >
            <span className="grid size-9 place-items-center rounded-full bg-sky-100 font-semibold text-sky-800">
              {name.slice(0, 1).toUpperCase()}
            </span>
            <span className="hidden sm:block">{name}</span>
          </a>
        </header>
        <main className="mx-auto max-w-[1700px] space-y-5 p-4 sm:p-8">
          {error && <p role="alert">{error}</p>}
          {info &&
            (leadId ? (
              <LeadView id={+leadId} items={items} info={info} />
            ) : resource ? (
              <Records resource={resource} info={info} />
            ) : path === "account" ? (
              <Profile />
            ) : (
              <Dashboard report={path === "reports"} items={items} />
            ))}
        </main>
      </div>
    </div>
  );
}

function Profile() {
  const [v, set] = useState({}),
    [msg, say] = useState("");
  useEffect(() => {
    api("profile")
      .then(set)
      .catch((e) => say(e.message));
  }, []);
  async function save(e) {
    e.preventDefault();
    try {
      await api("profile", { values: v });
      location.assign(v.password ? "/admin/login" : "/admin/account");
    } catch (e) {
      say(e.message);
    }
  }
  return (
    <form className="panel max-w-lg space-y-4" onSubmit={save}>
      <h1>My profile</h1>
      {["name", "email", "password", "current"].map((k) => (
        <label key={k} className="block">
          {
            {
              name: "Name",
              email: "Email",
              password: "New password (optional)",
              current: "Current password",
            }[k]
          }
          <input
            className="field"
            value={v[k] || ""}
            onChange={(e) => set({ ...v, [k]: e.target.value })}
            required={k !== "password"}
            type={k === "name" ? "text" : k === "email" ? "email" : "password"}
            autoComplete={
              k === "password"
                ? "new-password"
                : k === "current"
                  ? "current-password"
                  : k
            }
          />
        </label>
      ))}
      <p role="alert">{msg}</p>
      <button className="primary">Save profile</button>
    </form>
  );
}

function Dashboard({ report, items }) {
  const [d, set] = useState(null),
    [msg, say] = useState("");
  const load = () =>
    api("dashboard")
      .then(set)
      .catch((e) => say(e.message));
  useEffect(() => {
    load();
  }, []);
  if (!d) return <p>{msg || "Loading…"}</p>;
  const cards = [
    [
      "Open pipeline",
      money(d.leads?.pipeline),
      d.leads?.open_count + " open leads",
      "leads",
      Target,
    ],
    [
      "Won revenue",
      money(d.leads?.won),
      d.leads?.wins + " won leads",
      "leads",
      ChartNoAxesCombined,
    ],
    ["Contacts", d.persons?.total, "People", "persons", Users],
    [
      "To do",
      d.activities?.pending,
      "Open activities",
      "activities",
      CalendarDays,
    ],
    [
      "Quotes",
      d.quotes?.total,
      money(d.quotes?.amount) + " total",
      "quotes",
      FileText,
    ],
    ["Products", d.products?.total, "In catalog", "products", Package],
  ].filter((c) => items[c[3]]);
  const max = Math.max(1, ...(d.stages || []).map((s) => +s.total));
  const add = async (id) => {
    try {
      await api("move", { resource: "activities", id: +id, value: "1" });
      load();
    } catch (e) {
      say(e.message);
    }
  };
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1>{report ? "Sales reports" : "Sales overview"}</h1>
          <p className="mt-1 text-sm text-slate-500">
            {date(new Date())} · All time
          </p>
        </div>
        {report && d.trend ? (
          <button
            className="secondary"
            onClick={() =>
              download(
                "sales",
                [
                  "Month,Leads,Value",
                  ...d.trend.map((t) => [t.month, t.total, t.amount].join(",")),
                ].join("\n"),
              )
            }
          >
            <Download />
            Export report
          </button>
        ) : (
          items.leads && (
            <a className="primary gap-2" href="/admin/leads">
              <ArrowUpRight size={18} />
              View pipeline
            </a>
          )
        )}
      </div>
      {msg && <p role="alert">{msg}</p>}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {cards.map(([label, value, note, key, Icon]) => (
          <a
            key={label}
            className="panel hover:border-sky-400"
            href={"/admin/" + items[key].Path}
          >
            <div className="flex items-center justify-between text-sm font-medium text-slate-600">
              {label}
              <span className="rounded-lg bg-sky-50 p-2 text-sky-700">
                <Icon size={18} />
              </span>
            </div>
            <p className="mt-1 truncate text-3xl font-semibold tracking-tight tabular-nums">
              {value}
            </p>
            <p className="mt-2 text-xs text-slate-500">{note}</p>
          </a>
        ))}
      </div>
      <div className="grid gap-5 xl:grid-cols-2">
        {d.stages && (
          <section className="panel">
            <h2>Pipeline by stage</h2>
            {d.stages.map((s, i) => (
              <div key={i} className="mt-4">
                <div className="mb-1.5 flex justify-between gap-2 text-sm">
                  <span>
                    {s.pipeline} · {s.name}
                  </span>
                  <span className="text-slate-600">
                    {s.total} · {money(s.amount)}
                  </span>
                </div>
                <progress
                  max={max}
                  value={s.total}
                  className="block h-2 w-full overflow-hidden rounded-full"
                />
              </div>
            ))}
          </section>
        )}
        {d.tasks && (
          <section className="panel">
            <h2>Upcoming activities</h2>
            {!d.tasks.length && (
              <Empty
                label="No open activities"
                href="/admin/activities?new=1"
                action="Add activity"
              />
            )}
            {d.tasks.map((t) => (
              <div className="line" key={t.id}>
                <button
                  className="icon"
                  onClick={() => add(t.id)}
                  aria-label={"Complete " + t.title}
                >
                  <Check />
                </button>
                <a href={"/admin/activities?id=" + t.id} className="flex-1">
                  {t.title}
                  <p className="muted">{t.type}</p>
                </a>
                <span>{date(t.schedule_from)}</span>
              </div>
            ))}
          </section>
        )}
        {d.recent && (
          <section className="panel">
            <h2>Recent leads</h2>
            {!d.recent.length && (
              <Empty
                label="No leads yet"
                href="/admin/leads?new=1"
                action="Add lead"
              />
            )}
            {d.recent.map((l) => (
              <a className="line" href={"/admin/leads/view/" + l.id} key={l.id}>
                <span className="flex-1 truncate">{l.title}</span>
                <b>{money(l.lead_value)}</b>
              </a>
            ))}
          </section>
        )}
        {d.trend && (
          <section className="panel">
            <h2>Leads by month</h2>
            {!d.trend.length && (
              <p className="muted mt-6">
                Monthly totals appear when you create leads.
              </p>
            )}
            {d.trend.map((l) => (
              <div className="line" key={l.month}>
                <span className="flex-1">{l.month}</span>
                <span>{l.total} leads</span>
                <b>{money(l.amount)}</b>
              </div>
            ))}
          </section>
        )}
      </div>
    </>
  );
}
function Empty({ label, href, action }) {
  return (
    <div className="grid min-h-40 place-content-center justify-items-center gap-3">
      <span className="muted">{label}</span>
      <a className="link flex items-center gap-1" href={href}>
        <Plus size={15} />
        {action}
      </a>
    </div>
  );
}
