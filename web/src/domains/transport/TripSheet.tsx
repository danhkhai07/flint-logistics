// One trip: the truck and its load, every stop with what was done there, the money, and the next thing to do.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Empty, Menu, Modal, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { can } from '../../shared/session';
import type { StopView, TripView } from '../../shared/types.gen';
import { arrive, cancelTrip, releaseOrder, removeCost, reorder, settle, trip as tripOf } from './api';
import { Call, Late, Plate, RoadStrip, TruckPicture, wayText } from './bits';
import { PlanSheet } from './Plan';
import { Ask, CostForm, HandOver, Odometer, TroubleForm, useAct, type Going, type Handing } from './Steps';
import { clock, COSTS, goodsOf, kg, kindName, km, m3, near, pct, place, since, span, tellOf, TRIP_STATES } from './words';

export const goingOf = (t: TripView): Going => ({ id: t.id, number: t.number, plate: t.plate, hired: Boolean(t.partner), odometer: t.status === 'running' ? t.km_from + Math.round(t.km) : t.km_from });
export function handingOf(t: TripView, s: StopView): Handing { const o = t.orders.find((x) => x.id === s.order_id); return { trip: t.id, stop: s.id, kind: s.kind, place_id: s.place_id, order: { id: s.order_id, number: o?.number ?? '', customer: o?.customer ?? '', goods: o ? goodsOf(o) : '', cod: o?.cod ?? 0, to_contact: o?.to_contact ?? '' } }; }

type Doing = '' | 'start' | 'end' | 'stop' | 'cost' | 'trouble' | 'cancel' | 'edit' | 'settle';
export function TripSheet({ id, config, toast, onClose, onOrder }: PageProps & { id: string; onClose: () => void; onOrder: (id: string) => void }) {
  const { data: t, error } = useApi(tripOf(id), [id]); const [doing, setDoing] = useState<Doing>(''); const { busy, act } = useAct(toast); const done = () => setDoing('');
  if (doing === 'edit' && t) return <PlanSheet config={config} toast={toast} trip={t} order_ids={t.orders.map((o) => o.id)} truck_id={t.truck_id} onClose={done} onSaved={done} />;
  const drives = can('dispatch'); const next = t?.stops[t.at]; const open = t && (t.status === 'ready' || t.status === 'running'); const bad = t && (t.trouble || t.late > 0);
  const main = !t || !drives ? null : t.status === 'ready' ? <button className="button primary" onClick={() => setDoing('start')}><Icon name="road" size={18} />Xuất phát</button>
    : t.status === 'running' && !next ? <button className="button primary" onClick={() => setDoing('end')}><Icon name="check" size={18} />Kết thúc chuyến</button>
    : t.status === 'running' && next ? (next.arrived_at ? <button className="button primary" onClick={() => setDoing('stop')}><Icon name="check" size={18} />{next.kind === 'pick' ? 'Lấy hàng xong' : 'Giao xong'}</button> : <button className="button primary" disabled={busy} onClick={() => void act(() => arrive(t.id, next.id), 'Đã tới ' + place(next.place_id) + '.')}><Icon name="pin" size={18} />Đã tới {place(next.place_id)}</button>) : null;
  const footer = t && <>{open && drives && <Menu items={[{ label: 'Sửa chuyến, thêm đơn', onClick: () => setDoing('edit') }, { label: t.trouble ? 'Cập nhật sự cố' : 'Báo sự cố', onClick: () => setDoing('trouble') }, t.status === 'ready' && { label: 'Hủy chuyến', danger: true, onClick: () => setDoing('cancel') }]} />}
    {t.status === 'done' && !t.settled_at && t.driver_id && can('money') && <button className="button primary" onClick={() => setDoing('settle')}>Quyết toán với tài xế</button>}{main}</>;
  return <Modal sheet title={t ? t.number : 'Chuyến xe'} onClose={onClose} className="trip-sheet" sub={t && <span className={'state' + (bad ? ' red' : '')}>{t.trouble || TRIP_STATES[t.status]}</span>} footer={footer && (main || (open && drives) || (t?.status === 'done' && !t.settled_at)) ? footer : undefined}>
    {!t ? error && <Empty>{error}</Empty> : <div className="trip-in">
      <div className="trip-hero"><TruckPicture kind={t.kind} fill={t.fill} /><div><Plate>{t.plate}</Plate><p className="load-say"><b>{pct(t.fill)}</b> {t.status === 'running' ? 'đang trên xe' : 'tải'}<small>{kg(t.weight)} trên {kg(t.payload)}{t.filled > 0 && ` · ${m3(t.filled)}`}</small></p></div></div>
      <div className="trip-who"><span><b>{t.driver || 'Chưa có tài xế'}</b><small>{[kindName(t.kind), t.partner, t.second && 'phụ: ' + t.second].filter(Boolean).join(' · ')}</small></span><Call phone={t.driver_phone} /></div>
      <RoadStrip trip={t} />
      <p className="trip-line">{wayText(t)}<small>{km(t.km)}{t.empty_km > 0 && `, trong đó ${km(t.empty_km)} chạy rỗng`}{t.status === 'running' && (t.fresh ? ' · vị trí gửi ' + since(t.seen_at) : ' · vị trí ước tính theo giờ chạy')}</small></p>
      {t.note && <p className="notice">{t.note}</p>}
      <Stops t={t} busy={busy} onOrder={onOrder} edit={Boolean(open && drives)} act={act} />
      <Money t={t} onAdd={() => setDoing('cost')} onRemove={(cost) => void act(() => removeCost(cost), 'Đã xóa chi phí.')} />
      <Story events={t.events} /></div>}
    {t && doing === 'start' && <Odometer trip={goingOf(t)} toast={toast} onClose={done} />}{t && doing === 'end' && <Odometer end trip={goingOf(t)} toast={toast} onClose={done} />}
    {t && next && doing === 'stop' && <HandOver of={handingOf(t, next)} toast={toast} onClose={done} />}{t && doing === 'cost' && <CostForm trip={t.id} toast={toast} onClose={done} />}
    {t && doing === 'trouble' && <TroubleForm trip={t.id} order={t.orders.find((o) => o.trouble)?.id ?? ''} now={t.trouble} words={config.fleet.troubles} toast={toast} onClose={done} />}
    {t && doing === 'cancel' && <Ask title={'Hủy chuyến ' + t.number + '?'} danger go="Hủy chuyến" busy={busy} onClose={done} onGo={() => void act(() => cancelTrip(t.id), 'Đã hủy chuyến, các đơn trở lại chờ xếp xe.').then((ok) => { if (ok) onClose(); })}><p>{t.orders.length} đơn trong chuyến sẽ trở lại danh sách chờ xếp xe.</p></Ask>}
    {t && doing === 'settle' && <Settle t={t} busy={busy} onClose={done} onGo={() => void act(() => settle(t.id), 'Đã quyết toán ' + t.number + '.').then((ok) => { if (ok) done(); })} />}
  </Modal>;
}

