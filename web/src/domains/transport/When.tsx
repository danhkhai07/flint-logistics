// A day, or a day with an hour, picked the way people say it: tomorrow, half past eight. Always 24 hours and day before month, whatever the browser is set to.
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { fmtDay, toLocalInput } from '../../shared/format';
import { dayName } from './words';

const pad = (n: number) => String(n).padStart(2, '0');
const today = () => toLocalInput().slice(0, 10);
const plus = (day: string, n: number) => { const d = new Date(day + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() + n); return d.toISOString().slice(0, 10); };
const said = (day: string) => day === today() ? 'Hôm nay' : day === plus(today(), 1) ? 'Ngày mai' : day.slice(0, 4) === today().slice(0, 4) ? dayName(day) : fmtDay(day);
/** 8, 830, 8h30 and 08:30 are the same hour. */
function hourOf(text: string) {
  const m = /^(\d{1,2})\s*[:h.]?\s*(\d{2})?$/i.exec(text.trim()); const h = Number(m?.[1]); const min = Number(m?.[2] ?? 0);
  return m && h < 24 && min < 60 ? `${pad(h)}:${pad(min)}` : '';
}

/** `value` is written like an input of the browser: 2026-12-25T17:30, or 2026-12-25 with `day`. `usual` is the hour a day starts with. */
interface Props { label: string; value: string; onChange: (value: string) => void; day?: boolean; usual?: number; min?: string; empty?: string; hint?: ReactNode; wide?: boolean; invalid?: boolean; required?: boolean }
export function When({ label, value: saved, onChange, day: only, usual = 8, min, empty = only ? 'Chọn ngày' : 'Chọn ngày giờ', hint, wide, invalid, required }: Props) {
  const [open, setOpen] = useState(false); const button = useRef<HTMLButtonElement>(null); const [draft, setDraft] = useState<string | null>(null); const latest = useRef<string | null>(null); const value = draft ?? saved;
  const pick = (v: string) => { latest.current = v; setDraft(v); }; // told once, when the choice is complete
  const close = () => { setOpen(false); const v = latest.current; latest.current = null; setDraft(null); if (v !== null && v !== saved) onChange(v); }; const day = value.slice(0, 10); const hour = value.slice(11, 16);
  return <div className={'field when' + (wide ? ' wide' : '')}><span>{label}</span><div className="when-box">
    <button type="button" ref={button} className={'when-open' + (invalid ? ' invalid' : '') + (value ? '' : ' none')} aria-haspopup="dialog" aria-expanded={open} aria-label={`${label}: ${value ? [said(day), hour].filter(Boolean).join(' ') : empty}`} onClick={() => open ? close() : setOpen(true)}><Icon name="booking" size={18} /><span>{value ? <>{said(day)}{hour && <b>{hour}</b>}</> : empty}</span></button>
    {value && !required && <button type="button" className="icon-btn" aria-label={'Bỏ ' + label.toLowerCase()} onClick={() => onChange('')}><Icon name="close" size={15} /></button>}</div>
    {open && <Pick label={label} value={value} onChange={pick} only={only} usual={usual} min={min} from={button} onClose={close} />}{hint && <small className="muted">{hint}</small>}</div>;
}

