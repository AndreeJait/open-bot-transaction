"use client";
import { useEffect, useRef, useState } from "react";
import type { Report } from "@/lib/api";
import { useWords } from "@/components/lang";
import { addDays, rupiah, words } from "@/lib/format";

type Bar = { key: string; label: string; tick: string; income: number; expense: number };

/** One bar per day; longer ranges get one per month, so bars stay readable. */
function bars(r: Report, tanggal: ReturnType<typeof words>["tanggal"]): Bar[] {
  const byKey = new Map<string, Bar>();
  const days = (Date.parse(r.to) - Date.parse(r.from)) / 864e5 + 1;
  const monthly = days > 62;
  for (let d = r.from; d <= r.to; d = addDays(d, 1)) {
    const key = monthly ? d.slice(0, 7) : d;
    if (!byKey.has(key)) byKey.set(key, { key, income: 0, expense: 0,
      label: monthly ? tanggal(d, { month: "long", year: "numeric" }) : tanggal(d, { weekday: "long", day: "numeric", month: "short" }),
      tick: monthly ? tanggal(d, { month: "short" }) : tanggal(d, { day: "numeric" }) });
  }
  for (const d of r.days) {
    const b = byKey.get(monthly ? d.day.slice(0, 7) : d.day);
    if (b) { b.income += d.income; b.expense += d.expense; }
  }
  return [...byKey.values()];
}

const nice = (n: number) => { const p = 10 ** Math.floor(Math.log10(n)); return [1, 2, 2.5, 5, 10].find(k => k * p >= n)! * p; };

export function Chart({ report }: { report: Report }) {
  const { t, tanggal, short } = useWords();
  const box = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(720);
  const [at, setAt] = useState<number | null>(null);
  useEffect(() => {
    const o = new ResizeObserver(e => setWidth(Math.max(280, e[0].contentRect.width)));
    if (box.current) o.observe(box.current);
    return () => o.disconnect();
  }, []);
  const data = bars(report, tanggal);
  if (data.length < 2) return null;
  const top = Math.max(...data.map(d => d.income)), low = Math.max(...data.map(d => d.expense));
  const step = nice(Math.max(top, low, 1) / 2);
  const up = Math.ceil(top / step) * step, down = Math.ceil(low / step) * step;
  const left = 52, h = width > 640 ? 300 : 220, y = (v: number) => 10 + (up - v) / (up + down) * (h - 10);
  const slot = (width - left) / data.length, w = Math.min(28, Math.max(3, slot - 3));
  const ticks: number[] = [];
  for (let v = -down; v <= up; v += step) ticks.push(v);
  const every = Math.ceil(data.length / Math.floor((width - left) / 30));
  const bar = (x: number, v: number) => {
    const a = y(0) + (v > 0 ? -1 : 1), b = y(v), r = Math.min(8, w / 2, Math.abs(b - a)), s = v > 0 ? 1 : -1;
    return `M${x} ${a}V${b + s * r}Q${x} ${b} ${x + r} ${b}H${x + w - r}Q${x + w} ${b} ${x + w} ${b + s * r}V${a}Z`;
  };
  const d = at === null ? null : data[at];
  return (
    <section className="part" aria-labelledby="grafik">
      <div className="row between">
        <h2 id="grafik">{data[0].key.length === 7 ? t("Uang masuk dan keluar per bulan") : t("Uang masuk dan keluar per hari")}</h2>
        <div className="legend"><span><i style={{ background: "var(--masuk)" }} />{t("Masuk")}</span><span><i style={{ background: "var(--keluar)" }} />{t("Keluar")}</span></div>
      </div>
      <div className="chart" ref={box} onPointerLeave={() => setAt(null)}>
        <svg viewBox={`0 0 ${width} ${h + 24}`} height={h + 24} role="group" aria-label={t("Grafik batang. Angka lengkap ada di halaman Transaksi.")}>
          {ticks.map(v => <g key={v}><line x1={left} x2={width} y1={y(v)} y2={y(v)} stroke={v ? "var(--garis)" : "var(--tinta)"} /><text x={left - 8} y={y(v) + 4} textAnchor="end">{short(v)}</text></g>)}
          {data.map((b, i) => {
            const x = left + i * slot + (slot - w) / 2;
            return (
              <g key={b.key}>
                {b.income > 0 && <path d={bar(x, b.income)} fill="var(--masuk)" />}
                {b.expense > 0 && <path d={bar(x, -b.expense)} fill="var(--keluar)" />}
                {i % every === 0 && <text x={x + w / 2} y={h + 18} textAnchor="middle">{b.tick}</text>}
                {b.income + b.expense > 0 && <rect className="hit" x={left + i * slot} y={0} width={slot} height={h} tabIndex={0} role="img"
                  aria-label={`${b.label}: ${t("{0} masuk", rupiah(b.income))}, ${t("{0} keluar", rupiah(b.expense))}`}
                  onPointerEnter={() => setAt(i)} onFocus={() => setAt(i)} onBlur={() => setAt(null)} />}
              </g>
            );
          })}
        </svg>
        {d && at !== null && <div className="tip" style={at < data.length / 2 ? { left: left + (at + 1) * slot + 4 } : { right: width - left - at * slot + 4 }}>
          <b>{t("{0} masuk", rupiah(d.income))}</b><b>{t("{0} keluar", rupiah(d.expense))}</b>{d.label}</div>}
      </div>
    </section>
  );
}
