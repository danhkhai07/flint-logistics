// Every list page is one panel: tabs and search on top, rows, then the sums.
// A column says what it is (title, cell, num, foot) and where it goes on a phone: at = main | end | sub | side | more; without `at` it stays on the desktop.
import type { ReactNode } from 'react';
import { fmtDate, fmtMoney } from '../shared/format';
import { FilterBar, isSet, noFilters, type FilterValues, type SearchOf } from './filters';
import { Icon } from './icons';
import { More, Tabs, type Tab } from './ui';

type No = false | null | undefined | 0 | '';
/** What a list needs to know of a row. Papers have a number and a time. */
export interface Row { id: string | number; number?: string | null; occurred_at?: string; at?: string; opened_at?: string; received_at?: string; dim?: boolean }
export interface Column<R> { key: string; title: ReactNode; cell: (row: R) => ReactNode; num?: boolean; at?: 'main' | 'end' | 'sub' | 'side' | 'more'; width?: string | number; className?: string }
/** The rows of one day or one state together. `partial`: the last group may go on in the part that is not loaded yet. */
export interface Grouping<R> { of: (row: R) => [key: string, label: string]; note?: (rows: R[]) => string; partial?: boolean }
export type Figure = [label: string, value: ReactNode, tone?: string];
interface ListProps<R, V extends FilterValues, K extends string> {
  name: string; columns: (Column<R> | No)[]; rows: R[] | null | undefined; error?: string; onOpen?: (row: R) => void; group?: Grouping<R>;
  tabs?: { tabs: Tab<K>[]; value: K; onChange: (value: K) => void; label: string; home?: K }; search?: SearchOf<V> | null;
  none?: { icon?: string; title: string; note: string; action?: ReactNode }; count?: number; onMore?: () => void; foot?: [string, ...(Figure | No)[]] | null; head?: ReactNode;
}

const LOADING = Array.from({ length: 6 }, (_, i) => i);
export function List<R extends Row, V extends FilterValues = FilterValues, K extends string = string>({ name, columns, rows, error, onOpen, group, tabs, search, none = { title: 'Chưa có gì ở đây', note: '' }, count = 0, onMore = () => {}, foot, head }: ListProps<R, V, K>) {
  const home = tabs?.home ?? '' as K; // the tab that filters nothing
  const filtered = Boolean(search && (search.q || search.fields.some((f) => isSet(search.values[f.key])))) || (tabs !== undefined && tabs.value !== home);
  const clear = () => { search?.onQ(''); search?.onChange(noFilters(search.fields, search.values)); tabs?.onChange(home); };
  const cols = columns.filter((c) => typeof c === 'object' && c !== null); const groups = group && rows ? split(rows, group) : [{ key: '', label: '', note: '', rows: rows ?? [] }];
  const cls = (c: Column<R>) => [c.num && 'num', c.at ? 'at-' + c.at : 'desk', c.className].filter(Boolean).join(' ');
  const shown = rows ?? [];
  return <section className={'list ' + name}>
    {head}
    {(tabs || search) && <div className="list-tools">{tabs && <Tabs {...tabs} />}{search && <FilterBar {...search} />}</div>}
    {error && <p className="form-error list-error">{error}</p>}
    {!rows && !error && <div className="list-wait" data-wait aria-label="Đang tải">{LOADING.map((i) => <i key={i} />)}</div>}
    {shown.length > 0 && <div className="list-scroll"><table><thead><tr>{cols.map((c) => <th key={c.key} className={cls(c)} style={{ width: c.width }}>{c.title}</th>)}</tr></thead>
      {groups.map((g) => <tbody key={g.key}>{g.label && <tr className="group"><th colSpan={cols.length} scope="rowgroup"><span>{g.label}</span>{g.note && <small>{g.note}</small>}</th></tr>}
        {g.rows.map((r) => <tr key={r.id} className={'row' + (onOpen ? ' opens' : '') + (r.dim ? ' dim' : '')} tabIndex={onOpen ? 0 : undefined} onClick={onOpen && (() => onOpen(r))} onKeyDown={onOpen && ((e) => { if (e.key === 'Enter' && e.target === e.currentTarget) onOpen(r); })}>
          {cols.map((c) => <td key={c.key} className={cls(c)}>{c.cell(r)}</td>)}</tr>)}</tbody>)}</table></div>}
    {rows && !rows.length && <div className="list-none"><span><Icon name={filtered ? 'search' : none.icon ?? 'doc'} size={26} /></span><b>{filtered ? 'Không tìm thấy kết quả' : none.title}</b>
      <p>{filtered ? 'Thử từ khóa khác hoặc bỏ bớt điều kiện lọc.' : none.note}</p>{filtered ? <button type="button" className="button" onClick={clear}>Xóa bộ lọc</button> : none.action}</div>}
    <More shown={shown.length} count={count} onMore={onMore} />
    {shown.length > 0 && foot && <footer className="list-foot"><b>{foot[0]}</b>{(foot.slice(1) as (Figure | No)[]).filter((f) => Array.isArray(f)).map(([label, value, tone]) => <span key={label}>{label} <b className={tone}>{value}</b></span>)}</footer>}
  </section>;
}
const when = (r: Row) => r.occurred_at ?? r.at ?? r.opened_at ?? r.received_at ?? '';
function split<R>(rows: R[], group: Grouping<R>) {
  const out: { key: string; label: string; rows: R[] }[] = [];
  for (const r of rows) { const [key, label] = group.of(r); const last = out.at(-1); if (last?.key === key) last.rows.push(r); else out.push({ key, label, rows: [r] }); }
  return out.map((g, i) => ({ ...g, note: group.note && !(group.partial && i === out.length - 1) && g.rows.length > 1 ? group.note(g.rows) : '' })); // one row needs no sum; the last day may go on in the part not loaded yet
}

