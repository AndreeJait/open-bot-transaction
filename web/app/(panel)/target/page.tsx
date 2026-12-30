"use client";
import { useState } from "react";
import type { Goal } from "@/lib/api";
import { GoalDialog, GoalNote, SaveDialog, useGoals } from "@/components/goals";
import { useWords } from "@/components/lang";
import { Note } from "@/components/ui";

export default function Goals() {
  const { t } = useWords();
  const { data, error } = useGoals();
  const [editing, setEditing] = useState<Goal | "new" | null>(null);
  const [saving, setSaving] = useState<Goal | null>(null);
  return (
    <>
      <div className="row between"><div><h1>{t("Target")}</h1><p className="muted">{t("Sisihkan uang sedikit demi sedikit. Tanda di tepi menunjukkan rencana hari ini.")}</p></div>
        <button className="btn main" onClick={() => setEditing("new")}>{t("Buat target")}</button></div>
      {error && <Note tone="bad">{error.message}</Note>}
      {data?.items.length === 0 && <div className="part"><h2>{t("Belum ada target")}</h2><p>{t("Tekan Buat target, atau kirim “target ke Jepang 25jt des 2027” ke bot.")}</p></div>}
      {!!data?.items.length && <div className="cards">{data?.items.map(g => (
        <div className="part" key={g.id}><GoalNote goal={g}>
          <span className="acts"><button className="btn" onClick={() => setSaving(g)}>{t("Tabung atau ambil")}</button><button className="btn plain" aria-label={t("Ubah {0}", g.name)} onClick={() => setEditing(g)}>{t("Ubah")}</button></span>
        </GoalNote></div>))}</div>}
      {editing && <GoalDialog old={editing === "new" ? undefined : editing} onClose={() => setEditing(null)} />}
      {saving && <SaveDialog goal={data?.items.find(g => g.id === saving.id) ?? saving} onClose={() => setSaving(null)} />}
    </>
  );
}
