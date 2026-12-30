"use client";
import Link from "next/link";
import { useState } from "react";
import useSWR from "swr";
import { api, type Goal, type GoalEntry } from "@/lib/api";
import { rupiah, sourceName } from "@/lib/format";
import { Waves } from "@/components/guilloche";
import { useWords } from "@/components/lang";
import { Dialog, Money, Note, useSession } from "@/components/ui";

export const useGoals = () => { const { ws } = useSession(); return useSWR<{ items: Goal[] }>(`/workspaces/${ws.id}/goals`, { refreshInterval: 20000 }); };

/** What to say about a goal's pace. */
function usePace() {
  const { t, tanggal } = useWords();
  return (g: Goal): { warn?: string; info?: string } => {
    if (g.status === "reached") return { info: t("Sudah tercapai") };
    if (g.status === "overdue") return { warn: t("Tenggat {0} sudah lewat, masih kurang {1}", tanggal(g.deadline), rupiah(g.target - g.saved)) };
    if (g.status === "open") return { info: t("Tanpa tenggat") };
    const plan = g.days_left > 30 ? t("{0} per bulan sampai {1}", rupiah(g.per_month), tanggal(g.deadline)) : t("Kurang {0} sampai {1}", rupiah(g.per_month), tanggal(g.deadline));
    return g.status === "behind" ? { warn: t("Tertinggal {0} dari rencana", rupiah(g.behind)), info: plan } : { info: plan };
  };
}

/** A note that gets printed as the money comes in. */
export function GoalNote({ goal: g, children }: { goal: Goal; children?: React.ReactNode }) {
  const { t } = useWords();
  const { warn, info } = usePace()(g);
  const done = Math.min(g.saved / g.target * 100, 100);
  const plan = Math.min(g.expected / g.target * 100, 100);
  return (
    <article className="goal" aria-label={g.name}>
      <div className="print" role="progressbar" aria-label={g.name} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.min(g.percent, 100)}>
        <div className="ink" style={{ clipPath: `inset(0 ${100 - done}% 0 0)` }}><Waves seed={g.name.length + g.target / 1000} /></div>
        {plan > 0 && plan < 100 && g.status !== "reached" && <i className="plan" style={{ left: `${plan}%` }} title={t("Rencana hari ini: {0}", rupiah(g.expected))} />}
        <h3>{g.name}</h3><p className="angka percent">{g.percent}%</p>
        <p className="figures"><b className="angka">{rupiah(g.saved)}</b> {t("dari {0}", rupiah(g.target))}</p>
      </div>
      <div className="row pace">{warn && <strong className="late">{warn}</strong>}{info && <span>{info}</span>}{children}</div>
    </article>
  );
}

/** The goals on the overview. */
export function GoalsPart() {
  const { t } = useWords();
  const { data } = useGoals();
  if (!data) return null;
  const list = data.items.filter(g => g.status !== "reached").slice(0, 2);
  return (
    <section className="part order-goals"><div className="row between"><h2>{t("Target")}</h2><Link href="/target">{data.items.length ? t("Lihat semua target") : t("Buat target")}</Link></div>
      {data.items.length === 0 && <p className="muted">{t("Menabung untuk sesuatu, misalnya liburan ke Jepang? Buat target dan lihat sudah berapa persen.")}</p>}
      {data.items.length > 0 && list.length === 0 && <p className="muted">{t("Semua target sudah tercapai.")}</p>}
      {list.map(g => <GoalNote key={g.id} goal={g} />)}
    </section>
  );
}

