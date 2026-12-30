import { words, type Lang } from "@/lib/format";

export type Kind = "income" | "expense";
export type Color = "biru" | "ungu" | "cokelat" | "zaitun";
export type User = { id: string; name: string; email: string; phone: string; is_admin: boolean; active: boolean; language: Lang; alerts: boolean; created_at: string };
export type Workspace = { id: string; name: string; kind: "personal" | "merchant"; timezone: string; daily_doc_limit: number; color: Color; today?: string; members?: string[] };
export type Me = { user: User; workspaces: Workspace[]; categories: Record<Kind, string[]> };
export type Group = { name: string; kind: Kind; qty?: number; amount: number; count: number };
export type Report = {
  from: string; to: string; net: number; waiting: number;
  income: { amount: number; count: number }; expense: { amount: number; count: number };
  days: { day: string; income: number; expense: number }[]; categories: Group[]; items: Group[];
};
export type Transaction = {
  id: string; kind: Kind; amount: number; category: string; description: string; date: string; source: string; document_id?: string; created_at: string;
};
export type Item = { name: string; qty: number | null; price: number | null };
export type Doc = {
  id: string; code: string; status: "queued" | "processing" | "waiting" | "recorded" | "discarded" | "failed"; source: string; caption: string;
  provider: string; merchant: string; reference: string; sender: string; receiver: string; amount: number | null; fee: number | null; total: number | null;
  date: string; items: Item[]; review_reasons: string[]; duplicate_of?: string; error?: string; created_at: string;
  suggested: Record<Kind, { amount: number; description: string; date: string }>;
};
export type Contact = { id: string; channel: string; handle: string; user_id: string; workspace_id: string; label: string; active: boolean; last_seen_at: string | null };
export type Unknown = { channel: string; external_id: string; handle: string; name: string; messages: number; last_seen_at: string };
export type Channel = { name: string; configured: boolean; connected: boolean; detail: string; webhook?: string; want_webhook?: string };
export type Goal = {
  id: string; name: string; target: number; saved: number; started_on: string; deadline: string;
  status: "reached" | "open" | "on_track" | "behind" | "overdue"; percent: number; expected: number; behind: number; days_left: number; per_month: number;
};
export type GoalEntry = { id: string; amount: number; source: string; created_at: string };
export type Page<T> = { items: T[]; next: string };

export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message); }
}

export async function api<T = void>(method: string, path: string, body?: unknown): Promise<T> {
  const form = body instanceof FormData;
  const lang: Lang = document.documentElement.lang === "en" ? "en" : "id";
  const say = words(lang).t;
  let res: Response;
  try {
    res = await fetch(`/api/v1${path}`, {
      method, body: form ? body : body === undefined ? undefined : JSON.stringify(body),
      headers: { "X-Language": lang, ...(form || body === undefined ? {} : { "Content-Type": "application/json" }) },
    });
  } catch {
    throw new ApiError(0, say("Tidak ada koneksi. Periksa internet lalu coba lagi."));
  }
  if (!res.ok) {
    const problem = await res.json().catch(() => null);
    const text: string = problem?.error?.message ?? "";
    const message = res.status >= 500 && res.status !== 502 || !text ? say("Ada gangguan di server. Coba lagi sebentar lagi.")
      : text === "too many requests" ? say("Terlalu banyak permintaan. Tunggu sebentar.") : say(text);
    throw new ApiError(res.status, message[0].toUpperCase() + message.slice(1));
  }
  return (res.status === 204 ? undefined : await res.json()) as T;
}

export const get = <T,>(path: string) => api<T>("GET", path);