export function Settle({ t, busy, onClose, onGo }: { t: TripView; busy: boolean; onClose: () => void; onGo: () => void }) {
  const b = t.balance; if (!b) return null;
  return <Ask title={'Quyết toán ' + t.number} go="Xong, đã quyết toán" busy={busy} onClose={onClose} onGo={onGo}><p><b>{t.driver}</b><small>{t.plate} · {wayText(t)}</small></p><BalanceView t={t} /></Ask>;
}
function BalanceView({ t }: { t: TripView }) {
  const b = t.balance; if (!b) return null;
  return <dl className="totals"><div><dt>Đã tạm ứng</dt><dd>{fmtMoney(b.advance)}</dd></div>{b.collected > 0 && <div><dt>Thu hộ khách</dt><dd>{fmtMoney(b.collected)}</dd></div>}<div><dt>Tài xế đã chi</dt><dd>−{fmtMoney(b.spent)}</dd></div><div className="strong"><dt>{b.due >= 0 ? 'Tài xế nộp lại' : 'Trả thêm cho tài xế'}</dt><dd>{fmtMoney(Math.abs(b.due))} ₫</dd></div></dl>;
}

function Stops({ t, edit, busy, act, onOrder }: { t: TripView; edit: boolean; busy: boolean; act: ReturnType<typeof useAct>['act']; onOrder: (id: string) => void }) {
  const [order, setOrder] = useState(false); const swap = (i: number) => { const ids = t.stops.map((s) => s.id); [ids[i - 1], ids[i]] = [ids[i]!, ids[i - 1]!]; void act(() => reorder(t.id, ids)); };
  const first = t.stops.findIndex((s) => !s.done_at);
  return <section className="sheet-part"><header><h3>Lộ trình</h3>{edit && t.stops.length - first > 2 && <button type="button" className="linkish" onClick={() => setOrder(!order)}>{order ? 'Xong' : 'Đổi thứ tự'}</button>}</header><ol className="stops">{t.stops.map((s, i) => {
    const o = t.orders.find((x) => x.id === s.order_id); const here = i === t.at && t.status === 'running'; const late = s.kind === 'drop' ? o?.late ?? 0 : 0;
    return <li key={s.id} className={(s.done_at ? 'done' : here ? 'here' : '') + (late > 0 && !s.done_at ? ' bad' : '')}><i>{s.done_at ? <Icon name="check" size={13} /> : s.kind === 'pick' ? <Icon name="up" size={13} /> : <Icon name="down" size={13} />}</i>
      <div><b>{s.kind === 'pick' ? 'Lấy' : 'Giao'} · {place(s.place_id)}</b>{o && <button type="button" className="linkish" onClick={() => onOrder(o.id)}>{o.number} · {o.customer}</button>}{o && <small>{goodsOf(o)}{s.kind === 'drop' && o.cod > 0 && ` · thu hộ ${fmtMoney(o.cod)} ₫`}</small>}{o?.trouble && s.kind === 'drop' && <small className="text-danger">{o.trouble}</small>}{edit && order && o?.status === 'planned' && t.orders.length > 1 && s.kind === 'pick' && <button type="button" className="linkish text-danger" disabled={busy} onClick={() => void act(() => releaseOrder(o.id), `Đã bỏ ${o.number} khỏi chuyến.`)}>Bỏ khỏi chuyến</button>}</div>
      {order && i > first && !s.done_at ? <button type="button" className="icon-btn" aria-label={'Đưa ' + place(s.place_id) + ' lên trước'} disabled={busy} onClick={() => swap(i)}><Icon name="up" size={18} /></button> : <time>{s.done_at ? clock(s.done_at) : near(s.expected)}{late > 0 && <Late minutes={late} />}{!s.done_at && s.arrived_at && <small>tới {clock(s.arrived_at)}</small>}</time>}</li>; })}</ol></section>;
}

