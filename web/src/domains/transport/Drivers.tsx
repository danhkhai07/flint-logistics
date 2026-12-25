// The drivers: who is on the road, how well it went this month, and the money that still has to be squared with them.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { Field, Menu, Modal, PageHead, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay, fmtMoney } from '../../shared/format';
import { navigate, navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { DriverList, DriverView, TripView } from '../../shared/types.gen';
import { drivers, saveDriver, settle } from './api';
import { Call, Fact, Plate, wayText } from './bits';
import { leftSay, PaperBar, soonOf } from './Fleet';
import { useAct } from './Steps';
import { Settle, TripSheet } from './TripSheet';
import { When } from './When';
import { km, near, PAPERS, pct } from './words';

const show = (id: string) => { replaceUrl('/tai-xe' + (id && '?open=' + id)); navigateSoft(); };
export const initials = (name: string) => name.trim().split(/\s+/).slice(-2).map((x) => x[0]).join('').toUpperCase();

export default function Drivers({ config, toast }: PageProps) {
  const { data, error } = useApi(drivers); const open = useParam('open') ?? ''; const [form, setForm] = useState<DriverView | 'new' | null>(null); const [due, setDue] = useState(''); const [trip, setTrip] = useState(''); const { busy, act } = useAct(toast);
  if (!data) return <><PageHead title="Tài xế" /><div className="home-wait" data-wait>{error ? <p className="empty">{error}</p> : <><i /><i /></>}</div></>;
  const rows = [...data.rows].sort((a, b) => Number(b.active) - Number(a.active) || Number(Boolean(b.trip)) - Number(Boolean(a.trip)) || a.name.localeCompare(b.name)); const one = data.rows.find((d) => d.id === open); const square = data.open.find((t) => t.id === due); const money = can('money') && data.open.length > 0;
  return <><PageHead title="Tài xế" sub={`${rows.filter((d) => d.trip).length} người đang chạy, ${rows.filter((d) => d.active && !d.trip).length} người đang nghỉ`}>{can('fleet') && <button className="button primary" onClick={() => setForm('new')}><Icon name="plus" size={18} />Thêm tài xế</button>}</PageHead>
    <div className={'drivers' + (money ? ' with-due' : '')}><ul className="driver-cards">{rows.map((d) => <li key={d.id}><button type="button" className={d.active ? '' : 'dim'} onClick={() => show(d.id)}><span className="person"><i>{initials(d.name)}</i><span><b>{d.name}</b><small>{d.active ? d.phone : 'đã nghỉ việc'}</small></span></span>{d.trip ? <span className="driver-on"><Plate>{d.plate}</Plate></span> : <span className="driver-on muted">{d.active ? 'đang nghỉ' : ''}</span>}
      <span className="driver-sums"><span><b>{d.trips}</b>chuyến</span><span><b>{Math.round(d.km).toLocaleString('vi-VN')}</b>km</span><span className={d.delivered && d.on_time / d.delivered < .8 ? 'warn' : ''}><b>{d.delivered ? pct(d.on_time / d.delivered) : '–'}</b>đúng hẹn</span></span>{soonOf(d.papers, config.fleet.warnDays).map((p) => <b key={p.kind} className="late">{PAPERS[p.kind] ?? p.kind} {leftSay(p.left)}</b>)}</button></li>)}</ul>
      {money && <aside className="panel to-settle"><header><h2>Chờ quyết toán <span>{data.open.length}</span></h2></header><p className="muted small">Tạm ứng và tiền thu hộ, trừ phần tài xế đã chi.</p><ul>{data.open.map((t) => <li key={t.id}><button type="button" onClick={() => setDue(t.id)}><span><b>{t.driver}</b><small>{wayText(t)}, xong {near(t.ended_at)}</small></span><DueOf t={t} /></button></li>)}</ul></aside>}</div>
    {one && <DriverSheet d={one} data={data} config={config} onEdit={() => setForm(one)} onTrip={setTrip} />}{form && <DriverForm d={form === 'new' ? null : form} accounts={data.accounts} toast={toast} onClose={() => setForm(null)} />}
    {square && <Settle t={square} busy={busy} onClose={() => setDue('')} onGo={() => void act(() => settle(square.id), 'Đã quyết toán với ' + square.driver + '.').then((ok) => { if (ok) setDue(''); })} />}{trip && <TripSheet id={trip} config={config} toast={toast} onClose={() => setTrip('')} onOrder={(id) => navigate('/don?open=' + id)} />}</>;
}
const DueOf = ({ t }: { t: TripView }) => { const due = t.balance?.due ?? 0; return <em>{fmtMoney(Math.abs(due))}<small>{due > 0 ? 'nộp lại' : due < 0 ? 'trả thêm' : 'vừa đủ'}</small></em>; };

function DriverSheet({ d, data, config, onEdit, onTrip }: { d: DriverView; data: DriverList; config: PageProps['config']; onEdit: () => void; onTrip: (id: string) => void }) {
  const open = data.open.filter((t) => t.driver_id === d.id);
  return <Modal sheet title={d.name} onClose={() => show('')} sub={<span className="state">{d.trip ? 'Đang chạy ' + d.trip : d.active ? 'Đang nghỉ' : 'Đã nghỉ việc'}</span>} footer={can('fleet') ? <Menu items={[{ label: 'Sửa hồ sơ', onClick: onEdit }]} /> : undefined}><div className="trip-in">
    <div className="trip-who"><span className="person"><i>{initials(d.name)}</i><span><b>{d.name}</b><small>{d.code}{d.licence && ' · bằng ' + d.licence}</small></span></span><Call phone={d.phone} /></div>{d.trip_id && <button type="button" className="button" onClick={() => navigate('/?chuyen=' + d.trip_id)}><Icon name="road" size={18} />Xem {d.plate} trên bản đồ</button>}
    <dl className="facts"><Fact label="Tháng này">{d.trips} chuyến<small>{km(d.km)}</small></Fact><Fact label="Giao đúng hẹn">{d.delivered ? pct(d.on_time / d.delivered) : '–'}<small>{d.on_time} trên {d.delivered} đơn</small></Fact>{can('cost') && <Fact label="Lương chuyến">{fmtMoney(d.driver_pay)} ₫</Fact>}<Fact label="Tài khoản mở phần mềm">{d.account || 'Chưa có'}</Fact></dl>
    {d.papers.length > 0 && <section className="sheet-part"><header><h3>Giấy tờ</h3></header><div className="paper-bars">{d.papers.map((p) => <div key={p.kind}><PaperBar paper={p} warn={config.fleet.warnDays} /><small>đến {fmtDay(p.until)}</small></div>)}</div></section>}
    {open.length > 0 && can('money') && <section className="sheet-part to-settle"><header><h3>Chưa quyết toán</h3></header><ul>{open.map((t) => <li key={t.id}><button type="button" onClick={() => onTrip(t.id)}><span><b>{t.number}</b><small>{wayText(t)}</small></span><DueOf t={t} /></button></li>)}</ul></section>}{d.note && <p className="notice">{d.note}</p>}</div></Modal>;
}
function DriverForm({ d, accounts, toast, onClose }: { d: DriverView | null; accounts: DriverList['accounts']; toast: PageProps['toast']; onClose: () => void }) {
  const { form, on, set } = useForm({ name: d?.name ?? '', phone: d?.phone ?? '', licence: d?.licence ?? '', licence_until: d?.licence_until ?? '', user_id: d?.user_id ?? '', active: d?.active ?? true, note: d?.note ?? '' }); const { busy, act } = useAct(toast);
  const save = async (e: FormEvent) => { e.preventDefault(); if (await act(() => saveDriver(d?.id, form), d ? 'Đã lưu hồ sơ.' : 'Đã thêm ' + form.name + '.')) onClose(); };
  return <Modal title={d ? 'Sửa ' + d.name : 'Thêm tài xế'} onClose={onClose}><form className="stack" onSubmit={(e) => void save(e)}><div className="form-grid"><Field label="Họ tên" wide><input required autoFocus value={form.name} onChange={on('name')} maxLength={80} /></Field><Field label="Điện thoại"><input type="tel" value={form.phone} onChange={on('phone')} maxLength={30} /></Field><Field label="Hạng bằng lái"><input value={form.licence} onChange={on('licence')} maxLength={20} placeholder="C, E, FC" /></Field><When day label="Bằng lái đến" value={form.licence_until} onChange={(v) => set('licence_until', v)} />
    <Field label="Tài khoản" hint="Để tài xế mở phần mềm trên điện thoại"><select value={form.user_id} onChange={on('user_id')}><option value="">Chưa có</option>{accounts.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}</select></Field><Field label="Ghi chú" wide><input value={form.note} onChange={on('note')} maxLength={300} /></Field></div>{d && <label className="check"><input type="checkbox" checked={form.active} onChange={on('active')} />Còn làm việc</label>}<div className="page-actions ends"><button type="button" className="button keep" onClick={onClose}>Thôi</button><button className="button primary" disabled={busy}>Lưu</button></div></form></Modal>;
}
