"use client";
import { useState } from "react";
import { useWords } from "@/components/lang";
import { presets, type Range } from "@/lib/format";

export function Period({ today, value, onChange }: { today: string; value: Range; onChange: (r: Range) => void }) {
  const list = presets(today);
  const { t } = useWords();
  const isPreset = list.some(p => p.range.from === value.from && p.range.to === value.to);
  const [custom, setCustom] = useState(!isPreset);
  return (
    <div className="stack" style={{ gap: ".6rem" }}>
      <div className="periods" role="group" aria-label={t("Periode")}>
        {list.map(p => <button key={p.id} type="button" aria-pressed={!custom && p.range.from === value.from && p.range.to === value.to} onClick={() => { setCustom(false); onChange(p.range); }}>{t(p.label)}</button>)}
        <button type="button" aria-pressed={custom} onClick={() => setCustom(true)}>{t("Pilih tanggal")}</button>
      </div>
      {custom && <div className="dates">
        <input type="date" aria-label={t("Dari tanggal")} value={value.from} max={value.to} onChange={e => e.target.value && onChange({ ...value, from: e.target.value })} />
        {t("sampai")}
        <input type="date" aria-label={t("Sampai tanggal")} value={value.to} min={value.from} onChange={e => e.target.value && onChange({ ...value, to: e.target.value })} />
      </div>}
    </div>
  );
}
