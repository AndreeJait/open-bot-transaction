"use client";
import { useState } from "react";
import { api, type User } from "@/lib/api";
import { Rosette } from "@/components/guilloche";
import { LangPick, useWords } from "@/components/lang";
import { Note, useAction } from "@/components/ui";

export default function Login() {
  const { t } = useWords();
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const { busy, error, run } = useAction();
  return (
    <main className="login" data-color="biru">
      <div className="art"><Rosette seed={[14, 4, 2]} /><p>{t("Setiap rupiah ada catatannya.")}</p></div>
      <form onSubmit={async e => { e.preventDefault(); 
        await run(async () => {
          const user = await api<User>("POST", "/auth/login", { login, password });
          // A language picked here goes to the account; otherwise the account decides.
          let picked: string | null = null;
          try { picked = sessionStorage.getItem("bahasa"); sessionStorage.removeItem("bahasa"); } catch { /* storage is off */ }
          if (picked && picked !== user.language) await api("PUT", "/me/language", { language: picked });
          location.assign("/");
        });
      }}>
        <LangPick /><h1>{t("Masuk ke SlipLedger")}</h1>
        <label className="field">{t("Email atau nomor HP")}<input autoComplete="username" required value={login} onChange={e => setLogin(e.target.value)} /></label>
        <label className="field">{t("Kata sandi")}<input type="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} /></label>
        {error && <Note tone="bad">{error}</Note>}
        <button className="btn main" disabled={busy}>{busy ? t("Memeriksa…") : t("Masuk akun")}</button>
        <p className="small muted">{t("Belum punya akun? Minta admin untuk membuatkannya.")}</p>
      </form>
    </main>
  );
}
