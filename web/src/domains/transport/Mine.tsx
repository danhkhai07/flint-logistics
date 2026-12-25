// The phone of a driver: one thing at a time. Where to go, whom to call, hand it over, write down what was spent.
import { useEffect, useState } from 'react';
import { Icon } from '../../kit/icons';
import { type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import type { CostKind, End, Load, MyTrip } from '../../shared/types.gen';
import { arrive, mine, sendPosition } from './api';
import { Call, Late, Nothing, Plate, TruckPicture } from './bits';
import { CostForm, HandOver, Odometer, TroubleForm, useAct } from './Steps';
import { COSTS, dayName, kg, km, near, place, today } from './words';

export default function Mine({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(mine); useEffect(() => { const t = setInterval(() => { if (!document.hidden) reload(); }, 60_000); return () => clearInterval(t); }, []);
  if (!data) return <div className="mine" data-wait>{error && <p className="empty">{error}</p>}</div>;
  const running = data.trips.find((t) => t.status === 'running'); const ready = data.trips.filter((t) => t.status === 'ready'); const done = data.trips.filter((t) => t.status === 'done'); const name = data.me.name.split(' ').at(-1);
  return <div className="mine"><header className="mine-head"><div><h1>{name ? 'Chào ' + name : 'Chuyến của tôi'}</h1><small>{dayName(today())}</small></div>{data.me.id && <dl><div><dt>Tháng này</dt><dd>{data.done} chuyến</dd></div><div><dt>Lương chuyến</dt><dd>{fmtMoney(data.my_pay)}</dd></div></dl>}</header>
    {!data.me.id ? <section className="panel"><Nothing picture="key" title="Tài khoản chưa gắn với tài xế nào">Nhờ công ty mở hồ sơ tài xế và chọn tài khoản này.</Nothing></section> : <>
      {running && <Now t={running} config={config} toast={toast} />}{ready.map((t, i) => <Next key={t.id} t={t} may={!running && i === 0} toast={toast} />)}
      {!running && !ready.length && <section className="panel"><Nothing picture="calendar" title="Chưa có chuyến mới">Khi điều xe xếp chuyến cho bạn, chuyến sẽ hiện ở đây.</Nothing></section>}
      {done.length > 0 && <section className="mine-done"><h2>Đã chạy</h2><ul>{done.map((t) => <li key={t.id}><span><b>{ends(t)}</b><small>{near(t.ended_at)} · {km(t.km)} · {t.plate}</small></span><em>{t.my_pay > 0 && fmtMoney(t.my_pay)}<small>{t.settled_at ? 'đã quyết toán' : t.balance ? (t.balance.due > 0 ? 'nộp lại ' + fmtMoney(t.balance.due) : t.balance.due < 0 ? 'nhận thêm ' + fmtMoney(-t.balance.due) : 'chờ quyết toán') : ''}</small></em></li>)}</ul></section>}</>}</div>;
}
const ends = (t: MyTrip) => { const list = t.stops.map((s) => s.place_id); return `${place(list[0] ?? t.from_id)} → ${place(list.at(-1) ?? '')}`; };
const goingOf = (t: MyTrip) => ({ id: t.id, number: t.number, plate: t.plate, hired: false, odometer: t.odometer + (t.status === 'running' ? Math.round(t.km) : 0) });
const mapLink = (e: End) => 'https://www.google.com/maps/dir/?api=1&travelmode=driving&destination=' + encodeURIComponent([e.address, place(e.place_id)].filter(Boolean).join(', '));

function Now({ t, config, toast }: PageProps & { t: MyTrip }) {
  const [doing, setDoing] = useState<'' | 'stop' | 'end' | 'trouble'>(''); const [cost, setCost] = useState<CostKind | ''>(''); const { busy, act } = useAct(toast); const s = t.stops[t.at]; const o = s && t.loads.find((x) => x.id === s.order_id); const trouble = t.loads.find((x) => x.trouble); const end = o && s && (s.kind === 'pick' ? o.from : o.to);
  // The office sees where the truck is as long as the driver keeps this page open.
  const [sharing, setSharing] = useState(false); useEffect(() => {
    if (!sharing) return undefined; if (!navigator.geolocation) { toast('Máy này không cho lấy vị trí.', 'error'); setSharing(false); return undefined; } let last = 0;
    const watch = navigator.geolocation.watchPosition((p) => { if (Date.now() - last < 180_000) return; last = Date.now(); void sendPosition(t.id, p.coords.latitude, p.coords.longitude).catch(() => undefined); }, () => { toast('Chưa được phép lấy vị trí. Mở quyền vị trí cho trang này rồi thử lại.', 'error'); setSharing(false); }, { enableHighAccuracy: false, maximumAge: 60_000 }); return () => navigator.geolocation.clearWatch(watch);
  }, [sharing, t.id]);
  return <><section className={'now-card' + (trouble ? ' bad' : '')}><header><TruckPicture kind={t.kind} fill={t.fill} /><span><Plate>{t.plate}</Plate><small>{t.number}, điểm {Math.min(t.at + 1, t.stops.length)} trên {t.stops.length}</small></span></header>
    {s && o && end ? <><p className="now-what">{s.arrived_at ? 'Đang ở' : s.kind === 'pick' ? 'Đi lấy hàng' : 'Đi giao hàng'}</p><h2>{place(s.place_id)}</h2><p className="now-where">{end.address}</p>{!s.arrived_at && <p className="now-when">Tới khoảng <b>{near(s.expected)}</b>{s.kind === 'drop' && <> · hẹn {near(o.deliver_by)} <Late minutes={o.late} /></>}</p>}
      <div className="now-calls"><a className="button" href={mapLink(end)} target="_blank" rel="noreferrer"><Icon name="pin" size={18} />Chỉ đường</a><Call phone={end.phone} label={'Gọi ' + (end.contact || 'khách')} /></div><Goods o={o} drop={s.kind === 'drop'} />
      {s.arrived_at ? <button type="button" className="button primary big" onClick={() => setDoing('stop')}><Icon name="check" />{s.kind === 'pick' ? 'Lấy hàng xong' : 'Giao hàng, ký nhận'}</button> : <button type="button" className="button primary big" disabled={busy} onClick={() => void act(() => arrive(t.id, s.id), 'Đã báo tới ' + place(s.place_id) + '.')}><Icon name="pin" />Tôi đã tới nơi</button>}</>
      : <><p className="now-what">Đã giao hết hàng</p><h2>Kết thúc chuyến</h2><p className="now-where">Ghi đủ chi phí rồi nhập số km trên đồng hồ.</p><button type="button" className="button primary big" onClick={() => setDoing('end')}><Icon name="check" />Kết thúc chuyến</button></>}</section>
    {trouble && <button type="button" className="notice red trouble-line" onClick={() => setDoing('trouble')}><Icon name="warn" size={18} /><span><b>{trouble.trouble}</b><small>Đã báo điều xe. Bấm khi xong.</small></span></button>}
    <section className="panel mine-costs"><header><h2>Tiền đi đường</h2>{t.balance && <small>Tạm ứng {fmtMoney(t.balance.advance)}, đã chi {fmtMoney(t.balance.spent)}</small>}</header><div className="cost-tiles">{(['fuel', 'toll', 'load', 'food'] as CostKind[]).map((k) => <button key={k} type="button" onClick={() => setCost(k)}><Icon name={k} size={24} />{COSTS[k]}</button>)}</div>{t.costs.length > 0 && <ul className="costs">{t.costs.map((c) => <li key={c.id}><i><Icon name={c.kind} size={17} /></i><span>{COSTS[c.kind]}{c.litres > 0 && ` ${c.litres.toLocaleString('vi-VN')} lít`}<small>{near(c.at)}{!c.by_driver && ' · công ty trả'}</small></span><b>{fmtMoney(c.amount)}</b></li>)}</ul>}</section>
    <div className="mine-more"><button type="button" className="button" onClick={() => setDoing('trouble')}><Icon name="warn" size={18} />Báo sự cố</button><button type="button" className="button" aria-pressed={sharing} onClick={() => setSharing(!sharing)}><Icon name="pin" size={18} />{sharing ? 'Đang gửi vị trí' : 'Gửi vị trí'}</button></div>
    <section className="panel"><h2>Các điểm trong chuyến</h2><ol className="stops">{t.stops.map((x, i) => { const l = t.loads.find((y) => y.id === x.order_id); return <li key={x.id} className={x.done_at ? 'done' : i === t.at ? 'here' : ''}><i><Icon name={x.done_at ? 'check' : x.kind === 'pick' ? 'up' : 'down'} size={13} /></i><div><b>{x.kind === 'pick' ? 'Lấy' : 'Giao'} · {place(x.place_id)}</b><small>{l?.goods}{l && ', ' + kg(l.weight)}</small></div><time>{near(x.done_at ?? x.expected)}</time></li>; })}</ol>{t.note && <p className="notice">{t.note}</p>}</section>
    {doing === 'stop' && s && o && <HandOver of={{ trip: t.id, stop: s.id, kind: s.kind, place_id: s.place_id, order: { id: o.id, number: o.number, customer: o.customer, goods: [o.goods, o.packages, kg(o.weight)].filter(Boolean).join(' · '), cod: o.cod, to_contact: o.to.contact } }} toast={toast} onClose={() => setDoing('')} />}{doing === 'end' && <Odometer end trip={goingOf(t)} toast={toast} onClose={() => setDoing('')} />}
    {doing === 'trouble' && <TroubleForm trip={t.id} order={trouble?.id ?? o?.id ?? ''} now={trouble?.trouble ?? ''} words={config.fleet.troubles} toast={toast} onClose={() => setDoing('')} />}{cost && <CostForm driver trip={t.id} kind={cost} toast={toast} onClose={() => setCost('')} />}</>;
}
const Goods = ({ o, drop }: { o: Load; drop: boolean }) => <div className="now-goods"><b>{o.goods}</b><small>{[o.packages, kg(o.weight), o.customer].filter(Boolean).join(' · ')}</small>{drop && o.cod > 0 && <p>Thu hộ <b>{fmtMoney(o.cod)} ₫</b></p>}{drop && o.papers && <p>Nhớ mang biên bản ký nhận về</p>}{o.note && <p>{o.note}</p>}</div>;

function Next({ t, may, toast }: { t: MyTrip; may: boolean; toast: PageProps['toast'] }) {
  const [start, setStart] = useState(false); const first = t.loads[0];
  return <section className={'now-card ready'}><header><TruckPicture kind={t.kind} fill={0} /><span><Plate>{t.plate}</Plate><small>{t.number}</small></span></header><p className="now-what">{may ? 'Chuyến kế tiếp' : 'Chuyến sau đó'}, chạy lúc {near(t.start_at)}</p><h2>{ends(t)}</h2><p className="now-where">{km(t.km)}, {t.loads.length} đơn, {kg(t.loads.reduce((n, l) => n + l.weight, 0))}</p>{first && <Goods o={first} drop={false} />}{t.note && <p className="notice">{t.note}</p>}{may && <button type="button" className="button primary big" onClick={() => setStart(true)}><Icon name="road" />Xuất phát</button>}{start && <Odometer trip={goingOf(t)} toast={toast} onClose={() => setStart(false)} />}</section>;
}
