"use client";
import { createContext, useContext, useEffect, useRef, useState } from "react";
import type { Kind, Me, Workspace } from "@/lib/api";
import { useWords } from "@/components/lang";
import { InIcon, OutIcon } from "@/components/icons";
import { number, rupiah } from "@/lib/format";

export const Session = createContext<{ me: Me; ws: Workspace; today: string; reload: () => void; changed: () => void; version: number } | null>(null);
export const useSession = () => useContext(Session)!;

export function Note({ tone = "", children }: { tone?: "" | "bad" | "warn"; children: React.ReactNode }) {
  return <p className={`note ${tone}`} role={tone === "bad" ? "alert" : "status"}>{children}</p>;
}

/** Runs an action once at a time and keeps its error. */
export function useAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const lock = useRef(false);
  const run = async (fn: () => Promise<unknown>) => {
    if (lock.current) return false;
    lock.current = true; setBusy(true); setError("");
    try { await fn(); return true; } catch (e) { setError((e as Error).message); return false; } finally { lock.current = false; setBusy(false); }
  };
  return { busy, error, run, setError };
}

export function Dialog({ title, onClose, onSubmit, submit, extra, children }: {
  title: string; onClose: () => void; onSubmit: () => Promise<unknown>; submit: string; extra?: React.ReactNode; children?: React.ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const { t } = useWords();
  const { busy, error, run } = useAction();
  useEffect(() => { ref.current?.showModal(); }, []);
  return (
    <dialog ref={ref} onClose={onClose} aria-label={title}>
      <form onSubmit={async e => { e.preventDefault(); if (await run(onSubmit)) ref.current?.close(); }}>
        <h2>{title}</h2>
        {children}
        {error && <Note tone="bad">{error}</Note>}
        <div className="row">
          <button className={`btn main`} disabled={busy}>{busy ? t("Sebentar…") : submit}</button>
          <button type="button" className="btn plain" onClick={() => ref.current?.close()}>{t("Tutup")}</button>
          {extra && <span style={{ marginLeft: "auto" }}>{extra}</span>}
        </div>
      </form>
    </dialog>
  );
}

export function Money({ value, onChange, big, required }: { value: number; onChange: (n: number) => void; big?: boolean; required?: boolean }) {
  return <input className={big ? "big" : undefined} inputMode="numeric" autoComplete="off" required={required} placeholder="0" value={value ? number(value) : ""}
    onChange={e => onChange(Number(e.target.value.replace(/\D/g, "").slice(0, 13)))} />;
}

/** An amount of the period with its direction. */
export function Flow({ kind, amount }: { kind: Kind; amount: number }) {
  const { t } = useWords();
  return <div className="flow"><span className={kind === "income" ? "in" : "out"}>{kind === "income" ? <><InIcon />{t("Masuk")}</> : <><OutIcon />{t("Keluar")}</>}</span><p className="angka">{rupiah(amount)}</p></div>;
}

export function KindPick({ value, amounts, onChange }: { value: Kind | ""; amounts?: Record<Kind, number>; onChange: (k: Kind) => void }) {
  const { t } = useWords();
  return (
    <fieldset className="pick">
      <legend className="sr">{t("Jenis")}</legend>
      <label className="in"><input type="radio" name="kind" required checked={value === "income"} onChange={() => onChange("income")} /><InIcon />{t("Pemasukan")}{!!amounts?.income && <b>{rupiah(amounts.income)}</b>}</label>
      <label className="out"><input type="radio" name="kind" required checked={value === "expense"} onChange={() => onChange("expense")} /><OutIcon />{t("Pengeluaran")}{!!amounts?.expense && <b>{rupiah(amounts.expense)}</b>}</label>
    </fieldset>
  );
}

export function Category({ kind, value, onChange }: { kind: Kind | ""; value: string; onChange: (s: string) => void }) {
  const { me } = useSession();
  const { t, kategori } = useWords();
  return (
    <label className="field">{t("Kategori")}
      <input list="kategori" maxLength={40} value={kategori(value)} onChange={e => onChange(e.target.value)} placeholder={t("Diisi otomatis kalau kosong")} />
      <datalist id="kategori">{(kind ? me.categories[kind] : []).map(c => <option key={c} value={kategori(c)} />)}</datalist>
    </label>
  );
}
