"use client";
import { useState } from "react";
import useSWR from "swr";
import { api, type Channel, type Contact, type Unknown, type User, type Workspace } from "@/lib/api";
import { sourceName } from "@/lib/format";
import { useWords } from "@/components/lang";
import { Dialog, Note, useSession } from "@/components/ui";

const titles: Record<string, string> = { ...sourceName, ocr: /*t*/ "Pembaca slip (OCR)", llm: /*t*/ "Obrolan bebas (AI)" };
const show = (channel: string, handle: string) => channel === "whatsapp" && /^\d/.test(handle) ? `+${handle}` : handle;

export default function Bot() {
  useSession();
  const { t, waktu } = useWords();
  const { data: channels, error, mutate: checkChannels } = useSWR<{ items: Channel[] }>("/admin/channels", { refreshInterval: 30000 });
  const { data: contacts, mutate } = useSWR<{ items: Contact[] }>("/admin/contacts");
  const { data: unknown, mutate: mutateUnknown } = useSWR<{ items: Unknown[] }>("/admin/unknown-senders", { refreshInterval: 15000 });
  const { data: users } = useSWR<{ items: User[] }>("/admin/users");
  const { data: books } = useSWR<{ items: Workspace[] }>("/admin/workspaces");
  const [editing, setEditing] = useState<Partial<Contact> | null>(null);
  const [deleting, setDeleting] = useState<Contact | null>(null);
  const [webhook, setWebhook] = useState<Channel | null>(null);
  const refresh = async () => { await Promise.all([mutate(), mutateUnknown()]); };
  return (
    <>
      <div className="row between"><div><h1>{t("Bot & whitelist")}</h1><p className="muted">{t("Bot hanya membalas kontak di daftar ini. Pesan dari yang lain didiamkan.")}</p></div>
        <button className="btn main" onClick={() => setEditing({ channel: "whatsapp", active: true })}>{t("Tambah kontak")}</button></div>
      {error && <Note tone="bad">{error.message}</Note>}
      <section className="part"><h2>{t("Kontak yang dibalas")}</h2><table className="list">
        <thead><tr><th>{t("Kontak")}</th><th>{t("Pengguna")}</th><th>{t("Buku aktif")}</th><th>{t("Terakhir")}</th><th><span className="sr">{t("Tindakan")}</span></th></tr></thead>
        <tbody>{contacts?.items.map(c => (
          <tr key={c.id} className={c.active ? "" : "off"}><td>{show(c.channel, c.handle)}<div className="small muted">{titles[c.channel]}{c.label && `, ${c.label}`}{!c.active && `, ${t("diblokir")}`}</div></td>
            <td data-label={t("Pengguna")}>{users?.items.find(u => u.id === c.user_id)?.name}</td><td data-label={t("Buku aktif")}>{books?.items.find(w => w.id === c.workspace_id)?.name}</td><td data-label={t("Terakhir")}>{c.last_seen_at ? waktu(c.last_seen_at) : t("Belum pernah")}</td>
            <td className="num"><button className="btn plain" onClick={() => setEditing(c)}>{t("Ubah")}</button><button className="btn plain danger" onClick={() => setDeleting(c)}>{t("Hapus")}</button></td></tr>))}
          {contacts?.items.length === 0 && <tr><td colSpan={5}>{t("Belum ada kontak. Tambah nomor WhatsApp, atau username Telegram dan Discord.")}</td></tr>}</tbody>
      </table></section>
      {!!unknown?.items.length && <section className="part"><h2>{t("Mengirim pesan, tapi belum di daftar")}</h2><table className="list">
        <thead><tr><th>{t("Pengirim")}</th><th className="num">{t("Pesan")}</th><th>{t("Terakhir")}</th><th><span className="sr">{t("Tindakan")}</span></th></tr></thead>
        <tbody>{unknown.items.map(u => (
          <tr key={u.channel + u.external_id}><td>{u.handle || show(u.channel, u.external_id)}<div className="small muted">{titles[u.channel]}{u.name && `, ${u.name}`}</div></td><td className="num" data-label={t("Pesan")}>{u.messages}</td><td data-label={t("Terakhir")}>{waktu(u.last_seen_at)}</td>
            <td className="num"><button className="btn plain" onClick={() => setEditing({ channel: u.channel, handle: u.external_id, label: u.name, active: true })}>{t("Izinkan")}</button>
              <button className="btn plain" onClick={async () => { await api("DELETE", `/admin/unknown-senders/${u.channel}/${encodeURIComponent(u.external_id)}`); await mutateUnknown(); }}>{t("Abaikan")}</button></td></tr>))}</tbody>
      </table></section>}
      <section className="part"><h2>{t("Koneksi")}</h2><table className="list"><tbody>{channels?.items.map(c => (
        <tr key={c.name}><td><strong>{t(titles[c.name])}</strong></td><td>{!c.configured ? t("Belum diatur di server") : c.connected ? t("Tersambung") : t("Tidak tersambung")}{c.configured && !c.connected && c.detail && <div className="small muted">{c.detail}</div>}
          {c.connected && c.want_webhook && c.webhook !== c.want_webhook && <div className="small">{t("Pesan masuk belum diarahkan ke SlipLedger.")}</div>}</td>
          <td className="num">{c.connected && c.want_webhook && c.webhook !== c.want_webhook && <button className="btn" onClick={() => setWebhook(c)}>{t("Arahkan pesan ke sini")}</button>}</td></tr>))}</tbody></table></section>
      {editing && <Editor value={editing} users={users?.items ?? []} books={books?.items ?? []} onClose={() => setEditing(null)} onSaved={refresh} />}
      {deleting && <Dialog title={t("Hapus kontak ini?")} submit={t("Hapus")} onClose={() => setDeleting(null)} onSubmit={async () => { await api("DELETE", `/admin/contacts/${deleting.id}`); await refresh(); }}>
        <p>{t("Bot berhenti membalas {0}. Catatannya tidak ikut terhapus.", show(deleting.channel, deleting.handle))}</p></Dialog>}
      {webhook && <Dialog title={t("Arahkan pesan WhatsApp ke SlipLedger?")} submit={t("Arahkan")} onClose={() => setWebhook(null)} onSubmit={async () => { await api("POST", "/admin/channels/whatsapp/webhook"); await checkChannels(); }}>
        <p style={{ overflowWrap: "anywhere" }}>{t("Webhook {0} akan ditambahkan ke sesi WAHA. Webhook lain di sesi itu tetap ada.", webhook.want_webhook ?? "")}</p>
        <p>{t("WAHA memulai ulang sesinya, jadi WhatsApp terputus beberapa detik.")}</p></Dialog>}
    </>
  );
}

