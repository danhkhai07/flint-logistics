// Loading: the orders that wait on one side, every truck with its next two days on the other. Choose orders and the trucks that suit them come first; drop them on a truck and the trip is there.
import { useEffect, useMemo, useState, type DragEvent } from 'react';
import { Icon } from '../../kit/icons';
import { useRows } from '../../kit/motion';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, normalize } from '../../shared/format';
import { Link, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { DispatchView, Lane, OrderView, TripView, TruckFit } from '../../shared/types.gen';
import { dispatch, tryPlan } from './api';
import { Nothing, Plate, TruckPicture, vars, wayText } from './bits';
import { OrderSheet } from './OrderSheet';
import { PlanSheet } from './Plan';
import { TripSheet } from './TripSheet';
import { goodsOf, hoursFrom, kg, kindName, KINDS, m3, near, pct, place, road } from './words';

const BACK = 6; const AHEAD = 48; const ALL = BACK + AHEAD; // hours on the line of a truck
const share = (h: number) => Math.min(100, Math.max(0, (h + BACK) / ALL * 100));
const tooLate = (o: OrderView) => hoursFrom(o.pickup_at) < 0;

export default function Dispatch({ config, toast }: PageProps) {
  const { data, error } = useApi(dispatch); const asked = useParam('don'); const [picked, setPicked] = useState<string[]>(asked ? [asked] : []); const [over, setOver] = useState(''); const [plan, setPlan] = useState(''); const [trip, setTrip] = useState(''); const [order, setOrder] = useState(''); const [q, setQ] = useState(''); const [step, setStep] = useState<'orders' | 'trucks'>('orders');
  useEffect(() => { if (asked) replaceUrl('/xep-xe'); }, []); const waiting = data?.waiting ?? []; const chosen = waiting.filter((o) => picked.includes(o.id)); const ids = chosen.map((o) => o.id);
  const { data: fits } = useApi(ids.length ? tryPlan('', { truck_id: '', driver_id: '', second_id: '', order_ids: ids, start_at: '', hire: 0, pay: 0 }) : null, [ids.join()]);
  const lanes = useMemo(() => sorted(data, ids.length ? fits?.trucks : undefined), [data, fits, ids.length]);
  if (!data) return <>{<PageHead title="Xếp xe" />}<div className="home-wait" data-wait>{error ? <p className="empty">{error}</p> : <><i /><i /></>}</div></>;
  const toggle = (id: string) => setPicked((l) => l.includes(id) ? l.filter((x) => x !== id) : [...l, id]);
  const shown = waiting.filter((o) => !q || normalize([o.number, o.customer, o.goods, place(o.from_id), place(o.to_id)].join(' ')).includes(normalize(q)));
  const weight = chosen.reduce((n, o) => n + o.weight, 0); const volume = chosen.reduce((n, o) => n + o.volume, 0); const drop = (truck: string) => { setOver(''); if (ids.length) setPlan(truck); };
  return <div className={'dispatch step-' + step}><PageHead title="Xếp xe" sub={waiting.length ? `${waiting.length} đơn đang chờ xe, ${data.lanes.filter((l) => !l.free_at && !l.stop).length} xe đang rảnh` : 'Mọi đơn đều đã có xe'}>{can('orders') && <Link className="button" to="/don/moi"><Icon name="plus" size={18} />Tạo đơn</Link>}</PageHead>
    <div className="dispatch-in"><section className="pool" aria-label="Đơn chờ xe"><header><h2>Chờ xe <span>{waiting.length}</span></h2>{waiting.length > 5 && <input type="search" placeholder="Tìm đơn, nơi đến…" aria-label="Tìm đơn" value={q} onChange={(e) => setQ(e.target.value)} />}</header>
        {waiting.length ? <Pool rows={shown} picked={ids} onToggle={toggle} onOpen={setOrder} onDrag={(id) => { if (!ids.includes(id)) setPicked([id]); }} onEnd={() => setOver('')} /> : <Nothing picture="boxes" title="Không còn đơn nào chờ">Đơn mới tạo sẽ hiện ở đây.</Nothing>}</section>
      <section className="fleet-lanes" aria-label="Các xe"><header className="lane-head">{ids.length ? <div className="chosen"><button type="button" className="icon-btn phone-only" aria-label="Quay lại" onClick={() => setStep('orders')}><Icon name="back" size={18} /></button><span><b>{ids.length} đơn, {kg(weight)}</b><small>{volume > 0 && m3(volume) + ' · '}{fits ? (fits.trucks.length ? `${fits.trucks.length} xe chở được, xe hợp nhất ở trên` : 'chưa xe nào chở được, thử bớt đơn') : 'đang tìm xe…'}</small></span><button type="button" className="linkish" onClick={() => { setPicked([]); setStep('orders'); }}>Bỏ chọn</button></div> : <p className="muted">Chọn đơn bên trái để xem xe nào hợp, hoặc kéo đơn thả vào xe.</p>}<Hours /></header>
        <Lanes lanes={lanes} fits={ids.length ? fits?.trucks : undefined} choosing={ids.length > 0} over={over} setOver={setOver} onDrop={drop} onTrip={setTrip} onBack={(l) => setPicked(l.back)} /></section></div>
    {ids.length > 0 && step === 'orders' && <div className="pick-bar phone-only"><span><b>{ids.length} đơn</b> {kg(weight)}</span><button type="button" className="button primary" onClick={() => { setStep('trucks'); scrollTo(0, 0); }}>Chọn xe<Icon name="next" size={16} /></button></div>}
    {plan && <PlanSheet config={config} toast={toast} order_ids={ids} truck_id={plan} onClose={() => setPlan('')} onSaved={() => { setPlan(''); setPicked([]); setStep('orders'); }} />}
    {trip && <TripSheet id={trip} config={config} toast={toast} onClose={() => setTrip('')} onOrder={setOrder} />}{order && <OrderSheet id={order} config={config} toast={toast} onClose={() => setOrder('')} />}</div>;
}

/** The trucks that can take what is chosen come first, in the order the server gives them; the rest stays as it was. */
function sorted(data: DispatchView | null, fits?: TruckFit[]) {
  if (!data) return []; const rank = new Map(fits?.map((f, i) => [f.truck_id, i])); const kinds = Object.keys(KINDS); const base = [...data.lanes].sort((a, b) => Number(Boolean(a.truck.partner)) - Number(Boolean(b.truck.partner)) || kinds.indexOf(b.truck.kind) - kinds.indexOf(a.truck.kind) || a.truck.plate.localeCompare(b.truck.plate));
  return fits ? base.sort((a, b) => (rank.get(a.truck.id) ?? 99) - (rank.get(b.truck.id) ?? 99)) : base;
}

function Pool({ rows, picked, onToggle, onOpen, onDrag, onEnd }: { rows: OrderView[]; picked: string[]; onToggle: (id: string) => void; onOpen: (id: string) => void; onDrag: (id: string) => void; onEnd: () => void }) {
  const ref = useRows<HTMLUListElement>(); const start = (e: DragEvent, o: OrderView) => { e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', o.number); onDrag(o.id); };
  return <ul className="pool-list" ref={ref}>{[...rows].sort((a, b) => a.pickup_at < b.pickup_at ? -1 : 1).map((o) => <li key={o.id} data-key={o.id}><div className={'load-card' + (tooLate(o) ? ' bad' : '')} role="button" tabIndex={0} aria-pressed={picked.includes(o.id)} draggable onDragStart={(e) => start(e, o)} onDragEnd={onEnd} onClick={() => onToggle(o.id)} onKeyDown={(e) => { if (e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ')) { e.preventDefault(); onToggle(o.id); } }}>
    <span className="load-check"><Icon name="check" size={14} /></span><b>{road(o)}</b><span className="load-kg">{kg(o.weight)}</span><small>{o.customer} · {goodsOf({ ...o, weight: 0 }).replace(/ · 0 kg$/, '')}</small><span className="load-when">Lấy <b className={tooLate(o) ? 'late' : ''}>{near(o.pickup_at)}</b>, giao trước {near(o.deliver_by)}</span><button type="button" className="linkish" onClick={(e) => { e.stopPropagation(); onOpen(o.id); }}>{o.number}</button></div></li>)}</ul>;
}

function Hours() {
  const now = new Date(); const marks = Array.from({ length: ALL }, (_, i) => new Date(now.getFullYear(), now.getMonth(), now.getDate(), now.getHours() - BACK + 1 + i)).filter((d) => d.getHours() % 12 === 0);
  return <div className="hours" aria-hidden="true">{marks.map((d) => <span key={d.getTime()} className={d.getHours() === 0 ? 'day' : ''} style={{ left: share(hoursFrom(d.toISOString())) + '%' }}>{d.getHours() === 0 ? String(d.getDate()).padStart(2, '0') + '/' + String(d.getMonth() + 1).padStart(2, '0') : '12h'}</span>)}<b style={{ left: share(0) + '%' }}>bây giờ</b></div>;
}

interface LanesProps { lanes: Lane[]; fits?: TruckFit[]; choosing: boolean; over: string; setOver: (id: string) => void; onDrop: (truck: string) => void; onTrip: (id: string) => void; onBack: (lane: Lane) => void }
function Lanes({ lanes, fits, choosing, over, setOver, onDrop, onTrip, onBack }: LanesProps) {
  const ref = useRows<HTMLUListElement>();
  return <ul className="lanes" ref={ref}>{lanes.map((l, i) => {
    const t = l.truck; const fit = fits?.find((f) => f.truck_id === t.id); const running = l.trips.find((x) => x.status === 'running'); const away = choosing && fits && !fit;
    return <li key={t.id} data-key={t.id} className={'lane' + (over === t.id ? ' over' : '') + (away ? ' away' : '') + (fit && i === 0 ? ' best' : '')} onDragOver={(e) => { if (!l.stop) { e.preventDefault(); if (over !== t.id) setOver(t.id); } }} onDragLeave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node)) setOver(''); }} onDrop={(e) => { e.preventDefault(); onDrop(t.id); }}>
      <div className="lane-truck"><TruckPicture kind={t.kind} fill={fit ? fit.fill : running?.fill ?? 0} /><span><Plate>{t.plate}</Plate><small>{t.partner || l.driver || 'Chưa có tài xế'}</small><small>{kindName(t.kind)} {kg(t.payload)}</small></span></div>
      <div className="lane-line"><i className="now" style={{ left: share(0) + '%' }} />{l.trips.map((x) => <Bar key={x.id} t={x} onOpen={() => onTrip(x.id)} />)}{!choosing && l.back.length > 0 && <button type="button" className="way-back" style={{ left: share(l.free_at ? hoursFrom(l.free_at) : 0) + '%' }} onClick={() => onBack(l)}>{l.back.length} đơn chiều về</button>}</div>
      <div className="lane-end">{l.stop ? <p className="text-danger small">{l.stop}</p> : fit ? <><button type="button" className={'button' + (i === 0 ? ' primary' : '')} onClick={() => onDrop(t.id)}>Xếp vào xe này</button><small>đầy <b>{pct(fit.fill)}</b>{fit.empty > 0 ? `, chạy rỗng ${Math.round(fit.empty)} km` : ', xe ở ngay chỗ lấy hàng'}</small></> : <p>{l.free_at ? <>Rảnh <b>{near(l.free_at)}</b></> : <b>Đang rảnh</b>}<small>ở {place(l.place)}</small></p>}</div></li>;
  })}</ul>;
}
function Bar({ t, onOpen }: { t: TripView; onOpen: () => void }) {
  const from = hoursFrom(t.started_at ?? t.start_at); const to = hoursFrom(t.status === 'done' ? t.ended_at ?? t.end_at : t.eta || t.end_at); if (to < -BACK || from > AHEAD) return null; const left = share(from); const width = Math.max(2.5, share(to) - left); const bad = t.trouble || t.late > 0;
  return <button type="button" className={`trip-bar ${t.status}` + (bad ? ' bad' : '') + (width < 9 ? ' tight' : '')} aria-label={t.number + ' ' + wayText(t)} style={vars({ left: left + '%', width: width + '%' })} title={`${t.number} · ${wayText(t)} · ${kg(t.weight)}${can('cost') ? ' · ' + fmtMoney(t.freight) + ' ₫' : ''}`} onClick={onOpen}>{width >= 9 && <span>{wayText(t)}</span>}</button>;
}