function Money({ t, onAdd, onRemove }: { t: TripView; onAdd: () => void; onRemove: (id: string) => void }) {
  const mayAdd = can('dispatch|money') && t.status !== 'cancelled' && !t.settled_at; const r = t.result; if (!t.costs.length && !mayAdd && !r) return null;
  return <section className="sheet-part"><header><h3>Tiền của chuyến</h3>{mayAdd && <button type="button" className="linkish" onClick={onAdd}>Ghi chi phí</button>}</header>
    {t.costs.length > 0 && <ul className="costs">{t.costs.map((c) => <li key={c.id}><i><Icon name={c.kind} size={17} /></i><span>{COSTS[c.kind]}{c.litres > 0 && ` ${c.litres.toLocaleString('vi-VN')} lít`}<small>{[c.by_driver ? 'tài xế trả' : 'công ty trả', c.note].filter(Boolean).join(' · ')}</small></span><b>{fmtMoney(c.amount)}</b>{mayAdd && <button type="button" className="icon-btn" aria-label={'Xóa ' + COSTS[c.kind]} onClick={() => onRemove(c.id)}><Icon name="close" size={14} /></button>}</li>)}</ul>}
    {can('cost') && r ? <dl className="totals"><div><dt>Cước</dt><dd>{fmtMoney(r.freight)}</dd></div>{r.trip_costs > 0 && <div><dt>Chi phí đã ghi</dt><dd>−{fmtMoney(r.trip_costs)}</dd></div>}{r.driver_pay > 0 && <div><dt>Lương chuyến</dt><dd>−{fmtMoney(r.driver_pay)}</dd></div>}{r.hire_cost > 0 && <div><dt>Thuê xe ngoài</dt><dd>−{fmtMoney(r.hire_cost)}</dd></div>}<div className="strong"><dt>{t.status === 'done' ? 'Lãi' : 'Còn lại đến lúc này'}</dt><dd className={r.profit < 0 ? 'text-danger' : ''}>{fmtMoney(r.profit)} ₫</dd></div></dl> : <dl className="totals"><div><dt>Cước</dt><dd>{fmtMoney(t.freight)} ₫</dd></div></dl>}
    {t.status === 'done' && t.balance && t.driver_id && <div className="balance"><h4>Quyết toán với tài xế{t.settled_at && <span className="state">xong {near(t.settled_at)}</span>}</h4><BalanceView t={t} /></div>}</section>;
}

export function Story({ events }: { events: TripView['events'] }) {
  const [all, setAll] = useState(false); if (!events?.length) return null; const list = [...events].reverse(); const shown = all ? list : list.slice(0, 4);
  return <section className="sheet-part"><header><h3>Diễn biến</h3></header><ul className="story">{shown.map((e) => <li key={e.id} className={e.kind === 'trouble' ? 'bad' : ''}><time>{near(e.at)}</time><span>{tellOf(e)}{e.by && <small>{e.by}</small>}</span></li>)}</ul>{list.length > shown.length && <button type="button" className="linkish" onClick={() => setAll(true)}>Xem đủ {list.length} dòng</button>}</section>;
}
export const lateSay = (minutes: number) => minutes > 0 ? 'trễ ' + span(minutes) : 'đúng giờ';