function Editor({ value, users, books, onClose, onSaved }: { value: Partial<Contact>; users: User[]; books: Workspace[]; onClose: () => void; onSaved: () => Promise<void> }) {
  const [f, setF] = useState({ channel: "whatsapp", handle: "", user_id: "", workspace_id: "", label: "", active: true, ...value });
  const theirs = books.filter(b => b.members?.includes(f.user_id));
  const { t } = useWords();
  return (
    <Dialog title={value.id ? t("Ubah kontak") : t("Tambah kontak")} submit={value.id ? t("Simpan") : t("Tambah kontak")} onClose={onClose}
      onSubmit={async () => { const { last_seen_at: _, ...body } = f; await api(value.id ? "PUT" : "POST", `/admin/contacts${value.id ? `/${value.id}` : ""}`, body); await onSaved(); }}>
      {value.id ? <p>{titles[f.channel]}, {show(f.channel, f.handle)}</p> : <div className="fields">
        <label className="field">{t("Aplikasi")}<select value={f.channel} onChange={e => setF({ ...f, channel: e.target.value })}>{["whatsapp", "telegram", "discord"].map(c => <option key={c} value={c}>{titles[c]}</option>)}</select></label>
        <label className="field">{f.channel === "whatsapp" ? t("Nomor WhatsApp") : t("Username atau ID")}<input required value={f.handle} placeholder={f.channel === "whatsapp" ? "0812…" : "@budi"} onChange={e => setF({ ...f, handle: e.target.value })} /></label></div>}
      <div className="fields">
        <label className="field">{t("Pengguna")}<select required value={f.user_id} onChange={e => setF({ ...f, user_id: e.target.value, workspace_id: books.find(b => b.members?.includes(e.target.value))?.id ?? "" })}>
          <option value="">{t("Pilih pengguna")}</option>{users.map(u => <option key={u.id} value={u.id}>{u.name}</option>)}</select></label>
        <label className="field">{t("Dicatat ke buku")}<select required value={f.workspace_id} onChange={e => setF({ ...f, workspace_id: e.target.value })}><option value="">{t("Pilih buku")}</option>{theirs.map(b => <option key={b.id} value={b.id}>{b.name}</option>)}</select></label></div>
      <label className="field">{t("Label")}<input maxLength={100} placeholder={t("Misalnya: kasir pagi")} value={f.label} onChange={e => setF({ ...f, label: e.target.value })} /></label>
      {value.id && <label className="check"><input type="checkbox" checked={f.active} onChange={e => setF({ ...f, active: e.target.checked })} />{t("Bot boleh membalas")}</label>}
    </Dialog>
  );
}
