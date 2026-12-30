"use client";
import { useDeferredValue, useEffect, useRef, useState } from "react";
import useSWRInfinite from "swr/infinite";
import useSWR from "swr";
import type { Page, Report, Transaction } from "@/lib/api";
import { addDays, presets, rupiah, sourceName } from "@/lib/format";
import { EntryDialog } from "@/components/entry";
import { InIcon, OutIcon } from "@/components/icons";
import { useWords } from "@/components/lang";
import { Period } from "@/components/period";
import { Flow, Note, useSession } from "@/components/ui";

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
  const { data: report } = useSWR<Report>(`/workspaces/${ws.id}/report?from=${range.from}&to=${range.to}`);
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
      {report && <div className="tiles"><Flow kind="income" amount={report.income.amount} /><Flow kind="expense" amount={report.expense.amount} />
        <div className="flow net"><span>{report.net < 0 ? t("Lebih banyak keluar") : t("Sisa")}</span><p className="angka">{rupiah(report.net)}</p></div></div>}
      <div className="filters">
        <div className="periods" role="group" aria-label={t("Jenis")}>{([["", t("Semua")], ["income", t("Masuk")], ["expense", t("Keluar")]] as const).map(([k, label]) => <button key={k} type="button" aria-pressed={kind === k} onClick={() => setKind(k)}>{label}</button>)}</div>
        <input type="search" aria-label={t("Cari keterangan")} placeholder={t("Cari keterangan")} value={q} onChange={e => setQ(e.target.value)} />
      </div>
      {error && <Note tone="bad">{error.message}</Note>}
      {data && rows.length === 0 && <div className="part"><h2>{t("Tidak ada catatan yang cocok")}</h2><p>{t("Ganti periode atau kata pencarian, atau tekan Catat untuk menambah.")}</p></div>}
      {days.map((d, i) => {
        const list = rows.filter(x => x.date === d);
        const net = list.reduce((n, x) => n + (x.kind === "income" ? x.amount : -x.amount), 0);
        return (
          <section className="part day" key={d}>
            {/* The last day may go on on the next page, so its total waits. */}
            <header><h2>{dayName(d)}</h2>{!(more && i === days.length - 1) && <span className="muted">{rupiah(net)}</span>}</header>
            <ul>{list.map(x => (
              <li key={x.id}><button className="entry" onClick={() => setEditing(x)}>
                {x.kind === "income" ? <span className="in-ink dir"><InIcon /></span> : <span className="out-ink dir"><OutIcon /></span>}
                <span className="what">{x.description || kindName[x.kind]}</span>
                <span className="meta"><span className="chip">{kategori(x.category)}</span><span className="muted">{sourceName[x.source] ?? x.source}</span></span>
                <span className={`angka ${x.kind === "income" ? "in-ink" : "out-ink"}`}>{x.kind === "income" ? "+" : "−"}{rupiah(x.amount)}</span></button></li>))}</ul>
          </section>
        );
      })}
      {more && <button className="btn" disabled={isValidating} onClick={() => setSize(size + 1)}>{t("Tampilkan lagi")}</button>}
      {editing && <EntryDialog old={editing} onClose={() => setEditing(null)} />}
    </>
  );
}
