// The bar at the bottom of a phone, and the panel that rises from it with the pages that have no place on the bar.
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Thumb, useExit } from '../../kit/motion';
import { Link } from '../../shared/router';
import { can } from '../../shared/session';
import type { Counts } from '../../shared/types.gen';

export interface PageLink { to: string; label: string; icon: string; count?: keyof Counts }
function Panel({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null); useExit(ref, 180);
  useEffect(() => {
    const before = document.activeElement; ref.current?.focus({ preventScroll: true });
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose(); }; window.addEventListener('keydown', onKey); document.body.classList.add('panel-open');
    return () => { window.removeEventListener('keydown', onKey); document.body.classList.remove('panel-open'); if (before instanceof HTMLElement && before.isConnected) before.focus({ preventScroll: true }); };
  }, []);
  return <div className="rise-panel" role="dialog" aria-label={title} tabIndex={-1} ref={ref} onClick={(e) => { if ((e.target as Element).closest('a')) onClose(); }}><h2>{title}</h2>{children}</div>;
}

export function Tabbar({ pages, at, loc, counts, person }: { pages: PageLink[]; at: string; loc: string; counts?: Counts; person: ReactNode }) {
  const [open, setOpen] = useState(false); useEffect(() => setOpen(false), [loc]); const close = () => setOpen(false); const adds = can('orders');
  const main = ['/', '/xep-xe', '/don', '/chuyen', '/chung-tu', '/thu-tien'].flatMap((to) => pages.find((p) => p.to === to) ?? []).slice(0, 3); const left = main.slice(0, 2); const right = main.slice(2); const rest = pages.filter((p) => !main.includes(p)); const on = main.some((p) => p.to === at) && !loc.startsWith('/don/');
  const links = (list: PageLink[]) => list.map((p) => <Link key={p.to} to={p.to} aria-current={p.to === at ? 'page' : undefined} data-on={(!open && on && p.to === at) || undefined}><Icon name={p.icon} size={22} />{p.label}{p.count === 'waiting' && (counts?.waiting ?? 0) > 0 && <em>{counts!.waiting}</em>}</Link>);
  return <>{open && <div className="scrim" onClick={close} />}{open && <Panel title="Mở trang khác" onClose={close}><div className="more-pages">{rest.map((p) => <Link key={p.to} to={p.to} aria-current={p.to === at ? 'page' : undefined}><span><Icon name={p.icon} size={23} /></span>{p.label}</Link>)}</div><div className="me">{person}</div></Panel>}
    <nav className="tabbar" aria-label="Điều hướng nhanh" onClick={(e) => { if ((e.target as Element).closest('a')) close(); }}>{links(left)}{adds && <Link to="/don/moi" className="new" aria-label="Tạo đơn hàng"><Icon name="plus" size={26} /></Link>}{links(right)}
      <button type="button" aria-expanded={open} data-on={open || (!on && !loc.startsWith('/don/')) || undefined} onClick={() => setOpen(!open)}><Icon name="menu" size={22} />Thêm</button><Thumb of="[data-on]" glass /></nav></>;
}
