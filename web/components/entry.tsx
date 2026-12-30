"use client";
import { useState } from "react";
import { api, type Kind, type Transaction } from "@/lib/api";
import { useWords } from "@/components/lang";
import { Category, Dialog, KindPick, Money, useSession } from "@/components/ui";

/** Adds an entry, or changes or deletes `old`. */
export function EntryDialog({ old, onClose }: { old?: Transaction; onClose: () => void }) {
  const { ws, today, changed } = useSession();
  const { t } = useWords();
  const base = `/workspaces/${ws.id}/transactions`;
  const [kind, setKind] = useState<Kind | "">(old?.kind ?? "");
  const [amount, setAmount] = useState(old?.amount ?? 0);
  const [category, setCategory] = useState(old?.category ?? "");
  const [description, setDescription] = useState(old?.description ?? "");
  const [date, setDate] = useState(old?.date ?? today);
  const [deleting, setDeleting] = useState(false);
  if (deleting && old) return (
    <Dialog key="delete" title={t("Hapus catatan ini?")} submit={t("Hapus")} onClose={onClose} onSubmit={async () => { await api("DELETE", `${base}/${old.id}`); changed(); }}>
      <p>{t("{0} akan dihapus dari {1}.", old.description || old.category, ws.name)} {old.document_id && t("Slipnya tetap ada dan kembali menunggu jawaban.")}</p>
    </Dialog>
  );
  return (
    <Dialog key="edit" title={old ? t("Ubah catatan") : t("Catat di {0}", ws.name)} submit={t("Simpan")} onClose={onClose}
      extra={old && <button type="button" className="btn plain danger" onClick={() => setDeleting(true)}>{t("Hapus")}</button>}
      onSubmit={async () => { await api(old ? "PUT" : "POST", old ? `${base}/${old.id}` : base, { kind, amount, category, description, date }); changed(); }}>
      <KindPick value={kind} onChange={setKind} />
      <label className="field">{t("Jumlah (Rp)")}<Money big required value={amount} onChange={setAmount} /></label>
      <label className="field">{t("Keterangan")}<input maxLength={200} value={description} onChange={e => setDescription(e.target.value)} /></label>
      <div className="fields"><Category kind={kind} value={category} onChange={setCategory} />
        <label className="field">{t("Tanggal")}<input type="date" required value={date} onChange={e => setDate(e.target.value)} /></label></div>
    </Dialog>
  );
}
