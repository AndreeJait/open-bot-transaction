"use client";
import { createContext, useContext, useMemo } from "react";
import { api } from "@/lib/api";
import { words, type Lang } from "@/lib/format";

const Current = createContext<Lang>("id");
export const LangProvider = ({ lang, children }: { lang: Lang; children: React.ReactNode }) => <Current value={lang}>{children}</Current>;
export const useWords = () => { const lang = useContext(Current); return useMemo(() => words(lang), [lang]); };

/** Shows the page in another language. Reports false if cookies are off. */
export function showIn(lang: Lang) {
  document.cookie = `bahasa=${lang}; path=/; max-age=31536000; samesite=lax`;
  if (!document.cookie.includes(`bahasa=${lang}`)) return false;
  location.reload();
  return true;
}

/** `account` also saves the choice for the logged-in person, bot included. */
export function LangPick({ account }: { account?: boolean }) {
  const { lang, t } = useWords();
  const choose = async (l: Lang) => {
    if (account) await api("PUT", "/me/language", { language: l });
    else try { sessionStorage.setItem("bahasa", l); } catch { /* storage is off */ }
    showIn(l);
  };
  return (
    <div className="periods" role="group" aria-label={t("Bahasa")}>
      <button type="button" lang="id" aria-pressed={lang === "id"} onClick={() => void choose("id")}>Indonesia</button>
      <button type="button" lang="en" aria-pressed={lang === "en"} onClick={() => void choose("en")}>English</button>
    </div>
  );
}
