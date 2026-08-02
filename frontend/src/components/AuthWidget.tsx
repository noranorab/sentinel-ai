"use client";

import { useState, type SubmitEvent } from "react";
import { useRouter } from "next/navigation";

type User = { email: string } | null;

export function AuthWidget({ user }: { user: User }) {
  const router = useRouter();
  const [mode, setMode] = useState<"login" | "signup" | null>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleLogout() {
    await fetch("/api/auth/logout", { method: "POST" });
    router.refresh();
  }

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const res = await fetch(`/api/auth/${mode}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });

      if (!res.ok) {
        const text = await res.text();
        throw new Error(text || "Something went wrong");
      }

      setMode(null);
      setEmail("");
      setPassword("");
      router.refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setLoading(false);
    }
  }

  if (user) {
    return (
      <div className="flex items-center gap-3 text-sm">
        <span className="text-zinc-600 dark:text-zinc-400">{user.email}</span>
        <button
          type="button"
          onClick={handleLogout}
          className="text-zinc-500 underline hover:text-zinc-800 dark:hover:text-zinc-200"
        >
          Log out
        </button>
      </div>
    );
  }

  if (mode) {
    return (
      <form onSubmit={handleSubmit} className="flex flex-col items-end gap-2 text-sm">
        <div className="flex gap-2">
          <input
            type="email"
            required
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className="w-40 rounded border border-zinc-300 bg-white px-2 py-1 text-black dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-50"
          />
          <input
            type="password"
            required
            minLength={8}
            placeholder="Password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="w-32 rounded border border-zinc-300 bg-white px-2 py-1 text-black dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-50"
          />
          <button
            type="submit"
            disabled={loading}
            className="rounded bg-black px-3 py-1 text-white disabled:opacity-50 dark:bg-white dark:text-black"
          >
            {mode === "login" ? "Log in" : "Sign up"}
          </button>
          <button
            type="button"
            onClick={() => setMode(null)}
            className="text-zinc-500 dark:text-zinc-400"
          >
            Cancel
          </button>
        </div>
        {error && <p className="text-red-600 dark:text-red-400">{error}</p>}
        <button
          type="button"
          onClick={() => setMode(mode === "login" ? "signup" : "login")}
          className="text-xs text-zinc-500 underline dark:text-zinc-400"
        >
          {mode === "login"
            ? "Need an account? Sign up"
            : "Already have an account? Log in"}
        </button>
      </form>
    );
  }

  return (
    <div className="flex items-center gap-3 text-sm">
      <button
        type="button"
        onClick={() => setMode("login")}
        className="text-zinc-600 underline dark:text-zinc-400"
      >
        Log in
      </button>
      <button
        type="button"
        onClick={() => setMode("signup")}
        className="text-zinc-600 underline dark:text-zinc-400"
      >
        Sign up
      </button>
    </div>
  );
}
