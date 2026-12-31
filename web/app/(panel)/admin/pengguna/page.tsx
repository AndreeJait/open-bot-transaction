"use client";
import { useState } from "react";
import useSWR from "swr";
import { api, type User } from "@/lib/api";
import { useWords } from "@/components/lang";
import { Select } from "@/components/select";
import { Dialog, Note, useSession } from "@/components/ui";

export default function Users() {
  const { reload } = useSession();
  const { t } = useWords();
  const { data, error, mutate } = useSWR<{ items: User[] }>("/admin/users");
  const [editing, setEditing] = useState<User | "new" | null>(null);
  const [resetting, setResetting] = useState<User | null>(null);
  const [password, setPassword] = useState("");
  return (
    <>
      <div className="row between"><div><h1>{t("Pengguna")}</h1><p className="muted">{t("Hanya admin yang bisa membuat akun.")}</p></div><button className="btn main" onClick={() => setEditing("new")}>{t("Tambah pengguna")}</button></div>
      {error && <Note tone="bad">{error.message}</Note>}
      <div className="part"><table className="list">
        <thead><tr><th>{t("Nama")}</th><th>{t("Email atau HP")}</th><th>{t("Peran")}</th><th>{t("Status")}</th><th><span className="sr">{t("Tindakan")}</span></th></tr></thead>
        <tbody>{data?.items.map(u => (
          <tr key={u.id} className={u.active ? "" : "off"}><td>{u.name}</td><td data-label={t("Email atau HP")}><span>{u.email}{u.email && u.phone && <br />}{u.phone && `+${u.phone}`}</span></td><td data-label={t("Peran")}>{u.is_admin ? t("Admin") : t("Pengguna")}</td><td data-label={t("Status")}>{u.active ? t("Aktif") : t("Nonaktif")}</td>
            <td className="num"><button className="btn plain" onClick={() => setEditing(u)}>{t("Ubah")}</button><button className="btn plain" onClick={() => { setPassword(""); setResetting(u); }}>{t("Atur kata sandi")}</button></td></tr>))}</tbody>
      </table></div>
      {editing && <Editor value={editing} onClose={() => setEditing(null)} onSaved={async () => { await mutate(); reload(); }} />}
      {resetting && <Dialog title={t("Kata sandi baru untuk {0}", resetting.name)} submit={t("Simpan kata sandi")} onClose={() => setResetting(null)} onSubmit={() => api("POST", `/admin/users/${resetting.id}/password`, { password })}>
        <label className="field">{t("Kata sandi baru")}<input type="password" autoComplete="new-password" required minLength={10} value={password} onChange={e => setPassword(e.target.value)} /><small>{t("Minimal 10 karakter. Semua sesinya langsung berakhir.")}</small></label></Dialog>}
    </>
  );
}

function Editor({ value, onClose, onSaved }: { value: User | "new"; onClose: () => void; onSaved: () => Promise<void> }) {
  const old = value === "new" ? null : value;
  const { t } = useWords();
  const [f, setF] = useState({ name: old?.name ?? "", email: old?.email ?? "", phone: old?.phone ? `+${old.phone}` : "", is_admin: old?.is_admin ?? false, active: old?.active ?? true, language: old?.language ?? "id",
    password: "", workspace_kind: "personal", workspace_name: "" });
  const set = (k: string) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  return (
    <Dialog title={old ? t("Ubah pengguna") : t("Tambah pengguna")} submit={old ? t("Simpan") : t("Tambah pengguna")} onClose={onClose}
      onSubmit={async () => { await (old ? api("PUT", `/admin/users/${old.id}`, { name: f.name, email: f.email, phone: f.phone, is_admin: f.is_admin, active: f.active, language: f.language }) : api("POST", "/admin/users", f)); await onSaved(); }}>
      <label className="field">{t("Nama")}<input required maxLength={100} value={f.name} onChange={set("name")} /></label>
      <div className="fields"><label className="field">{t("Email")}<input type="email" value={f.email} onChange={set("email")} /></label>
        <label className="field">{t("Nomor HP")}<input type="tel" placeholder="0812…" value={f.phone} onChange={set("phone")} /></label></div>
      <p className="small muted">{t("Isi salah satu untuk masuk ke panel.")}</p>
      <Select label={t("Bahasa")} value={f.language} onChange={v => setF({ ...f, language: v as User["language"] })} options={[{ value: "id", label: "Indonesia" }, { value: "en", label: "English" }]} />
      {!old && <>
        <label className="field">{t("Kata sandi")}<input type="password" autoComplete="new-password" required minLength={10} value={f.password} onChange={set("password")} /><small>{t("Minimal 10 karakter.")}</small></label>
        <div className="fields"><Select label={t("Buku pertama")} value={f.workspace_kind} onChange={workspace_kind => setF({ ...f, workspace_kind })} options={[{ value: "personal", label: t("Pribadi") }, { value: "merchant", label: t("Toko / UMKM") }]} />
          <label className="field">{t("Nama buku")}<input required maxLength={100} placeholder={f.workspace_kind === "merchant" ? t("Toko Maju") : t("Pribadi")} value={f.workspace_name} onChange={set("workspace_name")} /></label></div></>}
      <label className="check"><input type="checkbox" checked={f.is_admin} onChange={e => setF({ ...f, is_admin: e.target.checked })} /><span>{t("Admin")}</span></label>
      {old && <label className="check"><input type="checkbox" checked={f.active} onChange={e => setF({ ...f, active: e.target.checked })} /><span>{t("Aktif (bisa masuk dan memakai bot)")}</span></label>}
    </Dialog>
  );
}
