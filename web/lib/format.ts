import { categories, english } from "@/lib/texts";

export type Lang = "id" | "en";
export type Range = { from: string; to: string };

// Rupiah looks the same in both languages: Rp1.250.000, as on every slip.
export const rupiah = (n: number) => (n < 0 ? "−Rp" : "Rp") + Math.abs(n).toLocaleString("id-ID");
export const number = (n: number) => n.toLocaleString("id-ID");

const utc = (d: string) => new Date(d + "T00:00:00Z");
const iso = (d: Date) => d.toISOString().slice(0, 10);
export const addDays = (d: string, n: number) => { const x = utc(d); x.setUTCDate(x.getUTCDate() + n); return iso(x); };

/** Texts, dates and names in one language. */
export function words(lang: Lang) {
  const locale = lang === "en" ? "en-GB" : "id-ID";
  const t = (text: string, ...values: (string | number)[]) =>
    ((lang === "en" && english[text]) || text).replace(/\{(\d)\}/g, (_, i) => String(values[Number(i)] ?? ""));
  const tanggal = (d: string, opts: Intl.DateTimeFormatOptions = { day: "numeric", month: "short", year: "numeric" }) =>
    d ? utc(d).toLocaleDateString(locale, { timeZone: "UTC", ...opts }) : "";
  return {
    lang, t, tanggal,
    waktu: (time: string) => new Date(time).toLocaleString(locale, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }),
    rentang: (r: Range) => r.from === r.to ? tanggal(r.from, { weekday: "long", day: "numeric", month: "long", year: "numeric" })
      : r.from.slice(0, 7) === r.to.slice(0, 7) ? `${Number(r.from.slice(8))}–${tanggal(r.to, { day: "numeric", month: "long", year: "numeric" })}` : `${tanggal(r.from)} – ${tanggal(r.to)}`,
    /** 1500000 -> "1,5 jt" or "1.5M", for chart axes. */
    short: (n: number) => {
      const a = Math.abs(n), f = (v: number, id: string, en: string) => v.toLocaleString(locale, { maximumFractionDigits: 1 }) + (lang === "en" ? en : id);
      return a >= 1e9 ? f(a / 1e9, " M", "B") : a >= 1e6 ? f(a / 1e6, " jt", "M") : a >= 1e3 ? f(a / 1e3, " rb", "K") : String(a);
    },
    kategori: (name: string) => (lang === "en" && categories[name]) || name,
    kind: { income: t("Pemasukan"), expense: t("Pengeluaran") },
  };
}

export function presets(today: string): { id: string; label: string; range: Range }[] {
  const d = utc(today), y = d.getUTCFullYear(), m = d.getUTCMonth();
  const month = (k: number): Range => ({ from: iso(new Date(Date.UTC(y, m + k, 1))), to: iso(new Date(Date.UTC(y, m + k + 1, 0))) });
  const monday = addDays(today, -((d.getUTCDay() + 6) % 7));
  return [
    { id: "hari", label: "Hari ini", range: { from: today, to: today } },
    { id: "minggu", label: "Minggu ini", range: { from: monday, to: addDays(monday, 6) } },
    { id: "bulan", label: "Bulan ini", range: month(0) },
    { id: "lalu", label: "Bulan lalu", range: month(-1) },
    { id: "tahun", label: "Tahun ini", range: { from: `${y}-01-01`, to: `${y}-12-31` } },
  ];
}
export const sourceName: Record<string, string> = { web: "Web", whatsapp: "WhatsApp", telegram: "Telegram", discord: "Discord" };
export const reasonText = (r: string) => ({
  amount_missing: "Jumlah tidak terbaca", amounts_do_not_add_up: "Jumlah + admin tidak sama dengan total",
  reference_date_mismatch: "Tanggal di nomor referensi beda dengan tanggal slip",
} as Record<string, string>)[r] ?? (r.endsWith("_incomplete") ? "Ada bagian yang mungkin tidak terbaca" : "");
export const colors = { biru: "Biru, seperti Rp50.000", ungu: "Ungu, seperti Rp10.000", cokelat: "Cokelat, seperti Rp5.000", zaitun: "Zaitun, seperti Rp1.000" } as const;