type PickProps = Pick<Props, 'label' | 'value' | 'onChange' | 'min'> & { only?: boolean; usual: number; from: { current: HTMLButtonElement | null }; onClose: () => void };
function Pick({ label, value, onChange, only, usual, min, from, onClose }: PickProps) {
  const ref = useRef<HTMLDivElement>(null); const day = value.slice(0, 10); const hour = value.slice(11, 16); const now = today(); const [month, setMonth] = useState((day || now).slice(0, 7)); const [typed, setTyped] = useState('');
  const clock = toLocalInput().slice(11, 16); const base = day || now;
  useLayoutEffect(() => {
    const el = ref.current; const near = from.current; if (!el || !near) return; el.showPopover?.();
    const place = () => { // under the field, or over it when there is more room; on a phone the style sheet puts it at the bottom
      const at = near.getBoundingClientRect(); const high = el.offsetHeight; const under = at.bottom + 6; const over = at.top - 6 - high;
      el.style.setProperty('--x', Math.max(12, Math.min(at.left, innerWidth - el.offsetWidth - 12)) + 'px'); el.style.setProperty('--y', Math.max(12, under + high <= innerHeight - 12 ? under : over >= 12 ? over : innerHeight - 12 - high) + 'px');
    };
    place(); el.focus({ preventScroll: true }); const row = el.querySelector<HTMLElement>('.when-hours > div'); const on = row?.querySelector<HTMLElement>('[aria-pressed="true"]') ?? row?.querySelectorAll<HTMLElement>('button')[usual * 2]; if (row && on) row.scrollTop = on.offsetTop - row.offsetTop - 8; window.addEventListener('scroll', place, true); window.addEventListener('resize', place);
    return () => { window.removeEventListener('scroll', place, true); window.removeEventListener('resize', place); if (el.contains(document.activeElement)) near.focus({ preventScroll: true }); };
  }, [month]);
  const shut = useRef(onClose); shut.current = onClose;
  useEffect(() => { const away = (e: PointerEvent) => { const to = e.target as Node; if (!ref.current?.contains(to) && !from.current?.contains(to)) { shut.current(); if ((to as Element).matches?.('.overlay')) e.preventDefault(); /* the dialog behind stays */ } }; window.addEventListener('pointerdown', away, true); return () => window.removeEventListener('pointerdown', away, true); }, []);
  const [y = 0, m = 0] = month.split('-').map(Number); const first = `${month}-01`; const lead = (new Date(first + 'T00:00:00Z').getUTCDay() + 6) % 7; const days = Array.from({ length: Math.ceil((lead + new Date(Date.UTC(y, m, 0)).getUTCDate()) / 7) * 7 }, (_, i) => plus(first, i - lead));
  const turn = (n: number) => { const d = new Date(Date.UTC(y, m - 1 + n, 1)); setMonth(d.toISOString().slice(0, 7)); };
  const pickDay = (d: string) => { if (only) { onChange(d); onClose(); return; } onChange(`${d}T${hour || pad(usual) + ':00'}`); setMonth(d.slice(0, 7)); };
  const pickHour = (h: string) => { onChange(`${base}T${h}`); onClose(); };
  const hours = Array.from({ length: 48 }, (_, i) => `${pad(i >> 1)}:${i % 2 ? '30' : '00'}`); const other = hourOf(typed);
  const onKey = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === 'Escape') { e.stopPropagation(); e.nativeEvent.stopImmediatePropagation(); e.preventDefault(); onClose(); return; }
    const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[e.key]; const at = document.activeElement; if (!step || !at?.matches('.when-days button')) return;
    e.preventDefault(); const all = [...ref.current!.querySelectorAll<HTMLElement>('.when-days button')]; all[all.indexOf(at as HTMLElement) + step]?.focus();
  };
  return <div className={'when-pick' + (only ? ' only' : '')} popover="manual" ref={ref} role="dialog" aria-label={label} tabIndex={-1} onKeyDown={onKey}>
    <div className="when-cal"><header><button type="button" className="icon-btn back" aria-label="Tháng trước" onClick={() => turn(-1)}><Icon name="next" size={16} /></button><b>Tháng {m}, {y}</b><button type="button" className="icon-btn" aria-label="Tháng sau" onClick={() => turn(1)}><Icon name="next" size={16} /></button></header>
      <div className="when-days">{['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((x) => <span key={x}>{x}</span>)}{days.map((d) => <button key={d} type="button" className={(d.slice(0, 7) === month ? '' : 'out ') + (d === now ? 'now' : '')} aria-label={dayName(d)} aria-pressed={d === day} disabled={Boolean(min && d < min)} onClick={() => pickDay(d)}>{Number(d.slice(8))}</button>)}</div>
      {!only && <div className="when-near">{[now, plus(now, 1), plus(now, 2)].map((d, i) => <button key={d} type="button" aria-pressed={d === day} onClick={() => pickDay(d)}>{['Hôm nay', 'Ngày mai', 'Ngày kia'][i]}</button>)}</div>}</div>
    {!only && <div className="when-hours"><b>Giờ</b><div>{hours.map((h) => <button key={h} type="button" className={base === now && h < clock ? 'past' : ''} aria-pressed={h === hour} onClick={() => pickHour(h)}>{h}</button>)}</div>
      <label><span>Giờ khác</span><input value={typed} inputMode="numeric" placeholder={hour || '16:45'} maxLength={5} onChange={(e) => setTyped(e.target.value)} onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (other) pickHour(other); } }} onBlur={() => { if (other) onChange(`${base}T${other}`); }} /></label></div>}</div>;
}
