"use client";
import Link from "next/link";
import { useState } from "react";
import useSWR from "swr";
import type { Group, Kind, Report } from "@/lib/api";
import { number, presets, rupiah } from "@/lib/format";
import { Chart } from "@/components/chart";
import { GoalsPart } from "@/components/goals";
import { Rosette, Waves } from "@/components/guilloche";
import { useWords } from "@/components/lang";
import { InIcon, OutIcon } from "@/components/icons";
import { Period } from "@/components/period";
import { Note, useSession } from "@/components/ui";

export default function Home() {
  const { ws, today } = useSession();
  const { t, rentang } = useWords();
  const [range, setRange] = useState(() => presets(today)[2].range);
  const { data: r, error, isLoading } = useSWR<Report>(`/workspaces/${ws.id}/report?from=${range.from}&to=${range.to}`, { refreshInterval: 20000 });
  return (
    <>
      <Period today={today} value={range} onChange={setRange} />
      {error && <Note tone="bad">{error.message}</Note>}
      {r && <div className="stack" style={{ opacity: isLoading ? .6 : 1 }}>
        <section className="sheet" aria-label={t("Ringkasan {0}", ws.name)}>
          <Waves seed={r.income.count + r.expense.count} />
          <Rosette seed={[r.income.amount / 1000, r.expense.amount / 1000, r.income.count + r.expense.count]} />
          <div className="title"><h1>{ws.name}</h1><p>{rentang(range)}</p></div>
          <div className="corner"><span className="in-ink"><InIcon />{t("Masuk")}</span><p className="angka">{rupiah(r.income.amount)}</p></div>
          <div className="total low"><span>{r.net < 0 ? t("Lebih banyak keluar") : t("Sisa")}</span><p className="angka">{rupiah(r.net)}</p></div>
          <div className="corner low"><span className="out-ink"><OutIcon />{t("Keluar")}</span><p className="angka">{rupiah(r.expense.amount)}</p></div>
        </section>
        {r.waiting > 0 && <Link className="ask" href="/dokumen"><span>{t("{0} slip belum dijawab, jadi belum masuk hitungan.", r.waiting)}</span><span>{t("Jawab sekarang")}</span></Link>}
        <GoalsPart />
        {r.income.count + r.expense.count === 0
          ? <div className="part"><h2>{t("Belum ada catatan di periode ini")}</h2><p>{t("Tekan Catat, unggah slip, atau kirim “beli kopi 25rb” ke bot.")}</p></div>
          : <><Chart report={r} /><div className="two"><Rank title={t("Keluar untuk apa")} kind="expense" list={r.categories} /><Rank title={t("Masuk dari mana")} kind="income" list={r.categories} /></div></>}
        {r.items.length > 0 && <div className="two"><Products title={t("Barang terjual")} list={r.items.filter(i => i.kind === "income")} /><Products title={t("Barang dibeli")} list={r.items.filter(i => i.kind === "expense")} /></div>}
      </div>}
    </>
  );
}

function Rank({ title, kind, list }: { title: string; kind: Kind; list: Group[] }) {
  const { t, kategori } = useWords();
  const rows = list.filter(c => c.kind === kind);
  return (
    <section className="part"><h2>{title}</h2>
      {rows.length === 0 && <p className="muted">{kind === "income" ? t("Belum ada pemasukan.") : t("Belum ada pengeluaran.")}</p>}
      <ul className="rank">{rows.map(c => <li key={c.name}><span>{kategori(c.name)}</span><span className="angka">{rupiah(c.amount)}</span><i style={{ width: `${c.amount / rows[0].amount * 100}%`, background: kind === "income" ? "var(--masuk)" : "var(--keluar)" }} /></li>)}</ul>
    </section>
  );
}

function Products({ title, list }: { title: string; list: Group[] }) {
  const { t } = useWords();
  if (!list.length) return null;
  return (
    <section className="part"><h2>{title}</h2>
      <table><thead><tr><th>{t("Barang")}</th><th className="num">{t("Jumlah")}</th><th className="num">{t("Nilai")}</th></tr></thead>
        <tbody>{list.map(i => <tr key={i.name}><td>{i.name}</td><td className="num">{number(i.qty ?? 0)}</td><td className="num">{rupiah(i.amount)}</td></tr>)}</tbody></table>
    </section>
  );
}
