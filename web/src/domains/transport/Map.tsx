// The map: Vietnam drawn from its outline, the roads the trucks are on, and the trucks themselves. It needs no map service and works without internet.
import { memo, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type PointerEvent, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { calm } from '../../kit/motion';
import { at, ISLANDS, LAND, WHOLE } from './vietnam';
import { placeAt, placeList, roadList } from './words';

type Point = [x: number, y: number];
export interface Box { x: number; y: number; w: number; h: number }
export interface Marker { id: string; lat: number; lng: number; node: ReactNode; label: string; bad?: boolean; small?: boolean; size: [w: number, h: number] }
export interface Line { id: string; passed: string[]; ahead: string[]; lat?: number; lng?: number; bad?: boolean }
export interface Stop { place: string; text: string; done?: boolean }

const spot = (id: string): Point | null => { const p = placeAt(id); return p ? at(p.lat, p.lng) : null; };
const points = (ids: string[]) => ids.map(spot).filter((p): p is Point => p !== null);
const path = (list: Point[]) => list.length > 1 ? 'M' + list.map((p) => p.map((v) => v.toFixed(1)).join(' ')).join('L') : '';
/** The box around some places, with room around it. */
export function boxOf(list: { lat: number; lng: number }[], least = 130): Box | null {
  if (!list.length) return null; const xy = list.map((p) => at(p.lat, p.lng)); const xs = xy.map((p) => p[0]); const ys = xy.map((p) => p[1]);
  const [x1, x2, y1, y2] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)]; const w = Math.max(least, x2 - x1); const h = Math.max(least, y2 - y1);
  return { x: (x1 + x2 - w) / 2, y: (y1 + y2 - h) / 2, w, h };
}

const CITIES = ['hanoi', 'haiphong', 'vinh', 'danang', 'quynhon', 'nhatrang', 'hcm', 'cantho', 'camau'];
const Country = memo(function Country() {
  const roads = roadList().map(([a = '', b = '']) => path(points([a, b]))).join('');
  return <><path className="land" d={LAND} /><path className="roads" d={roads} />{ISLANDS.map((g) => g.at.map(([lat, lng]) => { const [x, y] = at(lat, lng); return <circle key={lat + '-' + lng} className="isle" cx={x} cy={y} r="4.500" />; }))}</>;
});

