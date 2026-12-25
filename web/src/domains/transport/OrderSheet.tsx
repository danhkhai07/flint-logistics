// One order: what is carried, from whom to whom, where it is, its proofs and its money.
import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { Empty, Field, Menu, Modal, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { navigate } from '../../shared/router';
import { can } from '../../shared/session';
import { BASE } from '../../shared/site';
import type { OrderDetail } from '../../shared/types.gen';
import { cancelOrder, markPapers, order as orderOf } from './api';
import { Call, Fact, Late, Plate, RoadStrip, TruckPicture } from './bits';
import { Ask, useAct } from './Steps';
import { Story } from './TripSheet';
import { km, m3, near, ORDER_STATES, place } from './words';

const STEPS: [key: string, label: string, at: (o: OrderDetail) => string | null | undefined][] = [['made', 'Nhận đơn', (o) => o.created_at], ['planned', 'Có xe', (o) => o.trip_id ? [...o.events].reverse().find((e) => e.kind === 'planned')?.at ?? o.created_at : null], ['loaded', 'Lấy hàng', (o) => o.loaded_at], ['delivered', 'Giao xong', (o) => o.delivered_at], ['papers', 'Biên bản về', (o) => o.papers_at], ['bill', 'Bảng kê', (o) => o.bill_id ? o.events.find((e) => e.kind === 'bill')?.at ?? '' : null]];

export function OrderSheet({ id, toast, config, onClose }: PageProps & { id: string; onClose: () => void }) {
  const { data: o, error } = useApi(orderOf(id), [id]); const [doing, setDoing] = useState<'' | 'cancel'>(''); const [reason, setReason] = useState(''); const { busy, act } = useAct(toast); const [photo, setPhoto] = useState('');
  const link = o ? location.origin + BASE + '/theo-doi/' + o.code : ''; const copy = async () => { try { await navigator.clipboard.writeText(link); toast('Đã chép link theo dõi, gửi cho khách được rồi.'); } catch { window.prompt('Link theo dõi', link); } };
  const open = o && o.status !== 'delivered' && o.status !== 'cancelled'; const needs = o?.status === 'delivered' && o.papers && !o.papers_at && can('dispatch|money');
  const footer = o && (open || needs || (can('orders') && o.status !== 'cancelled')) ? <>{can('orders') && <Menu items={[{ label: 'Sửa đơn', onClick: () => navigate(`/don/${o.id}/sua`) }, { label: 'Nhân bản thành đơn mới', onClick: () => navigate('/don/moi?tu=' + o.id) }, (o.status === 'waiting' || o.status === 'planned') && { label: 'Hủy đơn', danger: true, onClick: () => setDoing('cancel') }]} />}
    {o.status === 'waiting' && can('dispatch') && <button className="button primary" onClick={() => navigate('/xep-xe?don=' + o.id)}><Icon name="load" size={18} />Xếp xe</button>}{needs && <button className="button primary" disabled={busy} onClick={() => void act(() => markPapers([o.id]), 'Biên bản của ' + o.number + ' đã về.')}><Icon name="papers" size={18} />Biên bản đã về</button>}</> : undefined;
  return <Modal sheet title={o?.number ?? 'Đơn hàng'} onClose={onClose} className="order-sheet" footer={footer} sub={o && <span className={'state' + (o.trouble || (open && o.late > 0) ? ' red' : '')}>{o.trouble || ORDER_STATES[o.status]}</span>}>
    {!o ? error && <Empty>{error}</Empty> : <div className="trip-in">
      <div className="from-to"><div><small>Lấy {near(o.pickup_at)}</small><b>{place(o.from_id)}</b><span>{o.from_address}</span></div><i><Icon name="next" size={20} /></i><div><small>Hẹn giao {near(o.deliver_by)}</small><b>{place(o.to_id)}</b><span>{o.to_address}</span></div></div>
      {o.status === 'cancelled' ? <p className="notice red">Đã hủy{o.reason && ': ' + o.reason}</p> : <ol className="milestones">{STEPS.filter(([k]) => o.papers || k !== 'papers').map(([k, label, at]) => { const when = at(o); return <li key={k} className={when !== null && when !== undefined ? 'done' : ''}><i />{label}<small>{when ? near(when) : ''}</small></li>; })}</ol>}
      {o.trip && <button type="button" className="on-truck" onClick={() => navigate('/?chuyen=' + o.trip_id)}><TruckPicture kind={o.trip.kind} fill={o.trip.fill} /><span><Plate>{o.trip.plate}</Plate><b>{o.trip.driver}</b><small>Chuyến {o.trip_number}</small></span><em>{o.status === 'delivered' ? (o.late > 0 ? <Late minutes={o.late} word="giao trễ" /> : 'Giao đúng hẹn') : <>Dự kiến giao<b className={o.late > 0 ? 'late' : ''}>{near(o.eta)}</b></>}</em>{o.trip.status === 'running' && <RoadStrip trip={o.trip} />}</button>}
      <dl className="facts"><Fact label="Khách hàng">{o.customer}</Fact><Fact label="Hàng">{o.goods}<small>{[o.packages, o.weight.toLocaleString('vi-VN') + ' kg', o.volume > 0 && m3(o.volume)].filter(Boolean).join(' · ')}</small></Fact>{o.receiver && <Fact label="Người nhận">{o.receiver}</Fact>}{o.note && <Fact label="Ghi chú">{o.note}</Fact>}</dl>
      <div className="callers">{[[o.from_contact, o.from_phone, 'Bên gửi'], [o.to_contact, o.to_phone, 'Bên nhận']].map(([name, phone, who]) => phone && <div key={who}><span><small>{who}</small>{name}</span><Call phone={phone} /></div>)}</div>
      <section className="sheet-part"><header><h3>Tiền cước</h3></header><dl className="totals"><div><dt>Cước vận chuyển</dt><dd>{fmtMoney(o.price)}</dd></div>{o.extra !== 0 && <div><dt>{o.extra_note || 'Phụ phí'}</dt><dd>{fmtMoney(o.extra)}</dd></div>}<div className="strong"><dt>Tổng cước</dt><dd>{fmtMoney(o.worth)} ₫</dd></div>{o.cod > 0 && <div><dt>Thu hộ</dt><dd>{o.status === 'delivered' ? `đã thu ${fmtMoney(o.collected)}` : fmtMoney(o.cod)}</dd></div>}{o.bill && <div><dt>Nằm trong bảng kê</dt><dd>{can('money') ? <button type="button" className="linkish" onClick={() => navigate('/thu-tien?bang=' + o.bill_id)}>{o.bill}</button> : o.bill}</dd></div>}</dl></section>
      {o.proofs.length > 0 && <section className="sheet-part"><header><h3>Ảnh và chữ ký</h3></header><div className="proofs">{o.proofs.map((p) => <button key={p.id} type="button" className={p.kind} onClick={() => setPhoto(p.data)}><img src={p.data} alt={p.kind === 'sign' ? 'Chữ ký người nhận' : 'Ảnh giao hàng'} /></button>)}</div></section>}
      {config.fleet.track && o.status !== 'cancelled' && <section className="sheet-part track-link"><header><h3>Khách tự theo dõi</h3></header><p className="muted">Khách mở link này là thấy hàng đang ở đâu, không cần tài khoản.</p><div className="page-actions"><button type="button" className="button compact keep" onClick={() => void copy()}><Icon name="link" size={16} />Chép link</button><a className="button compact keep" href={link} target="_blank" rel="noreferrer">Xem thử</a></div></section>}
      <Story events={o.events} /></div>}
    {photo && <Modal title={o?.number ?? ''} wide onClose={() => setPhoto('')}><img className="big-photo" src={photo} alt="Ảnh giao hàng" /></Modal>}
    {doing === 'cancel' && o && <Ask title={'Hủy đơn ' + o.number + '?'} danger busy={busy} go="Hủy đơn" disabled={!reason.trim()} onClose={() => setDoing('')} onGo={() => void act(() => cancelOrder(o.id, reason), 'Đã hủy đơn ' + o.number + '.').then((ok) => { if (ok) setDoing(''); })}><Field label="Lý do"><input autoFocus value={reason} maxLength={200} onChange={(e) => setReason(e.target.value)} /></Field></Ask>}
  </Modal>;
}
export const roadLength = (n: number) => 'khoảng ' + km(n);
