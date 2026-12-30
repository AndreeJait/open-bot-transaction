"use client";
import { useDeferredValue, useEffect, useRef, useState } from "react";
import useSWRInfinite from "swr/infinite";
import type { Page, Transaction } from "@/lib/api";
import { addDays, presets, rupiah, sourceName } from "@/lib/format";
import { EntryDialog } from "@/components/entry";
import { useWords } from "@/components/lang";
import { Period } from "@/components/period";
import { Note, useSession } from "@/components/ui";

export default function Transactions() {
  const { ws, today, version } = useSession();
  const { t, tanggal, kategori, kind: kindName } = useWords();
  const [range, setRange] = useState(() => presets(today)[2].range);
  const [kind, setKind] = useState("");
  const [q, setQ] = useState("");
  const search = useDeferredValue(q);
  const [editing, setEditing] = useState<Transaction | null>(null);
  const query = new URLSearchParams({ from: range.from, to: range.to, kind, q: search }).toString();
  const base = `/workspaces/${ws.id}/transactions`;
  const { data, error, size, setSize, mutate, isValidating } = useSWRInfinite<Page<Transaction>>(
    (i, prev) => prev && !prev.next ? null : `${base}?${query}${i ? `&cursor=${encodeURIComponent(prev!.next)}` : ""}`);
  const seen = useRef(version);
  useEffect(() => { if (seen.current !== version) { seen.current = version; void mutate(); } }, [version, mutate]);
  const rows = data?.flatMap(p => p.items) ?? [];
  const days = [...new Set(rows.map(x => x.date))];
  const more = !!data?.[data.length - 1]?.next;
  const dayName = (d: string) => d === today ? t("Hari ini") : d === addDays(today, -1) ? t("Kemarin") : tanggal(d, { weekday: "long", day: "numeric", month: "long" });
  return (
    <>
      <div className="row between"><h1>{t("Transaksi")}</h1><a className="btn" href={`/api/v1${base}.csv?${query}`} download>{t("Unduh CSV")}</a></div>
      <Period today={today} value={range} onChange={setRange} />
      <div className="row" style={{ flexWrap: "nowrap" }}>
        <input type="search" aria-label={t("Cari keterangan")} placeholder={t("Cari keterangan")} value={q} onChange={e => setQ(e.target.value)} style={{ maxWidth: "22rem" }} />
        <select aria-label={t("Jenis")} value={kind} onChange={e => setKind(e.target.value)} style={{ width: "auto" }}><option value="">{t("Semua")}</option><option value="income">{t("Masuk")}</option><option value="expense">{t("Keluar")}</option></select>
      </div>
      {error && <Note tone="bad">{error.message}</Note>}
      {data && rows.length === 0 && <div className="part"><h2>{t("Tidak ada catatan yang cocok")}</h2><p>{t("Ganti periode atau kata pencarian, atau tekan Catat untuk menambah.")}</p></div>}
      {days.map((d, i) => {
        const list = rows.filter(x => x.date === d);
        const net = list.reduce((n, x) => n + (x.kind === "income" ? x.amount : -x.amount), 0);
        return (
          <section className="day" key={d}>
            {/* The last day may go on on the next page, so its total waits. */}
            <header><h2>{dayName(d)}</h2>{!(more && i === days.length - 1) && <span className="muted">{rupiah(net)}</span>}</header>
            <ul>{list.map(x => (
              <li key={x.id}><button className="entry" onClick={() => setEditing(x)}>
                <span>{x.description || kindName[x.kind]}</span>
                <span className={`angka ${x.kind === "income" ? "in-ink" : "out-ink"}`}>{x.kind === "income" ? "+" : "−"}{rupiah(x.amount)}</span>
                <span className="small muted">{t("{0}, lewat {1}", kategori(x.category), sourceName[x.source] ?? x.source)}</span></button></li>))}</ul>
          </section>
        );
      })}
      {more && <button className="btn" disabled={isValidating} onClick={() => setSize(size + 1)}>{t("Tampilkan lagi")}</button>}
      {editing && <EntryDialog old={editing} onClose={() => setEditing(null)} />}
    </>
  );
}