interface View { x: number; y: number; k: number } // the point in the middle, and how many pixels one unit takes
interface Props { markers: Marker[]; lines: Line[]; stops?: Stop[]; picked?: string; onPick?: (id: string) => void; focus?: Box | null; pad?: [top: number, right: number, bottom: number, left: number]; plain?: boolean; children?: ReactNode }
export function VietnamMap({ markers, lines, stops = [], picked, onPick, focus, pad = [24, 24, 24, 24], plain, children }: Props) {
  const box = useRef<HTMLDivElement>(null); const [size, setSize] = useState<Point>([0, 0]); const [view, setView] = useState<View | null>(null); const now = useRef<View | null>(null); const run = useRef(0);
  const put = useCallback((v: View) => { now.current = v; setView(v); }, []);
  const fit = (b: Box): View => { const [w, h] = size; const [t, r, bo, l] = pad; const k = Math.min(5, Math.min((w - l - r) / b.w, (h - t - bo) / b.h)); return { k, x: b.x + b.w / 2 - (l - r) / 2 / k, y: b.y + b.h / 2 - (t - bo) / 2 / k }; };
  const go = useCallback((to: View, ms = 700) => {
    cancelAnimationFrame(run.current); const from = now.current; if (!from || calm() || document.hidden) { put(to); return; }
    const start = performance.now(); const step = (t: number) => { const s = Math.min(1, (t - start) / ms); const e = 1 - (1 - s) ** 3; const k = from.k * (to.k / from.k) ** e; put({ k, x: from.x + (to.x - from.x) * e, y: from.y + (to.y - from.y) * e }); if (s < 1) run.current = requestAnimationFrame(step); };
    run.current = requestAnimationFrame(step);
  }, [put]);
  useLayoutEffect(() => { const el = box.current!; const read = () => setSize([el.clientWidth, el.clientHeight]); read(); const watch = new ResizeObserver(read); watch.observe(el); return () => { watch.disconnect(); cancelAnimationFrame(run.current); }; }, []);
  const home = focus ?? WHOLE; const key = [home.x, home.y, home.w, home.h].map(Math.round).join(); const wide = size[0]; const high = size[1];
  const settled = useRef(''); useLayoutEffect(() => { if (!wide) return; const same = settled.current === '' || settled.current === key; settled.current = key; const to = fit(home); if (same) put(to); else go(to); }, [key, wide, high]);

  const zoom = useCallback((by: number, px?: number, py?: number, ms = 220) => {
    const v = now.current; const el = box.current; if (!v || !el) return; const k = Math.min(6, Math.max(.28, v.k * by)); const dx = (px ?? el.clientWidth / 2) - el.clientWidth / 2; const dy = (py ?? el.clientHeight / 2) - el.clientHeight / 2;
    const to = { k, x: v.x + dx / v.k - dx / k, y: v.y + dy / v.k - dy / k }; if (ms) go(to, ms); else { cancelAnimationFrame(run.current); put(to); }
  }, [go, put]);
  useEffect(() => { const el = box.current!; const wheel = (e: WheelEvent) => { e.preventDefault(); const r = el.getBoundingClientRect(); zoom(Math.exp(-e.deltaY * (e.ctrlKey ? .01 : .0016)), e.clientX - r.left, e.clientY - r.top, 0); }; el.addEventListener('wheel', wheel, { passive: false }); return () => el.removeEventListener('wheel', wheel); }, [zoom]);

  // One finger or the mouse moves the map, two fingers bring it nearer.
  const held = useRef(new Map<number, Point>()); const moved = useRef(false);
  const down = (e: PointerEvent) => { if ((e.target as Element).closest('.map-tools')) return; held.current.set(e.pointerId, [e.clientX, e.clientY]); if (held.current.size === 1) moved.current = false; };
  const move = (e: PointerEvent) => {
    const was = held.current.get(e.pointerId); const v = now.current; if (!was || !v) return; const dx = e.clientX - was[0]; const dy = e.clientY - was[1]; if (!moved.current && Math.hypot(dx, dy) < 5) return;
    if (!moved.current) { moved.current = true; box.current!.setPointerCapture(e.pointerId); } cancelAnimationFrame(run.current);
    const other = [...held.current].find(([id]) => id !== e.pointerId)?.[1]; const r = box.current!.getBoundingClientRect(); held.current.set(e.pointerId, [e.clientX, e.clientY]);
    if (other) { const gap = Math.hypot(was[0] - other[0], was[1] - other[1]) || 1; zoom(Math.hypot(e.clientX - other[0], e.clientY - other[1]) / gap, (e.clientX + other[0]) / 2 - r.left, (e.clientY + other[1]) / 2 - r.top, 0); return; }
    put({ ...v, x: v.x - dx / v.k, y: v.y - dy / v.k });
  };
  const up = (e: PointerEvent) => held.current.delete(e.pointerId);

  const px = view && ((p: Point): Point => [(p[0] - view.x) * view.k + wide / 2, (p[1] - view.y) * view.k + high / 2]);
  const placed = useMemo(() => px ? spread(markers.map((m) => ({ ...m, at: px(at(m.lat, m.lng)) })), picked, wide, high) : [], [markers, picked, view, wide, high]);
  const names = view && !plain && (view.k > 1.15 ? placeList().map((p) => p.id) : view.k > .62 ? [...CITIES, 'dalat', 'buonmathuot', 'hue', 'thanhhoa', 'phanthiet', 'langson'] : CITIES); const stopped = new Set(stops.map((s) => s.place));
  return <div className={'map' + (picked ? ' has-picked' : '')} ref={box} onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} onClickCapture={(e) => { if (moved.current) { e.stopPropagation(); e.preventDefault(); moved.current = false; } }}>
    {view && px && <>
      <svg width={wide} height={high} aria-hidden="true"><g transform={`translate(${wide / 2 - view.x * view.k} ${high / 2 - view.y * view.k}) scale(${view.k})`}><Country />
        {[...lines].sort((a, b) => Number(a.id === picked) - Number(b.id === picked)).map((l) => { const here = l.lat !== undefined && l.lng !== undefined ? [at(l.lat, l.lng)] : []; return <g key={l.id} className={'way' + (l.id === picked ? ' on' : '') + (l.bad ? ' bad' : '')}><path className="ahead" d={path([...here, ...points(l.ahead)])} /><path className="passed" d={path([...points(l.passed), ...here])} /></g>; })}</g>
        {placed.map((m) => m.far && <line key={m.id} className="lead-line" x1={m.at[0]} y1={m.at[1]} x2={m.x + m.size[0] / 2} y2={m.y + m.size[1] / 2} />)}
        {placed.map((m) => <circle key={m.id} className={'here' + (m.bad ? ' bad' : '')} cx={m.at[0]} cy={m.at[1]} r={m.small ? 3 : 4.5} />)}</svg>
      {names && names.map((id) => { const p = spot(id); if (!p || stopped.has(id)) return null; const [x, y] = px(p); return <span key={id} className="city" style={{ transform: `translate(${x}px, ${y}px)` }}><i />{placeAt(id)?.name}</span>; })}
      {!plain && ISLANDS.map((g) => { const [x, y] = px(at(...g.label)); return <span key={g.name} className="isles" style={{ transform: `translate(${x}px, ${y}px)` }}>{g.name}</span>; })}
      {stops.map((s, i) => { const p = spot(s.place); if (!p) return null; const [x, y] = px(p); return <span key={i} className={'map-stop' + (s.done ? ' done' : '')} style={{ transform: `translate(${x}px, ${y}px)` }}><i>{s.done ? <Icon name="check" size={13} /> : i + 1}</i><b>{placeAt(s.place)?.name}</b>{s.text && <em>{s.text}</em>}</span>; })}
      {placed.map((m) => <button key={m.id} type="button" className={'mark' + (m.bad ? ' bad' : '') + (m.id === picked ? ' on' : '') + (m.small ? ' small' : '')} aria-label={m.label} style={{ width: m.size[0], height: m.size[1], transform: `translate(${m.x}px, ${m.y}px)` }} onClick={() => onPick?.(m.id)}>{m.node}</button>)}</>}
    {children}
    <div className="map-tools"><button type="button" aria-label="Lại gần" onClick={() => zoom(1.6)}><Icon name="plus" size={18} /></button><button type="button" aria-label="Ra xa" onClick={() => zoom(1 / 1.6)}><Icon name="minus" size={18} /></button><button type="button" aria-label="Xem vừa khung" onClick={() => go(fit(home))}><Icon name="whole" size={18} /></button></div>
  </div>;
}

