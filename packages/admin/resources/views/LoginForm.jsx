import { useState } from "react";

function PasswordField() {
  const [visible, setVisible] = useState(false);
  return (
    <div>
      <label className="block text-sm font-medium" htmlFor="password">
        Password{" "}
        <span aria-hidden="true" className="text-red-600">
          *
        </span>
      </label>
      <div className="relative">
        <input
          className="field pr-12"
          type={visible ? "text" : "password"}
          name="password"
          id="password"
          placeholder="Password"
          autoComplete="current-password"
          required
          minLength={6}
        />
        <button
          type="button"
          aria-controls="password"
          aria-label={visible ? "Hide password" : "Show password"}
          onClick={() => setVisible((value) => !value)}
          className="absolute inset-y-0 right-0 grid size-11 place-items-center text-slate-500 hover:text-sky-700"
        >
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.7"
            aria-hidden="true"
          >
            <path d="M2 12Q12 -3 22 12Q12 27 2 12Z" />
            <circle cx="12" cy="12" r="3" />
            {visible && <path d="M3 3L21 21" />}
          </svg>
        </button>
      </div>
    </div>
  );
}

export function LoginForm({ email, error, token }) {
  return (
    <form action="/admin/login" method="post">
      <input type="hidden" name="_token" value={token} />
      <div className="space-y-5 p-6">
        {error && (
          <p
            role="alert"
            className="rounded-lg bg-red-50 p-3 text-sm text-red-800"
          >
            {error}
          </p>
        )}
        <label className="block text-sm font-medium" htmlFor="email">
          Email Address{" "}
          <span aria-hidden="true" className="text-red-600">
            *
          </span>
          <input
            className="field"
            id="email"
            type="email"
            name="email"
            placeholder="Email Address"
            defaultValue={email}
            autoComplete="username"
            required
            maxLength={255}
          />
        </label>
        <PasswordField />
        <label className="flex items-center gap-2 text-sm text-slate-700">
          <input
            type="checkbox"
            name="remember"
            value="1"
            className="size-4 accent-sky-700"
          />
          Remember me
        </label>
      </div>
      <div className="flex items-center justify-between gap-3 border-t border-slate-200 px-6 py-4">
        <a className="link" href="/admin/forget-password">
          Forgot password?
        </a>
        <button className="primary">Sign In</button>
      </div>
    </form>
  );
}
