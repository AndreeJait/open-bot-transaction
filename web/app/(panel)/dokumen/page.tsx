"use client";
import { useEffect, useRef, useState } from "react";
import useSWR from "swr";
import { api, type Doc, type Item, type Kind, type Page } from "@/lib/api";
import { reasonText, rupiah, sourceName, type words } from "@/lib/format";
import { useWords } from "@/components/lang";
import { SlipIcon } from "@/components/icons";
import { Category, KindPick, Money, Note, useAction, useSession } from "@/components/ui";

const statusName = { queued: /*t*/ "Antre dibaca", processing: /*t*/ "Sedang dibaca", waiting: /*t*/ "Menunggu jawaban", recorded: /*t*/ "Sudah dicatat", discarded: /*t*/ "Dibuang", failed: /*t*/ "Gagal dibaca" };
const nameOf = (d: Doc, t: ReturnType<typeof words>["t"]) => d.merchant || (d.provider ? t("Slip {0}", d.provider) : d.caption || t("Dokumen {0}", d.code));

export default function Documents() {
  const { ws, changed: refresh } = useSession();
  const { t, waktu } = useWords();
  const [all, setAll] = useState(false);
  const [open, setOpen] = useState("");
  const [over, setOver] = useState(false);
  const [message, setMessage] = useState("");
  const { busy, error, run } = useAction();
  const picker = useRef<HTMLInputElement>(null);
  const base = `/workspaces/${ws.id}/documents`;
  const { data, error: failed, mutate } = useSWR<Page<Doc>>(`${base}?status=${all ? "" : "waiting,queued,processing,failed"}`,
    { refreshInterval: p => p?.items.some(d => d.status === "queued" || d.status === "processing") ? 1500 : 15000 });
  const docs = data?.items ?? [];
  const current = docs.find(d => d.id === open) ?? docs.find(d => d.status === "waiting") ?? docs[0];
  const changed = async () => { await mutate(); refresh(); };

  const upload = (files: FileList | null) => run(async () => {
    setMessage("");
    const problems: string[] = [];
    for (const file of Array.from(files ?? [])) {
      const form = new FormData();
      form.set("file", file);
      try {
        const r = await api<{ document: Doc; existed: boolean }>("POST", base, form);
        if (r.existed) problems.push(t("{0}: gambar ini sudah pernah diunggah ({1}).", file.name, t(statusName[r.document.status]).toLowerCase()));
        else setOpen(r.document.id);
      } catch (e) { problems.push(`${file.name}: ${(e as Error).message}`); }
    }
    if (picker.current) picker.current.value = "";
    setMessage(problems.join(" "));
    await changed();
  });

  return (
    <>
      <div><h1>{t("Slip")}</h1><p className="muted">{t("Unggah foto slip transfer, struk atau faktur. Setelah dibaca, pilih pemasukan atau pengeluaran.")}</p></div>
      <div className="desk">
        <div className="stack">
          <label className={`drop ${over ? "over" : ""}`} onDragOver={e => { e.preventDefault(); setOver(true); }} onDragLeave={() => setOver(false)}
            onDrop={e => { e.preventDefault(); setOver(false); void upload(e.dataTransfer.files); }}>
            <input ref={picker} className="sr" type="file" accept="image/jpeg,image/png,image/webp" multiple disabled={busy} onChange={e => void upload(e.target.files)} />
            <SlipIcon /><strong>{busy ? t("Mengunggah…") : t("Pilih atau foto slip")}</strong><span className="small muted">{t("JPG, PNG atau WebP, maksimal 10 MB")}</span>
          </label>
          {(error || failed) && <Note tone="bad">{error || failed.message}</Note>}
          {message && <Note tone="warn">{message}</Note>}
          <label className="check"><input type="checkbox" checked={all} onChange={e => setAll(e.target.checked)} />{t("Tampilkan yang sudah selesai")}</label>
          <ul className="slips">
            {docs.map(d => (
              <li key={d.id} className={d.status}><button aria-current={d.id === current?.id ? "true" : undefined} onClick={() => { setOpen(d.id); if (matchMedia("(max-width: 1100px)").matches) requestAnimationFrame(() => document.querySelector(".slip")?.scrollIntoView()); }}>
                <strong>{nameOf(d, t)}</strong><span className="angka">{d.suggested.expense.amount ? rupiah(d.suggested.expense.amount) : ""}</span>
                <span className="small muted">{t(statusName[d.status])}, {waktu(d.created_at)}</span></button></li>
            ))}
          </ul>
        </div>
        {current ? <Slip key={current.id + current.status} doc={current} base={base} onChanged={changed} />
          : data && <div className="part"><h2>{t("Tidak ada slip yang menunggu")}</h2><p>{t("Unggah foto di sini, atau kirim langsung ke bot WhatsApp, Telegram atau Discord.")}</p></div>}
      </div>
    </>
  );
}