// Trucks near each other step aside, so every one can be read and pressed. A thin line leads to where it really is.
type Set = Marker & { at: Point };
const AROUND: Point[] = [[1, 0], [-1, 0], [0, -1], [0, 1], [.8, -.7], [-.8, -.7], [.8, .7], [-.8, .7]];
function spread(list: Set[], picked: string | undefined, wide: number, high: number) {
  const done: (Set & { x: number; y: number; far: boolean })[] = []; const hits = (x: number, y: number, w: number, h: number) => done.some((d) => x < d.x + d.size[0] + 3 && x + w + 3 > d.x && y < d.y + d.size[1] + 3 && y + h + 3 > d.y);
  const rank = (m: Set) => (m.id === picked ? 4 : 0) + (m.small ? 0 : 2) + (m.bad ? 1 : 0);
  for (const m of [...list].sort((a, b) => rank(b) - rank(a) || a.at[1] - b.at[1])) {
    const [w, h] = m.size; let best: Point | null = null;
    for (let ring = 0; ring < 7 && !best; ring += 1) for (const [dx, dy] of AROUND) {
      const x = m.at[0] - w / 2 + dx * (w / 2 + 12 + ring * 34); const y = m.at[1] - h / 2 + dy * (h / 2 + 12 + ring * 26);
      const inside = m.at[0] < 0 || m.at[0] > wide || m.at[1] < 0 || m.at[1] > high || (x > 4 && y > 4 && x + w < wide - 4 && y + h < high - 4); if (inside && !hits(x, y, w, h)) { best = [x, y]; break; }
    }
    const [x, y] = best ?? [m.at[0] - w / 2, m.at[1] - h - 12]; done.push({ ...m, x, y, far: true });
  }
  return done.reverse();
}
