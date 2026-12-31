"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import useSWR, { SWRConfig, useSWRConfig } from "swr";
import { api, ApiError, get, type Me, type Report } from "@/lib/api";
import { EntryDialog } from "@/components/entry";
import { Rosette } from "@/components/guilloche";
import { BooksIcon, ChatIcon, GoalIcon, HomeIcon, ListIcon, PeopleIcon, PlusIcon, SlipIcon, SwapIcon, UserIcon } from "@/components/icons";
import { showIn, useWords } from "@/components/lang";
import { Select } from "@/components/select";
import { Note, Session } from "@/components/ui";

const main = [["/", /*t*/ "Ringkasan", HomeIcon], ["/transaksi", /*t*/ "Transaksi", ListIcon], ["/dokumen", /*t*/ "Slip", SlipIcon], ["/akun", /*t*/ "Akun", UserIcon]] as const;
// On phones the bar is full: goals are on the overview there.
const rail = [...main.slice(0, 3), ["/target", /*t*/ "Target", GoalIcon] as const, main[3]];
const admin = [["/admin/pengguna", /*t*/ "Pengguna", PeopleIcon], ["/admin/buku", /*t*/ "Buku", BooksIcon], ["/admin/bot", /*t*/ "Bot & whitelist", ChatIcon]] as const;

export default function Panel({ children }: { children: React.ReactNode }) {
  return <SWRConfig value={{ fetcher: get, keepPreviousData: true, shouldRetryOnError: false }}><Shell>{children}</Shell></SWRConfig>;
}

/** A number from a book's id, so its pattern stays the same everywhere. */
const seedOf = (id: string) => [...id].reduce((n, c, i) => (n * 31 + c.charCodeAt(0) + i) % 99991, 7);

function Shell({ children }: { children: React.ReactNode }) {
  const path = usePathname();
  const { t, lang } = useWords();
  const { data: me, error, mutate } = useSWR<Me>("/me");
  const { mutate: refresh } = useSWRConfig();
  const [chosen, setChosen] = useState("");
  const [adding, setAdding] = useState(false);
  const [version, setVersion] = useState(0);
  useEffect(() => { try { setChosen(localStorage.getItem("buku") ?? ""); } catch { /* storage is off */ } }, []);
  const ws = me?.workspaces.find(w => w.id === chosen) ?? me?.workspaces[0];
  const { data: report } = useSWR<Report>(ws ? `/workspaces/${ws.id}/report` : null, { refreshInterval: 20000 });
  const expired = error instanceof ApiError && error.status === 401;
  useEffect(() => { if (expired) location.replace("/masuk"); }, [expired]);
  // The account decides the language, also when it was changed in the bot.
  const wanted = me?.user.language;
  useEffect(() => { if (wanted && wanted !== lang) showIn(wanted); }, [wanted, lang]);
  const id = ws?.id;
  const changed = useCallback(() => { setVersion(v => v + 1); void refresh(k => typeof k === "string" && k.startsWith(`/workspaces/${id}`)); }, [refresh, id]);

  if (!me) return <main className="page" data-color="abu">{error && !expired ? <Note tone="bad">{error.message}</Note> : <p>{t("Membuka buku…")}</p>}</main>;
  const here = (href: string) => path === href ? "page" as const : undefined;
  const badge = !!report?.waiting && <span className="badge" aria-label={t("{0} menunggu", report.waiting)}>{report.waiting}</span>;
  const isAdmin = path.startsWith("/admin");
  const seed = seedOf(ws?.id ?? "");
  return (
    <div className="shell" data-color={isAdmin ? "abu" : ws?.color ?? "abu"}>
      <header className="rail">
        <div className="brand">SlipLedger</div>
        {ws && <div className="book" data-color={ws.color}>
          <Rosette seed={[seed, seed >> 3, seed >> 6]} />
          <span className="initial" aria-hidden="true">{[...ws.name][0]}</span><strong>{ws.name}</strong>
          <span>{ws.kind === "merchant" ? t("Buku toko") : t("Buku pribadi")}{me.workspaces.length > 1 && <><SwapIcon />{t("ganti")}</>}</span>
          {me.workspaces.length > 1 && <Select cover label={t("Ganti buku")} value={ws.id} onChange={id => { setChosen(id); try { localStorage.setItem("buku", id); } catch { /* storage is off */ } }}
            options={me.workspaces.map(w => ({ value: w.id, label: w.name, note: w.kind === "merchant" ? t("Buku toko") : t("Buku pribadi"), color: w.color }))} />}
        </div>}
        {ws && <button className="btn main" data-color={ws.color} title={t("Catat")} onClick={() => setAdding(true)}><PlusIcon /><span>{t("Catat")}</span></button>}
        <nav aria-label={t("Menu")}>
          {rail.map(([href, label, Icon]) => <Link key={href} href={href} title={t(label)} aria-current={here(href)}><Icon /><span>{t(label)}</span>{href === "/dokumen" && badge}</Link>)}
          {me.user.is_admin && <><p>{t("Admin")}</p>{admin.map(([href, label, Icon], i) => <Link key={href} href={href} title={t(label)} className={i ? undefined : "first-admin"} aria-current={here(href)}><Icon /><span>{t(label)}</span></Link>)}</>}
        </nav>
      </header>
      <main className="page">
        {ws ? <Session value={{ me, ws, today: ws.today!, reload: () => void mutate(), changed, version }}>
          <div key={isAdmin ? "admin" : ws.id} className="stack">{children}</div>
          {adding && <div data-color={ws.color}><EntryDialog onClose={() => setAdding(false)} /></div>}
        </Session>
          : <Note>{t("Akun ini belum punya buku. Minta admin menambahkannya.")} <button className="btn plain" onClick={async () => { await api("POST", "/auth/logout"); location.assign("/masuk"); }}>{t("Keluar akun")}</button></Note>}
      </main>
      <nav className="tabs" aria-label={t("Menu utama")}>
        {main.slice(0, 2).map(([href, label, Icon]) => <Link key={href} href={href} aria-current={here(href)}><Icon />{t(label)}</Link>)}
        <button data-color={ws?.color} aria-label={t("Catat")} onClick={() => ws && setAdding(true)}><PlusIcon /></button>
        {main.slice(2).map(([href, label, Icon]) => <Link key={href} href={href} aria-current={here(href)}><Icon />{t(label)}{href === "/dokumen" && badge}</Link>)}
      </nav>
    </div>
  );
}
