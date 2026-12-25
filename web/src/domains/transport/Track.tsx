// What a customer sees who opens the link of an order: where the goods are and when they arrive. No account, no prices.
import { Waiting } from '../../kit/Waiting';
import { useEffect } from 'react';
import { Icon } from '../../kit/icons';
import { useApi } from '../../shared/api';
import type { TrackView } from '../../shared/types.gen';
import { track } from './api';
import { Call, Plate, TruckPicture } from './bits';
import { asset } from '../../shared/site';
import { boxOf, VietnamMap } from './Map';
import { kg, near, place, placeAt } from './words';

const say = (t: TrackView): [big: string, small: string] => t.status === 'delivered' ? ['Đã giao xong', `${near(t.delivered_at)}${t.receiver ? ', người nhận: ' + t.receiver : ''}`] : t.status === 'cancelled' ? ['Đơn đã hủy', ''] : t.status === 'moving' ? [near(t.eta || t.deliver_by), 'dự kiến giao tới ' + place(t.to_id)] : t.status === 'planned' ? [near(t.eta || t.deliver_by), 'dự kiến giao, xe sẽ tới lấy hàng lúc ' + near(t.pickup_at)] : ['Đang chờ xe', 'hẹn lấy hàng ' + near(t.pickup_at)];
export function Track({ code }: { code: string }) {
  const { data: t, error, reload } = useApi(track(code), [code]); useEffect(() => { const x = setInterval(() => { if (!document.hidden) reload(); }, 60_000); return () => clearInterval(x); }, []);
  if (!t) return error ? <div className="guest-none"><img src={asset('/things/boxes.webp')} alt="" /><h1>Không tìm thấy đơn này</h1><p className="muted">{error}</p></div> : <div data-wait><Waiting /></div>;
  const [big, small] = say(t); const on = t.status === 'moving' && t.lat !== 0; const cut = Math.max(0, t.road.findIndex((_, i) => i >= t.along * (t.road.length - 1))); const steps: [string, string | null][] = [['Nhận đơn', t.created_at], ['Đã có xe', t.planned_at || null], ['Lấy hàng', t.loaded_at], ['Giao xong', t.delivered_at]]; const ends = [t.from_id, t.to_id, ...t.road].flatMap((id) => placeAt(id) ?? []);
  return <div className="track"><header><b>{t.company}</b><Call phone={t.phone} label="Gọi nhà xe" /></header>
    <section className="track-map"><VietnamMap plain markers={on ? [{ id: 'truck', lat: t.lat, lng: t.lng, size: [88, 56], label: 'Xe đang ở đây', node: <><TruckPicture kind={t.kind} fill={t.status === 'moving' ? 1 : 0} /><Plate>{t.plate}</Plate></> }] : []} lines={t.road.length > 1 ? [{ id: 'way', passed: t.status === 'delivered' ? t.road : on ? t.road.slice(0, Math.max(1, cut)) : [], ahead: t.status === 'delivered' ? [] : on ? t.road.slice(cut) : t.road, lat: on ? t.lat : undefined, lng: on ? t.lng : undefined }] : []} stops={[{ place: t.from_id, text: '', done: Boolean(t.loaded_at) }, ...(t.to_id === t.from_id ? [] : [{ place: t.to_id, text: '', done: t.status === 'delivered' }])]} focus={boxOf(ends)} pad={[110, 90, 60, 90]} /></section>
    <section className="track-card"><p className="track-big"><b>{big}</b><span>{small}</span></p>{t.status !== 'cancelled' && <ol className="milestones">{steps.map(([label, at]) => <li key={label} className={at ? 'done' : ''}><i />{label}<small>{at ? near(at) : ''}</small></li>)}</ol>}
      {t.plate && t.status !== 'delivered' && t.status !== 'cancelled' && <div className="track-truck"><TruckPicture kind={t.kind} fill={t.status === 'moving' ? 1 : 0} /><span><Plate>{t.plate}</Plate><small>{t.driver}</small></span><Call phone={t.call} label="Gọi tài xế" /></div>}
      <div className="track-way"><span><small>Từ</small><b>{place(t.from_id)}</b></span><Icon name="next" size={18} /><span><small>Đến</small><b>{place(t.to_id)}</b></span></div><p className="muted">{t.number} · {[t.goods, t.packages, kg(t.weight)].filter(Boolean).join(' · ')}</p></section></div>;
}