function Slip({ doc: d, base, onChanged }: { doc: Doc; base: string; onChanged: () => Promise<void> }) {
  const { t, tanggal } = useWords();
  const { busy, error, run } = useAction();
  const decidable = d.status === "waiting" || d.status === "failed";
  const [kind, setKind] = useState<Kind | "">("");
  const [amount, setAmount] = useState(0);
  const [description, setDescription] = useState("");
  const [category, setCategory] = useState("");
  const [date, setDate] = useState(d.suggested.expense.date);
  const [items, setItems] = useState<Item[]>(d.items);
  const touched = useRef(false);
  useEffect(() => { // until the person types an amount, it follows the answer: the payer also paid the fee
    if (!kind || touched.current) return;
    setAmount(d.suggested[kind].amount); setDescription(d.suggested[kind].description);
  }, [kind, d.suggested]);
  const act = (path: string, body?: unknown) => run(async () => { await api("POST", `${base}/${d.id}/${path}`, body); await onChanged(); });
  const reasons = [...new Set(d.review_reasons.map(reasonText).filter(Boolean))].map(r => t(r));
  const facts: [string, string][] = [[t("Dari"), d.sender], [t("Ke"), d.receiver], [t("Nominal"), d.amount ? rupiah(d.amount) : ""], [t("Biaya admin"), d.fee ? rupiah(d.fee) : ""],
    [t("Total"), d.total ? rupiah(d.total) : ""], [t("Referensi"), d.reference], [t("Tanggal di slip"), tanggal(d.date)], [t("Pesan"), d.caption], [t("Dikirim lewat"), sourceName[d.source] ?? d.source]];
  const item = (i: number, change: Partial<Item>) => setItems(items.map((x, k) => k === i ? { ...x, ...change } : x));
  return (
    <article className="slip">
      <a className="photo" href={`/api/v1${base}/${d.id}/image`} target="_blank" rel="noreferrer"><img src={`/api/v1${base}/${d.id}/image`} alt={t("Foto {0}", nameOf(d, t))} /></a>
      <div className="body">
        <div><h2>{nameOf(d, t)}</h2><p className="small muted">{t("{0}, kode {1}", t(statusName[d.status]), d.code)}</p></div>
        {(d.status === "queued" || d.status === "processing") && <Note>{d.error || t("Sedang dibaca. Biasanya hanya beberapa detik.")}</Note>}
        {d.status === "failed" && <Note tone="bad">{t("{0}. Isi sendiri di bawah, atau baca ulang.", d.error ?? "")}</Note>}
        {d.duplicate_of && <Note tone="warn">{t("Nomor referensi ini sudah pernah dikirim. Buang kalau dobel.")}</Note>}
        {decidable && d.date && d.date !== d.suggested.expense.date && <Note tone="warn">{t("Tanggal di slip terlalu jauh, jadi diisi hari ini. Ubah kalau perlu.")}</Note>}
        {reasons.length > 0 && <Note tone="warn">{reasons.join(". ")}.</Note>}
        <dl className="facts">{facts.filter(f => f[1]).map(([k, v]) => <div key={k} style={{ display: "contents" }}><dt>{k}</dt><dd>{v}</dd></div>)}</dl>
        {!decidable && d.items.length > 0 && <table><tbody>{d.items.map((i, k) => <tr key={k}><td>{i.qty ?? 1}× {i.name}</td><td className="num">{i.price !== null && rupiah(i.price)}</td></tr>)}</tbody></table>}
        {decidable && <form className="stack" onSubmit={e => { e.preventDefault(); void act("record", { kind, amount, description, category, date, items }); }}>
          <div className="stack" style={{ gap: ".6rem" }}><h2>{t("Uang masuk atau keluar?")}</h2><KindPick value={kind} amounts={{ income: d.suggested.income.amount, expense: d.suggested.expense.amount }} onChange={setKind} /></div>
          {kind && <>
            <div className="fields"><label className="field">{t("Jumlah (Rp)")}<Money required value={amount} onChange={n => { touched.current = true; setAmount(n); }} /></label>
              <label className="field">{t("Tanggal")}<input type="date" required value={date} onChange={e => setDate(e.target.value)} /></label></div>
            <label className="field">{t("Keterangan")}<input maxLength={200} value={description} onChange={e => setDescription(e.target.value)} /></label>
            <Category kind={kind} value={category} onChange={setCategory} />
            <div><strong>{t("Barang")}</strong>
              {items.length > 0 && <table className="items"><thead><tr><th>{t("Nama")}</th><th>{t("Jumlah")}</th><th>{t("Harga total")}</th><th><span className="sr">{t("Hapus")}</span></th></tr></thead><tbody>
                {items.map((x, i) => <tr key={i}><td><input aria-label={t("Nama barang")} value={x.name} onChange={e => item(i, { name: e.target.value })} /></td>
                  <td style={{ width: "5rem" }}><Money value={x.qty ?? 0} onChange={n => item(i, { qty: n || null })} /></td>
                  <td style={{ width: "8rem" }}><Money value={x.price ?? 0} onChange={n => item(i, { price: n || null })} /></td>
                  <td><button type="button" className="btn plain danger" aria-label={t("Hapus {0}", x.name)} onClick={() => setItems(items.filter((_, k) => k !== i))}>×</button></td></tr>)}</tbody></table>}
              <button type="button" className="btn plain" onClick={() => setItems([...items, { name: "", qty: 1, price: null }])}>{t("Tambah barang")}</button></div>
          </>}
          {error && <Note tone="bad">{error}</Note>}
          <div className="row"><button className="btn main" disabled={busy || !kind}>{t("Catat")}</button>
            <button type="button" className="btn" disabled={busy} onClick={() => void act("retry")}>{t("Baca ulang")}</button>
            <button type="button" className="btn plain danger" disabled={busy} onClick={() => void act("discard")}>{t("Buang")}</button></div>
        </form>}
      </div>
    </article>
  );
}
