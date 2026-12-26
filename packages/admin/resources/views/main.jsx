import { createRoot } from "react-dom/client";
import { LoginForm } from "./LoginForm";
import "./login.css";

import { Workspace } from "./Workspace";

function Recovery() {
  return (
    <div className="space-y-4 p-6">
      <p>
        Contact your CRM administrator to recover your account. Email resets are
        not available yet.
      </p>
      <a className="link" href="/admin/login">
        Back to sign in
      </a>
    </div>
  );
}

function AdminPage({ page, title, ...props }) {
  if (page === "signed-in") return <Workspace title={title} {...props} />;
  return (
    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-lg shadow-slate-200/60">
      <h1 className="border-b border-slate-200 px-6 py-5 text-xl font-bold">
        {title}
      </h1>
      {page === "login" && <LoginForm {...props} />}
      {page === "recovery" && <Recovery />}
    </section>
  );
}

const root = document.getElementById("admin");
createRoot(root).render(<AdminPage {...root.dataset} />);
