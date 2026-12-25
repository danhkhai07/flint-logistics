// The plan of a trip before it is stored: the stops with their hours, what it will cost and leave, and what stands in the way.
import { useEffect, useMemo, useState } from 'react';
import { Icon } from '../../kit/icons';
import { Rolling } from '../../kit/motion';
import { Field, Modal, MoneyInput, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, toLocalInput } from '../../shared/format';
import { can } from '../../shared/session';
import type { TripView, TryView } from '../../shared/types.gen';
import { dispatch, saveTrip, tryPlan } from './api';
import { Late, Plate, TruckPicture } from './bits';
import { useAct } from './Steps';
import { When } from './When';
import { goodsOf, kg, km, m3, near, pct, place, road } from './words';

interface Props extends PageProps { trip?: TripView; order_ids: string[]; truck_id: string; onClose: () => void; onSaved: (id: string) => void }
export function PlanSheet({ trip, order_ids, truck_id, toast, onClose, onSaved }: Props) {
  const { data: board } = useApi(dispatch); const lane = board?.lanes.find((l) => l.truck.id === truck_id); const hired = Boolean(trip?.partner || lane?.truck.partner);
  const { form, set, on } = useForm({ order_ids, driver_id: trip?.driver_id ?? '', second_id: trip?.second_id ?? '', driver_txt: trip?.driver_txt ?? '', start: trip?.status === 'ready' ? toLocalInput(trip.start_at) : '', advance: trip?.advance ?? 0, pay: null as number | null, hire: trip?.hire ?? 0, note: trip?.note ?? '' }); const { busy, act } = useAct(toast);
  useEffect(() => { if (!trip && lane && !form.driver_id && !hired) set('driver_id', lane.truck.driver_id); }, [lane?.truck.id]);
  const start_at = form.start ? new Date(form.start).toISOString() : ''; const query = tryPlan(trip?.id ?? '', { truck_id, driver_id: form.driver_id, second_id: form.second_id, order_ids: form.order_ids, start_at, hire: form.hire, pay: form.pay ?? 0 });
  const { data: found, error } = useApi(query); const [last, setLast] = useState<TryView | null>(null); useEffect(() => { if (found) setLast(found); }, [found]); const view = found ?? last; const t = view?.trip;
  const kind = lane?.truck.kind ?? trip?.kind ?? 'medium'; const plate = lane?.truck.plate ?? trip?.plate ?? ''; const drivers = board?.drivers ?? [];
  const more = useMemo(() => trip && board ? [...board.waiting].sort((a, b) => a.pickup_at < b.pickup_at ? -1 : 1) : [], [board, trip]); const [adding, setAdding] = useState(false);
  const toggle = (id: string) => set('order_ids', form.order_ids.includes(id) ? form.order_ids.filter((x) => x !== id) : [...form.order_ids, id]);
  const go = async () => { let id = trip?.id ?? ''; if (await act(async () => { id = (await saveTrip(trip?.id, { truck_id, driver_id: form.driver_id, second_id: form.second_id, driver_txt: form.driver_txt, start_at, order_ids: form.order_ids, advance: form.advance, pay: form.pay, hire: form.hire, note: form.note, rev: trip?.rev ?? 0 })).id; }, trip ? 'Đã sửa chuyến.' : `Đã xếp ${form.order_ids.length} đơn lên ${plate}.`)) onSaved(id); };
  return <Modal title={trip ? 'Sửa chuyến ' + trip.number : 'Xếp chuyến'} className="plan" wide onClose={onClose} footer={<><button className="button keep" onClick={onClose}>Thôi</button><button className="button primary" disabled={busy || !form.order_ids.length || Boolean(view?.refusal)} onClick={() => void go()}><Icon name="check" size={18} />{trip ? 'Lưu chuyến' : 'Xếp chuyến'}</button></>}>
    <div className="plan-in"><div className="plan-way">
      <div className="trip-hero"><TruckPicture kind={kind} fill={t ? t.fill : view?.refusal ? 1.1 : 0} /><div><Plate>{plate}</Plate>{t && <p className="load-say"><b>{pct(t.fill)}</b> tải<small>{kg(t.weight)} trên {kg(t.payload)}{t.filled > 0 && ` · ${m3(t.filled)}`}</small></p>}</div></div>
      {(view?.refusal || error) && <p className="form-error">{view?.refusal || error}</p>}{view?.warnings.map((w) => <p key={w} className="notice warn"><Icon name="warn" size={17} />{w}</p>)}
      {t && <ol className="stops">{t.stops.map((s) => { const o = t.orders.find((x) => x.id === s.order_id); return <li key={s.id} className={s.done_at ? 'done' : (o?.late ?? 0) > 0 && s.kind === 'drop' ? 'bad' : ''}><i><Icon name={s.done_at ? 'check' : s.kind === 'pick' ? 'up' : 'down'} size={13} /></i><div><b>{s.kind === 'pick' ? 'Lấy' : 'Giao'} · {place(s.place_id)}</b><small>{o?.number} · {o?.customer}</small></div><time>{near(s.expected)}{s.kind === 'drop' && <Late minutes={o?.late ?? 0} />}</time></li>; })}</ol>}
      {more.length > 0 && <div className="plan-more"><button type="button" className="linkish" onClick={() => setAdding(!adding)}>{adding ? 'Ẩn đơn đang chờ' : `Thêm đơn đang chờ (${more.length})`}</button>{adding && <ul>{more.map((o) => <li key={o.id}><label className="check"><input type="checkbox" checked={form.order_ids.includes(o.id)} onChange={() => toggle(o.id)} /><span><b>{road(o)}</b><small>{o.number} · {goodsOf(o)}</small></span></label></li>)}</ul>}</div>}</div>
      <div className="plan-form">
        {t && <dl className="plan-sums"><div><dt>Quãng đường</dt><dd><Rolling value={Math.round(t.km)} format={(n) => n.toLocaleString('vi-VN')} /> km<small>{t.empty_km > 0 ? `${km(t.empty_km)} chạy rỗng` : 'không chạy rỗng'}</small></dd></div><div><dt>Cước</dt><dd><Rolling value={t.freight} format={fmtMoney} /></dd></div>{can('cost') && <div className="lead"><dt>Dự kiến còn lại</dt><dd className={view!.profit < 0 ? 'text-danger' : ''}><Rolling value={view!.profit} format={fmtMoney} /><small>{hired ? 'sau tiền thuê xe' : `sau ${fmtMoney(view!.guess)} dầu, cầu đường${t.pay ? ` và ${fmtMoney(t.pay)} lương` : ''}`}</small></dd></div>}</dl>}
        <div className="form-grid">{hired ? <><Field label="Tài xế của nhà xe"><input value={form.driver_txt} onChange={on('driver_txt')} maxLength={80} placeholder="Tên, số điện thoại" /></Field><Field label="Tiền thuê xe"><MoneyInput value={form.hire} onChange={(v) => set('hire', v)} /></Field></>
          : <><Field label="Tài xế"><select value={form.driver_id} onChange={on('driver_id')}><option value="">Chọn tài xế</option>{drivers.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}</select></Field><Field label="Lái phụ"><select value={form.second_id} onChange={on('second_id')}><option value="">Không có</option>{drivers.filter((d) => d.id !== form.driver_id).map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}</select></Field></>}
          {trip?.status !== 'running' && <When label="Xuất phát" value={form.start} onChange={(v) => set('start', v)} min={toLocalInput().slice(0, 10)} empty={t ? 'Tự tính: ' + near(t.start_at) : 'Tự tính'} />}
          {!hired && <Field label="Tạm ứng cho tài xế"><MoneyInput value={form.advance} onChange={(v) => set('advance', v)} /></Field>}{!hired && can('cost') && <Field label="Lương chuyến" hint={form.pay === null ? 'Tự tính theo cước' : undefined}><MoneyInput value={form.pay ?? t?.pay ?? 0} onChange={(v) => set('pay', v)} /></Field>}
          <Field label="Ghi chú cho tài xế" wide><input value={form.note} onChange={on('note')} maxLength={300} /></Field></div></div></div>
  </Modal>;
}
