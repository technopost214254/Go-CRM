export async function api(action, options = {}) {
  const res = await fetch("/admin/crm", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-CSRF-Token": document.getElementById("admin").dataset.token,
    },
    body: JSON.stringify({ action, ...options }),
  });
  if (res.redirected) {
    location.assign("/admin/login");
    throw Error("Session expired");
  }
  if (!res.headers.get("content-type")?.includes("application/json"))
    throw Error("Refresh this page and try again.");
  const data = await res.json();
  if (!res.ok) throw Error(data.error);
  return data;
}
export const money = (x) =>
  Number(x || 0).toLocaleString("en-US", {
    maximumFractionDigits: 4,
    minimumFractionDigits: 2,
  });
export const date = (x) =>
  x
    ? new Date(x).toLocaleDateString("en-US", {
        month: "short",
        day: "numeric",
        year: "numeric",
      })
    : "—";
export const names = {
  end_point: "Webhook alias",
  emails: "Email",
  contact_numbers: "Phone",
  lead_pipeline_stage_id: "Stage",
  lead_source_id: "Source",
  lead_type_id: "Lead type",
  is_done: "Completed",
  sku: "SKU",
  is_required: "Required",
  rotten_days: "Inactive after (days)",
  expired_at: "Valid until",
  in_stock: "Stock",
  mail_to: "Recipient",
  reply: "Message",
  contains: "Title contains",
  task: "Create follow-up task",
  lead: "Lead",
  person: "Person",
  discount_percent: "Discount (%)",
  adjustment_amount: "Adjustment",
  create_lead: "Create a lead",
  view_permission: "Record visibility",
  status: "Active",
};
export const label = (k) =>
  names[k] ||
  k
    .replace(/_id$/, "")
    .replaceAll("_", " ")
    .replace(/^./, (s) => s.toUpperCase());
export const title = (f) => f.Label || label(f.Name);
export const parse = (x, fallback = []) => {
  try {
    return JSON.parse(x) || fallback;
  } catch {
    return fallback;
  }
};
export function download(name, text) {
  const url = URL.createObjectURL(new Blob([text], { type: "text/csv" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name + ".csv";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 500);
}
