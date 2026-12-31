"use client";
import { useCallback, useEffect, useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type RefObject } from "react";
import type { Color } from "@/lib/api";
import { CheckIcon, DownIcon } from "@/components/icons";
import { useWords } from "@/components/lang";

export type Option = { value: string; label: string; note?: string; color?: Color };

/**
 * The list of a Select or Suggest. It is a popover, so a dialog or a table
 * does not cut it off. Focus stays on the control, which names the active
 * option.
 */
function Options({ id, anchor, label, options, value, active, onActive, onPick, onClose }: {
  id: string; anchor: RefObject<HTMLElement | null>; label: string; options: Option[]; value: string; active: number;
  onActive: (i: number) => void; onPick: (o: Option) => void; onClose: () => void;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const place = useCallback(() => {
    const list = ref.current, a = anchor.current?.getBoundingClientRect();
    if (!list || !a) return;
    const view = window.visualViewport, gap = 6, edge = 10; // the visual viewport leaves out a phone's keyboard
    const top = view?.offsetTop ?? 0, bottom = top + (view?.height ?? innerHeight);
    const below = bottom - a.bottom - gap - edge, above = a.top - top - gap - edge;
    list.style.minWidth = `${Math.min(a.width, innerWidth - 2 * edge)}px`;
    list.style.maxHeight = "none";
    const up = below < Math.min(list.offsetHeight, 260) && above > below;
    list.style.maxHeight = `${Math.min(Math.max(up ? above : below, 96), 340)}px`;
    list.style.left = `${Math.max(edge, Math.min(a.left, innerWidth - edge - list.offsetWidth))}px`;
    list.style.top = `${up ? a.top - gap - list.offsetHeight : a.bottom + gap}px`;
  }, [anchor]);
  useLayoutEffect(() => { ref.current?.showPopover(); }, []);
  useLayoutEffect(place, [place, options.length]);
  useEffect(() => { ref.current?.querySelector(".on")?.scrollIntoView({ block: "nearest" }); }, [active]);
  const close = useRef(onClose);
  useEffect(() => { close.current = onClose; });
  useEffect(() => {
    const outside = (e: Event) => { const n = e.target as Node; if (!ref.current?.contains(n) && !anchor.current?.contains(n)) close.current(); };
    const moved = (e: Event) => { if (e.target !== ref.current) place(); };
    document.addEventListener("pointerdown", outside, true);
    window.addEventListener("scroll", moved, true);
    window.addEventListener("resize", place);
    window.visualViewport?.addEventListener("resize", place);
    return () => {
      document.removeEventListener("pointerdown", outside, true);
      window.removeEventListener("scroll", moved, true);
      window.removeEventListener("resize", place);
      window.visualViewport?.removeEventListener("resize", place);
    };
  }, [anchor, place]);
  return (
    <div ref={ref} id={id} popover="manual" role="listbox" aria-label={label} className="options" onMouseDown={e => e.preventDefault()}>
      {options.map((o, i) => (
        <div key={o.value} id={`${id}-${i}`} role="option" aria-selected={o.value === value} data-color={o.color} className={i === active ? "on" : undefined}
          onPointerMove={() => { if (i !== active) onActive(i); }} onClick={() => onPick(o)}>
          {o.color && <i aria-hidden="true" className="swatch" />}<span>{o.label}{o.note && <small>{o.note}</small>}</span>{o.value === value && <CheckIcon />}
        </div>))}
    </div>
  );
}

/** Moves through a list with the keys that lists have. Returns -1 for other keys. */
const step = (key: string, at: number, n: number) =>
  key === "ArrowDown" ? Math.min(at + 1, n - 1) : key === "ArrowUp" ? Math.max(at - 1, 0) : key === "Home" ? 0 : key === "End" ? n - 1 : -1;

/** Chooses one of a few. `bare` leaves out the visible label and `cover` lies invisibly over its parent, which shows the choice. */
export function Select({ label, value, options, onChange, placeholder, required, disabled, bare, cover }: {
  label: string; value: string; options: Option[]; onChange: (value: string) => void; placeholder?: string; required?: boolean; disabled?: boolean; bare?: boolean; cover?: boolean;
}) {
  const id = useId();
  const { t } = useWords();
  const button = useRef<HTMLButtonElement>(null);
  const typed = useRef({ text: "", at: 0 });
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const [missing, setMissing] = useState(false);
  const chosen = options.find(o => o.value === value);
  const wrong = missing && !value; // the value can also come from another field
  const show = () => { button.current?.focus(); setActive(Math.max(0, options.findIndex(o => o.value === value))); setOpen(true); };
  const pick = (o?: Option) => { setOpen(false); setMissing(false); if (o && o.value !== value) onChange(o.value); };
  const keys = (e: KeyboardEvent) => {
    if (e.ctrlKey || e.metaKey) return;
    const space = e.key === " " && Date.now() - typed.current.at > 700;
    if (!open) {
      if (["ArrowDown", "ArrowUp", "Enter"].includes(e.key) || space) { e.preventDefault(); show(); return; }
    } else if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); setOpen(false); return; }
    else if (e.key === "Tab") { pick(options[active]); return; }
    else if (e.key === "Enter" || space) { e.preventDefault(); pick(options[active]); return; }
    else {
      const to = step(e.key, active, options.length);
      if (to >= 0) { e.preventDefault(); setActive(to); return; }
    }
    if (e.key.length !== 1 || e.altKey) return;
    e.preventDefault(); // typing goes to the option that starts with it
    const now = Date.now();
    typed.current = { text: (now - typed.current.at > 700 ? "" : typed.current.text) + e.key.toLowerCase(), at: now };
    const found = options.findIndex(o => o.label.toLowerCase().startsWith(typed.current.text));
    if (!open) show();
    if (found >= 0) setActive(found);
  };
  return (
    <div className={cover ? "cover" : "field"}>
      {!bare && !cover && <label htmlFor={id}>{label}</label>}
      <div className="control">
        <button ref={button} id={id} type="button" role="combobox" className="select" aria-label={bare || cover ? label : undefined} aria-haspopup="listbox" aria-expanded={open} aria-controls={open ? `${id}-list` : undefined}
          aria-activedescendant={open && options.length ? `${id}-list-${active}` : undefined} aria-required={required} aria-invalid={wrong || undefined} aria-describedby={wrong ? `${id}-missing` : undefined}
          disabled={disabled} onClick={() => open ? setOpen(false) : show()} onKeyDown={keys} onBlur={() => setOpen(false)}>
          <span className={chosen ? undefined : "empty"}>{chosen?.label ?? placeholder}</span>{!cover && <DownIcon />}
        </button>
        {/* Lets the form refuse to send without a choice. */}
        {required && <input className="sr" tabIndex={-1} aria-hidden="true" required value={value} onChange={() => {}} onInvalid={e => {
          e.preventDefault(); setMissing(true);
          if (e.currentTarget.form?.querySelector("input:invalid") === e.currentTarget) button.current?.focus();
        }} />}
      </div>
      {wrong && <small id={`${id}-missing`} className="out-ink">{t("Pilih salah satu dulu.")}</small>}
      {open && options.length > 0 && <Options id={`${id}-list`} anchor={button} label={label} options={options} value={value} active={active} onActive={setActive} onPick={pick} onClose={() => setOpen(false)} />}
    </div>
  );
}

