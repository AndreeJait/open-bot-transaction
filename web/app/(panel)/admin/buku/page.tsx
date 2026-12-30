"use client";
import { useState } from "react";
import useSWR from "swr";
import { api, type Color, type User, type Workspace } from "@/lib/api";
import { colors, number } from "@/lib/format";
import { useWords } from "@/components/lang";
import { Dialog, Note, useAction, useSession } from "@/components/ui";

export default function Books() {
  const { reload } = useSession();
  const { t } = useWords();
  const { data, error, mutate } = useSWR<{ items: Workspace[] }>("/admin/workspaces");
  const { data: users } = useSWR<{ items: User[] }>("/admin/users");
  const [editing, setEditing] = useState<Workspace | "new" | null>(null);
  const action = useAction();
  const saved = async () => { await mutate(); reload(); };
  const name = (id: string) => users?.items.find(u => u.id === id)?.name ?? "…";
  return (
    <>
      <div className="row between"><div><h1>{t("Buku")}</h1><p className="muted">{t("Satu buku untuk satu orang atau satu toko. Admin mengatur anggotanya, tapi hanya anggota yang bisa melihat isinya.")}</p></div>
        <button className="btn main" onClick={() => setEditing("new")}>{t("Tambah buku")}</button></div>
      {(error || action.error) && <Note tone="bad">{action.error || error.message}</Note>}
      <div className="part scroll"><table>
        <thead><tr><th>{t("Nama")}</th><th>{t("Jenis")}</th><th className="num">{t("Slip per hari")}</th><th>{t("Anggota")}</th><th><span className="sr">{t("Tindakan")}</span></th></tr></thead>
        <tbody>{data?.items.map(w => {
          const others = users?.items.filter(u => !w.members?.includes(u.id)) ?? [];
          return <tr key={w.id}><td data-color={w.color}><span aria-hidden="true" style={{ display: "inline-block", width: "1.6rem", height: "1rem", borderRadius: 2, marginRight: ".5rem", verticalAlign: "-2px", background: "linear-gradient(90deg, var(--utama), var(--lembar-2))" }} />{w.name}</td><td>{w.kind === "merchant" ? t("Toko / UMKM") : t("Pribadi")}</td><td className="num">{number(w.daily_doc_limit)}</td>
            <td>{w.members?.map(id => <div key={id} className="row">{name(id)}<button className="btn plain danger" disabled={action.busy} aria-label={t("Keluarkan {0} dari {1}", name(id), w.name)}
              onClick={() => action.run(async () => { await api("DELETE", `/admin/workspaces/${w.id}/members/${id}`); await saved(); })}>{t("Keluarkan")}</button></div>)}
              {others.length > 0 && <select aria-label={t("Tambah anggota {0}", w.name)} value="" onChange={e => action.run(async () => { await api("PUT", `/admin/workspaces/${w.id}/members/${e.target.value}`); await saved(); })}>
                <option value="">{t("Tambah anggota…")}</option>{others.map(u => <option key={u.id} value={u.id}>{u.name}</option>)}</select>}</td>
            <td className="num"><button className="btn plain" onClick={() => setEditing(w)}>{t("Ubah")}</button></td></tr>;
        })}</tbody>
      </table></div>
      {editing && <Editor value={editing} users={users?.items ?? []} onClose={() => setEditing(null)} onSaved={saved} />}
    </>
  );
}

function Editor({ value, users, onClose, onSaved }: { value: Workspace | "new"; users: User[]; onClose: () => void; onSaved: () => Promise<void> }) {
  const old = value === "new" ? null : value;
  const { t } = useWords();
  const [f, setF] = useState({ name: old?.name ?? "", kind: old?.kind ?? "merchant", timezone: old?.timezone ?? "Asia/Jakarta", daily_doc_limit: old?.daily_doc_limit ?? 50, color: old?.color ?? ("biru" as Color), user_id: "" });
  return (
    <Dialog title={old ? t("Ubah buku") : t("Tambah buku")} submit={old ? t("Simpan") : t("Tambah buku")} onClose={onClose}
      onSubmit={async () => { await api(old ? "PUT" : "POST", `/admin/workspaces${old ? `/${old.id}` : ""}`, f); await onSaved(); }}>
      <label className="field">{t("Nama")}<input required maxLength={100} value={f.name} onChange={e => setF({ ...f, name: e.target.value })} /></label>
      <div className="fields"><label className="field">{t("Jenis")}<select value={f.kind} onChange={e => setF({ ...f, kind: e.target.value as Workspace["kind"] })}><option value="personal">{t("Pribadi")}</option><option value="merchant">{t("Toko / UMKM")}</option></select></label>
        <label className="field">{t("Zona waktu")}<select value={f.timezone} onChange={e => setF({ ...f, timezone: e.target.value })}><option value="Asia/Jakarta">WIB</option><option value="Asia/Makassar">WITA</option><option value="Asia/Jayapura">WIT</option></select></label></div>
      <fieldset className="stack" style={{ gap: ".35rem" }}><legend className="field" style={{ paddingBottom: ".35rem" }}>{t("Warna buku")}</legend>
        <div className="swatches">{(Object.keys(colors) as Color[]).map(c => <label key={c} data-color={c}><input type="radio" name="color" checked={f.color === c} onChange={() => setF({ ...f, color: c })} />{t(colors[c])}</label>)}</div>
        <small className="muted">{t("Panel dan bot memakai warna ini, supaya buku tidak tertukar.")}</small></fieldset>
      <label className="field">{t("Batas slip per hari")}<input type="number" min={0} max={100000} required value={f.daily_doc_limit} onChange={e => setF({ ...f, daily_doc_limit: Number(e.target.value) })} /></label>
      {!old && <label className="field">{t("Anggota pertama")}<select required value={f.user_id} onChange={e => setF({ ...f, user_id: e.target.value })}><option value="">{t("Pilih pengguna")}</option>{users.map(u => <option key={u.id} value={u.id}>{u.name}</option>)}</select></label>}
    </Dialog>
  );
}
