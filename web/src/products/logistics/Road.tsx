// The menu is the road of a shipment: taken in, loaded, on the way, papers back, paid. A truck drives to the page that is open.
import { useLayoutEffect, useRef } from 'react';
import { TruckPicture } from '../../domains/transport/bits';
import { Icon } from '../../kit/icons';
import { Link } from '../../shared/router';
import type { Counts } from '../../shared/types.gen';

export interface Station { to: string; label: string; icon: string; need: string; count?: keyof Counts }
export const STATIONS: Station[] = [{ to: '/don', label: 'Đơn hàng', icon: 'order', need: 'orders|dispatch|money' }, { to: '/xep-xe', label: 'Xếp xe', icon: 'load', need: 'dispatch', count: 'waiting' }, { to: '/', label: 'Trên đường', icon: 'road', need: 'orders|dispatch|money|fleet', count: 'running' }, { to: '/chung-tu', label: 'Chứng từ', icon: 'papers', need: 'dispatch|money', count: 'papers' }, { to: '/thu-tien', label: 'Thu tiền', icon: 'money', need: 'money', count: 'unpaid' }];

export function RoadNav({ stations, at, counts }: { stations: Station[]; at: string; counts?: Counts }) {
  const box = useRef<HTMLElement>(null); const truck = useRef<HTMLSpanElement>(null); const was = useRef<number | null>(null);
  useLayoutEffect(() => {
    const nav = box.current!; const drive = () => { const on = nav.querySelector<HTMLElement>('[aria-current] > i'); const t = truck.current!; if (!on) { t.style.opacity = '0'; was.current = null; return; } const x = on.parentElement!.offsetLeft + on.offsetLeft - t.offsetWidth - 5; t.style.opacity = '1'; t.style.transition = was.current === null ? 'none' : ''; t.style.transform = `translateX(${x}px)`; t.classList.toggle('back', was.current !== null && x < was.current); was.current = x; };
    drive(); const watch = new ResizeObserver(drive); watch.observe(nav); return () => watch.disconnect();
  }, [at, stations.length]);
  return <nav className="road-nav" aria-label="Đường đi của đơn hàng" ref={box}>{stations.map((s) => { const n = s.count ? counts?.[s.count] ?? 0 : 0; return <Link key={s.to} to={s.to} aria-current={s.to === at ? 'page' : undefined}><i>{s.count ? n : <Icon name={s.icon} size={15} />}</i>{s.label}</Link>; })}<span className="road-truck" ref={truck} aria-hidden="true"><TruckPicture kind="light" fill={1} /></span></nav>;
}