const DAY = 864e5; const WEEKDAYS = ['Chủ nhật', 'Thứ hai', 'Thứ ba', 'Thứ tư', 'Thứ năm', 'Thứ sáu', 'Thứ bảy'];
export function dayName(iso: string) {
  const date = fmtDate(iso); const now = Date.now();
  return date === fmtDate(new Date(now).toISOString()) ? 'Hôm nay' : date === fmtDate(new Date(now - DAY).toISOString()) ? 'Hôm qua' : `${WEEKDAYS[new Date(iso).getDay()]}, ${date}`;
}
export const byDay = <R extends Row>(note?: (rows: R[]) => string, partial?: boolean): Grouping<R> => ({ of: (r) => [fmtDate(when(r)), dayName(when(r))], note, partial });
/** Whether there are more rows than the list has loaded. */
export const more = (data: { count: number; rows: unknown[] } | null) => data !== null && data.count > data.rows.length;
export const clock = (iso: string) => new Date(iso).toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit' });
export function ago(iso: string | null | undefined) {
  if (!iso) return ''; const n = Math.floor((Date.now() - new Date(iso).getTime()) / DAY);
  return ['Hôm nay', 'Hôm qua'].includes(dayName(iso)) ? dayName(iso) : n < 31 ? `${Math.max(2, n)} ngày trước` : fmtDate(iso);
}

// ---------- cells ----------
interface LeadProps { title: ReactNode; sub?: ReactNode; tag?: ReactNode }
export const Lead = ({ title, sub, tag }: LeadProps) => <div className="lead"><div><b>{title}</b>{tag}</div>{sub && <small>{sub}</small>}</div>;
const initials = (name: string) => { const w = name.trim().split(/\s+/); const last = w.at(-1) ?? ''; const before = w.at(-2); return (before ? before.charAt(0) + last.charAt(0) : last.slice(0, 2)).toUpperCase(); };
export const Person = ({ name, ...rest }: { name: string } & Omit<LeadProps, 'title'>) => <div className="person"><i aria-hidden="true">{initials(name)}</i><Lead title={name} {...rest} /></div>;
export type Fact = [label: string, value: ReactNode];
export const Info = ({ rows }: { rows: Fact[] }) => <dl className="info">{rows.filter(([, v]) => v || v === 0).map(([k, v]) => <div key={k}><dt>{k}</dt><dd>{v}</dd></div>)}</dl>;
// One line of a history: what happened, when, how much.
export const Entry = ({ icon, title, sub, value, note, tone = '', noteTone = '' }: { icon?: string; title: ReactNode; sub?: ReactNode; value?: ReactNode; note?: ReactNode; tone?: string; noteTone?: string }) => <li><Icon name={icon} /><div>{title}<small>{sub}</small></div><span className="num"><b className={tone}>{value}</b>{note && <small className={noteTone}>{note}</small>}</span></li>;
// What is finished is quiet, only what still needs someone carries colour.
export const State = ({ tone = 'gray', children }: { tone?: string; children: ReactNode }) => <span className={'state ' + tone}>{tone === 'green' && <Icon name="check" size={15} />}{children}</span>;
export const Money = ({ value, sub, tone = '', quiet }: { value: number | string | null; sub?: ReactNode; tone?: string; quiet?: boolean }) => <><span className={(quiet ? 'quiet ' : 'strong ') + tone}>{typeof value === 'number' ? fmtMoney(value) : value}</span>{sub && <small className={tone}>{sub}</small>}</>;
