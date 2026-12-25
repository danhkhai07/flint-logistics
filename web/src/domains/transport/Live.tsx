// The opening page: every truck on the road, on the map of the country. The trips on one side, what needs a person on the other.
import { useEffect, useMemo, useState } from 'react';
import { Icon } from '../../kit/icons';
import { Rolling, useRows } from '../../kit/motion';
import { SheetPlace, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { Link, navigate, navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { Alert, LiveView, TripView } from '../../shared/types.gen';
import { live } from './api';
import { Late, NextStop, Nothing, Plate, RoadStrip, TruckPicture, wayText } from './bits';
import { boxOf, VietnamMap, type Marker } from './Map';
import { OrderSheet } from './OrderSheet';
import { TripSheet } from './TripSheet';
import { kg, near, pct, placeAt, span } from './words';

const open = (query: string) => { replaceUrl('/' + (query && '?' + query)); navigateSoft(); };
/** Where an alert leads. */
function follow(a: Alert) {
  if (a.kind === 'unplanned') navigate('/xep-xe?don=' + a.order_id); else if (a.trip_id) open('chuyen=' + a.trip_id); else if (a.kind === 'papers') navigate('/chung-tu'); else if (a.kind === 'overdue') navigate('/thu-tien?khach=' + a.customer_id);
  else if (a.kind === 'settle') navigate('/tai-xe'); else if (a.driver_id) navigate('/tai-xe?open=' + a.driver_id); else if (a.truck_id) navigate('/xe?open=' + a.truck_id); else if (a.order_id) navigate('/don?open=' + a.order_id);
}
const ICONS: Record<string, string> = { trouble: 'warn', late: 'clock', unplanned: 'load', undeparted: 'road', papers: 'papers', overdue: 'money', settle: 'money', paper: 'shield', service: 'wrench' };

export default function Live({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(live); const picked = useParam('chuyen') ?? ''; const order = useParam('don') ?? ''; const [sheet, setSheet] = useState<HTMLElement | null>(null); const [narrow, setNarrow] = useState(() => innerWidth < 1100);
  useEffect(() => { const t = setInterval(() => { if (!document.hidden) reload(); }, 30_000); return () => clearInterval(t); }, []);
  useEffect(() => { const read = () => setNarrow(innerWidth < 1100); addEventListener('resize', read); return () => removeEventListener('resize', read); }, []);
  if (!data) return <div className="live" data-wait>{error && <p className="empty">{error}</p>}</div>;
  const running = data.trips.filter((t) => t.status === 'running'); const ready = data.trips.filter((t) => t.status === 'ready'); const shown = Boolean(picked || order); const beside = shown && !narrow;
  const sheets = <>{picked && !order && <TripSheet key={picked} id={picked} config={config} toast={toast} onClose={() => open('')} onOrder={(id) => open(`chuyen=${picked}&don=${id}`)} />}{order && <OrderSheet key={order} id={order} config={config} toast={toast} onClose={() => open(picked && 'chuyen=' + picked)} />}</>;
  return <div className={'live' + (beside ? ' opened' : '')}>
    <Roads data={data} picked={picked} beside={beside} />
    <section className="live-trips" aria-label="Các chuyến đang chạy"><header><p className="hero-num"><b><Rolling value={running.length} format={String} /></b><span>xe đang trên đường<small>chở {kg(data.today.weight)} hàng</small></span></p></header>
      <Trips rows={running} picked={picked} />{ready.length > 0 && <><h2 className="part">Sắp xuất phát <span>{ready.length}</span></h2><Trips rows={ready} picked={picked} /></>}
      {!data.trips.length && <Nothing picture="calendar" title="Chưa có xe nào chạy">Xếp đơn hàng vào xe để bắt đầu một chuyến.{can('dispatch') && <><br /><Link to="/xep-xe" className="button primary">Xếp xe</Link></>}</Nothing>}</section>
    <aside className="live-side"><Today data={data} /><Alerts list={data.alerts} /></aside>
    <div className="live-sheet" ref={setSheet} />
    {shown && (narrow ? sheets : sheet && <SheetPlace.Provider value={sheet}>{sheets}</SheetPlace.Provider>)}
  </div>;
}

function Trips({ rows, picked }: { rows: TripView[]; picked: string }) {
  const ref = useRows<HTMLUListElement>();
  return <ul className="trip-cards" ref={ref}>{rows.map((t) => <li key={t.id} data-key={t.id}><button type="button" className={'trip-card' + (t.trouble || t.late > 0 ? ' bad' : '')} aria-pressed={t.id === picked} onClick={() => open(t.id === picked ? '' : 'chuyen=' + t.id)}>
    <TruckPicture kind={t.kind} fill={t.fill} /><span className="trip-top"><Plate>{t.plate}</Plate><em>{pct(t.fill)}</em></span><b className="trip-way">{wayText(t)}</b>
    {t.status === 'running' ? <><RoadStrip trip={t} /><span className="trip-next"><span><NextStop trip={t} /></span><Late minutes={t.late} /></span>{t.trouble && <span className="trip-trouble">{t.trouble}</span>}</> : <span className="trip-next"><span>{t.driver || 'Chưa có tài xế'} · chạy lúc <b>{near(t.start_at)}</b></span></span>}</button></li>)}</ul>;
}

function Today({ data: { today: d } }: { data: LiveView }) {
  return <dl className="today-figures"><div><dt>Đã giao hôm nay</dt><dd>{d.delivered}<small>{d.due > 0 ? `còn ${d.due} đơn` : 'đã hết đơn'}</small></dd></div><div className={d.delivered > d.on_time ? 'warn' : ''}><dt>Giao đúng hẹn</dt><dd>{d.delivered ? pct(d.on_time / d.delivered) : '–'}</dd></div><div><dt>Xe đang rảnh</dt><dd>{d.free}<small>trên {d.trucks} xe nhà</small></dd></div><div><dt>Chạy rỗng</dt><dd>{pct(d.empty)}<small>số km</small></dd></div></dl>;
}

function Alerts({ list }: { list: Alert[] }) {
  const [all, setAll] = useState(false); const ref = useRows<HTMLUListElement>(); const rows = all ? list : list.slice(0, 9);
  return <section className="alerts"><h2>Cần xử lý{list.length > 0 && <span>{list.length}</span>}</h2>{!list.length && <p className="muted">Không có việc nào đang chờ.</p>}
    <ul ref={ref}>{rows.map((a) => { const key = [a.kind, a.trip_id, a.order_id, a.truck_id, a.driver_id, a.customer_id, a.title].join(); return <li key={key} data-key={key}><button type="button" className={a.bad ? 'bad' : ''} onClick={() => follow(a)}><i><Icon name={ICONS[a.kind] ?? 'note'} size={18} /></i><span><b>{a.title}</b><small>{a.text}</small></span><Icon name="next" size={16} /></button></li>; })}</ul>
    {list.length > rows.length && <button type="button" className="linkish" onClick={() => setAll(true)}>Xem thêm {list.length - rows.length} việc</button>}</section>;
}

function Roads({ data, picked, beside }: { data: LiveView; picked: string; beside: boolean }) {
  const trip = data.trips.find((t) => t.id === picked); const running = data.trips.filter((t) => t.status === 'running');
  const markers = useMemo<Marker[]>(() => [...(trip ? [trip] : running).map((t): Marker => ({ id: t.id, lat: t.lat, lng: t.lng, bad: Boolean(t.trouble || t.late > 0), size: [82, 54], label: `${t.plate}, ${wayText(t)}${t.late > 0 ? ', trễ ' + span(t.late) : ''}`, node: <><TruckPicture kind={t.kind} fill={t.fill} /><Plate>{t.plate}</Plate></> })), ...(trip ? [] : parkedAt(data))], [data, picked]);
  const box = useMemo(() => trip ? boxOf([...trip.stops.flatMap((s) => placeAt(s.place_id) ?? []), ...(trip.lat ? [trip] : [])]) : null, [picked, trip?.stops.length]);
  const lines = (trip ? [trip] : running).map((t) => ({ id: t.id, passed: t.passed, ahead: t.ahead, lat: t.status === 'running' ? t.lat : undefined, lng: t.status === 'running' ? t.lng : undefined, bad: Boolean(t.trouble || t.late > 0) }));
  const seen = new Set<string>(); const stops = trip ? trip.stops.filter((s) => !seen.has(s.place_id) && seen.add(s.place_id)).map((s) => ({ place: s.place_id, text: near(s.done_at ?? s.expected), done: Boolean(s.done_at) })) : [];
  return <div className="live-map"><VietnamMap markers={markers} lines={lines} stops={stops} picked={picked} focus={box} pad={trip ? [90, 90, 70, 90] : [10, 10, 10, 10]} onPick={(id) => { if (id.startsWith('park-')) navigate('/xep-xe'); else open(id === picked && !beside ? '' : 'chuyen=' + id); }}>
    {trip && <button type="button" className="button map-back" onClick={() => open('')}><Icon name="back" size={16} />Cả nước</button>}</VietnamMap></div>;
}
/** Trucks that stand still are counted at each place. */
function parkedAt(data: LiveView): Marker[] {
  const count = new Map<string, string[]>(); for (const p of data.parked) count.set(p.place_id, [...(count.get(p.place_id) ?? []), p.plate]);
  return [...count].flatMap(([id, plates]) => { const p = placeAt(id); return p ? [{ id: 'park-' + id, lat: p.lat, lng: p.lng, small: true, size: [plates.length > 9 ? 84 : 78, 26] as [number, number], label: `${plates.length} xe đang rảnh ở ${p.name}`, node: <><b>{plates.length}</b> xe rảnh</> }] : []; });
}
