"use client";
import Link from "next/link";
import { useState } from "react";
import { api } from "@/lib/api";
import { LangPick, useWords } from "@/components/lang";
import { Note, useAction, useSession } from "@/components/ui";

export default function Account() {
  const { me, reload } = useSession();
  const { t } = useWords();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const { busy, error, run } = useAction();
  return (
    <>
      <div className="row between"><div><h1>{me.user.name}</h1><p className="muted">{[me.user.email, me.user.phone && `+${me.user.phone}`].filter(Boolean).join(", ")}</p></div>
        <button className="btn" onClick={() => run(async () => { await api("POST", "/auth/logout"); location.assign("/masuk"); })}>{t("Keluar akun")}</button></div>
      <div className="cards">
      {me.user.is_admin && <nav className="part only-phone" aria-label={t("Admin")}><h2>{t("Admin")}</h2><Link className="btn" href="/admin/pengguna">{t("Pengguna")}</Link><Link className="btn" href="/admin/buku">{t("Buku")}</Link><Link className="btn" href="/admin/bot">{t("Bot & whitelist")}</Link></nav>}
      <section className="part"><h2>{t("Bahasa panel dan bot")}</h2><LangPick account /></section>
      <section className="part"><h2>{t("Pengingat target")}</h2>
        <label className="check"><input type="checkbox" checked={me.user.alerts} onChange={e => { const alerts = e.target.checked; void run(async () => { await api("PUT", "/me/alerts", { alerts }); reload(); }); }} />{t("Bot boleh mengabari saya kalau target tertinggal")}</label>
        <p className="small muted">{t("Paling sering seminggu sekali, siang hari, di chat yang terakhir Anda pakai.")}</p></section>
      <form className="part" onSubmit={async e => { e.preventDefault(); if (await run(() => api("POST", "/me/password", { current, next }))) location.assign("/masuk"); }}>
        <h2>{t("Ganti kata sandi")}</h2>
        <label className="field">{t("Kata sandi sekarang")}<input type="password" autoComplete="current-password" required value={current} onChange={e => setCurrent(e.target.value)} /></label>
        <label className="field">{t("Kata sandi baru")}<input type="password" autoComplete="new-password" required minLength={10} value={next} onChange={e => setNext(e.target.value)} /><small>{t("Minimal 10 karakter. Semua perangkat harus masuk lagi.")}</small></label>
        {error && <Note tone="bad">{error}</Note>}
        <div><button className="btn main" disabled={busy}>{t("Ganti kata sandi")}</button></div>
      </form>
      </div>
    </>
  );
}
