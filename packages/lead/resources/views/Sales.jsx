import { money, parse, api } from "@admin/api";
import { useState } from "react";
export function Products({ view, meta, open }) {
  const lines = parse(view.lead.items);
  return (
    <>
      <div className="flex items-center justify-between">
        <h2>Products</h2>
        {meta.edit && (
          <button
            className="secondary"
            onClick={() => open("leads", view.lead, "items")}
          >
            {lines.length ? "Edit products" : "Add product"}
          </button>
        )}
      </div>
      {!lines.length && <p className="muted py-6">No products linked</p>}
      {lines.map((item, i) => (
        <div className="line justify-between" key={i}>
          <div>
            <b>
              {
                meta.options.products.find((p) => p.id === item.product_id)
                  ?.label
              }
            </b>
            <p className="muted">
              {item.quantity} × {money(item.price)}
            </p>
          </div>
          {money(item.quantity * item.price)}
        </div>
      ))}
      <p className="text-right font-semibold">
        Total {money(lines.reduce((n, x) => n + x.quantity * x.price, 0))}
      </p>
    </>
  );
}
export function Quotes({ view, meta, open, act, run }) {
  const { lead, quotes, rights, person } = view;
  const [options, setOptions] = useState(null);
  const linkable = meta.edit && rights.quotes.edit;
  async function listQuotes() {
    const data = await api("quoteOptions", { resource: "quotes" });
    setOptions(
      data.rows.filter((q) => !quotes.some((linked) => linked.id === q.id)),
    );
  }
  async function download(id) {
    const pdf = await api("quotePDF", {
      resource: "leads",
      id: +lead.id,
      value: id,
    });
    const a = document.createElement("a");
    a.href = "data:application/pdf;base64," + pdf.Content;
    a.download = pdf.Name;
    a.click();
  }
  function mail(q) {
    const body = [
      q.subject,
      "Subtotal " + money(q.sub_total),
      "Tax " + money(q.tax_amount),
      "Discount " + money(q.discount_amount),
      "Adjustment " + money(q.adjustment_amount),
      "Total " + money(q.grand_total),
      "Valid until " + (q.expired_at || "—"),
    ].join("\n");
    open("emails", {
      lead_id: lead.id,
      quote_id: q.id,
      person_id: person?.id || "",
      recipient: person?.emails || "",
      subject: q.subject,
      reply: body,
    });
  }
  return (
    <>
      <div className="flex justify-between">
        <h2>Quotes</h2>
        {rights.quotes.create && (
          <button
            className="secondary"
            onClick={() =>
              open("quotes", {
                lead: lead.id,
                person_id: person?.id || "",
                items: JSON.stringify(
                  parse(lead.items).map((i) => ({ ...i, tax_percent: "0" })),
                ),
              })
            }
          >
            Add quote
          </button>
        )}
      </div>
      {linkable && (
        <button className="link" onClick={() => run(listQuotes)}>
          Link existing quote
        </button>
      )}
      {options && (
        <select
          className="control"
          aria-label="Choose quote"
          defaultValue=""
          onChange={(e) => {
            if (e.target.value) {
              act("linkQuote", "leads", lead.id, e.target.value);
              setOptions(null);
            }
          }}
        >
          <option value="">
            {options.length ? "Choose quote" : "No available quotes"}
          </option>
          {options.map((q) => (
            <option key={q.id} value={q.id}>
              #{q.id} · {q.subject}
            </option>
          ))}
        </select>
      )}
      {!quotes.length && <p className="muted py-6">No quotes linked</p>}
      {quotes.map((q) => (
        <article
          className="space-y-3 border-b border-slate-100 py-4 text-sm"
          key={q.id}
        >
          <h2>
            #{q.id} · {q.subject}
          </h2>
          <p className="muted">
            Valid until {q.expired_at?.slice(0, 10) || "—"}
          </p>
          <div className="flex flex-wrap gap-4">
            <span>Subtotal {money(q.sub_total)}</span>
            <span>Tax {money(q.tax_amount)}</span>
            <span>Discount {money(q.discount_amount)}</span>
            <span>Adjustment {money(q.adjustment_amount)}</span>
            <b>Total {money(q.grand_total)}</b>
          </div>
          <div className="flex flex-wrap gap-4">
            <button className="link" onClick={() => open("quotes", q)}>
              Open
            </button>
            <button className="link" onClick={() => run(() => download(q.id))}>
              Download PDF
            </button>
            {rights.emails?.create && (
              <button className="link" onClick={() => mail(q)}>
                Email PDF
              </button>
            )}
            {linkable && (
              <button
                className="link"
                onClick={() => act("unlinkQuote", "leads", lead.id, q.id)}
              >
                Unlink
              </button>
            )}
          </div>
        </article>
      ))}
    </>
  );
}