/** Adds a goal, or changes or deletes `old`. */
export function GoalDialog({ old, onClose }: { old?: Goal; onClose: () => void }) {
  const { ws, today, changed } = useSession();
  const { t } = useWords();
  const base = `/workspaces/${ws.id}/goals`;
  const [name, setName] = useState(old?.name ?? "");
  const [target, setTarget] = useState(old?.target ?? 0);
  const [deadline, setDeadline] = useState(old?.deadline ?? "");
  const [saved, setSaved] = useState(0);
  const [deleting, setDeleting] = useState(false);
  if (deleting && old) return (
    <Dialog key="delete" title={t("Hapus target ini?")} submit={t("Hapus")} onClose={onClose} onSubmit={async () => { await api("DELETE", `${base}/${old.id}`); changed(); }}>
      <p>{t("Target {0} dan riwayat tabungannya ({1}) akan dihapus. Transaksi di buku tidak berubah.", old.name, rupiah(old.saved))}</p>
    </Dialog>
  );
  return (
    <Dialog key="edit" title={old ? t("Ubah target") : t("Target baru")} submit={t("Simpan")} onClose={onClose}
      extra={old && <button type="button" className="btn plain danger" onClick={() => setDeleting(true)}>{t("Hapus")}</button>}
      onSubmit={async () => { await api(old ? "PUT" : "POST", old ? `${base}/${old.id}` : base, { name, target, deadline, saved }); changed(); }}>
      <label className="field">{t("Untuk apa?")}<input required maxLength={60} value={name} onChange={e => setName(e.target.value)} placeholder={t("Liburan ke Jepang")} /></label>
      <label className="field">{t("Butuh berapa (Rp)")}<Money big required value={target} onChange={setTarget} /></label>
      <div className="fields">
        {!old && <label className="field">{t("Sudah terkumpul (Rp)")}<Money value={saved} onChange={setSaved} /></label>}
        <label className="field">{t("Tenggat")}<input type="date" min={today} value={deadline} onChange={e => setDeadline(e.target.value)} /></label>
      </div>
      <p className="small muted">{t("Dengan tenggat, bot mengabari kalau tabungan tertinggal dari rencana.")}</p>
    </Dialog>
  );
}

/** Puts money into a goal or takes it out, and shows what was done before. */
export function SaveDialog({ goal, onClose }: { goal: Goal; onClose: () => void }) {
  const { ws, changed } = useSession();
  const { t, waktu } = useWords();
  const base = `/workspaces/${ws.id}/goals/${goal.id}/entries`;
  const { data, mutate } = useSWR<{ items: GoalEntry[] }>(base);
  const [out, setOut] = useState(false);
  const [amount, setAmount] = useState(0);
  const [error, setError] = useState("");
  const remove = async (id: string) => { setError(""); try { await api("DELETE", `${base}/${id}`); await mutate(); changed(); } catch (e) { setError((e as Error).message); } };
  return (
    <Dialog title={goal.name} submit={out ? t("Ambil uang") : t("Tabung")} onClose={onClose} onSubmit={async () => { await api("POST", base, { amount: out ? -amount : amount }); changed(); }}>
      <div className="periods" role="group" aria-label={t("Tabung atau ambil")}>
        <button type="button" aria-pressed={!out} onClick={() => setOut(false)}>{t("Tabung")}</button>
        <button type="button" aria-pressed={out} onClick={() => setOut(true)}>{t("Ambil uang")}</button>
      </div>
      <label className="field">{t("Jumlah (Rp)")}<Money big required value={amount} onChange={setAmount} /></label>
      <p className="small muted">{t("Terkumpul {0}. Ini tidak dihitung sebagai pengeluaran.", rupiah(goal.saved))}</p>
      {error && <Note tone="bad">{error}</Note>}
      {!!data?.items.length && <div><h3>{t("Riwayat")}</h3><ul className="history">{data.items.map(e => (
        <li key={e.id}><span><b className="angka">{e.amount > 0 ? "+" : ""}{rupiah(e.amount)}</b><small>{t("{0}, lewat {1}", waktu(e.created_at), sourceName[e.source] ?? e.source)}</small></span>
          <button type="button" className="btn plain" aria-label={t("Hapus {0}", rupiah(e.amount))} onClick={() => void remove(e.id)}>{t("Hapus")}</button></li>))}</ul></div>}
    </Dialog>
  );
}