/** A text field that suggests, but takes any text. */
export function Suggest({ label, value, options, onChange, placeholder, maxLength }: {
  label: string; value: string; options: string[]; onChange: (value: string) => void; placeholder?: string; maxLength?: number;
}) {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const text = value.trim().toLowerCase();
  const all = options.some(o => o.toLowerCase() === text); // a finished choice can be swapped for any other
  const list = options.filter(o => all || o.toLowerCase().includes(text)).map(o => ({ value: o, label: o }));
  const shown = open && list.length > 0;
  const show = () => { setActive(-1); setOpen(true); };
  const pick = (o: Option) => { setOpen(false); onChange(o.value); };
  const keys = (e: KeyboardEvent) => {
    if (e.key === "ArrowDown" || shown && e.key === "ArrowUp") { e.preventDefault(); if (shown) setActive(step(e.key, active, list.length)); else show(); }
    else if (shown && e.key === "Escape") { e.preventDefault(); e.stopPropagation(); setOpen(false); }
    else if (shown && e.key === "Enter" && list[active]) { e.preventDefault(); pick(list[active]); }
  };
  return (
    <div className="field"><label htmlFor={id}>{label}</label>
      <div className="control"><input ref={input} id={id} role="combobox" autoComplete="off" aria-autocomplete="list" aria-expanded={shown} aria-controls={shown ? `${id}-list` : undefined} aria-activedescendant={shown && active >= 0 ? `${id}-list-${active}` : undefined}
        maxLength={maxLength} placeholder={placeholder} value={value} onChange={e => { onChange(e.target.value); show(); }} onClick={() => shown ? setOpen(false) : show()} onKeyDown={keys} onBlur={() => setOpen(false)} />
        {options.length > 0 && <DownIcon />}</div>
      {shown && <Options id={`${id}-list`} anchor={input} label={label} options={list} value={value} active={active} onActive={setActive} onPick={pick} onClose={() => setOpen(false)} />}
    </div>
  );
}
