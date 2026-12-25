// The trucks: where each one is, which papers run out, when it wants service, and what it drinks.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { Empty, Field, Menu, Modal, MoneyInput, PageHead, Tabs, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay, fmtMoney } from '../../shared/format';
import { navigate, navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { App, Paper, TruckInput, TruckKind, TruckList, TruckView } from '../../shared/types.gen';
import { drivers, removeCost, saveTruck, trucks } from './api';
import { Fact, Plate, TruckPicture } from './bits';
import { CostForm, useAct } from './Steps';
import { When } from './When';
import { COSTS, kg, kindName, KINDS, km, m3, near, PAPERS, pct, place, placeChoices } from './words';

const show = (id: string) => { replaceUrl('/xe' + (id && '?open=' + id)); navigateSoft(); };
export const soonOf = (list: Paper[], days: number) => list.filter((p) => p.left <= days).sort((a, b) => a.left - b.left);
export const leftSay = (n: number) => n < 0 ? `hết hạn ${-n} ngày` : n === 0 ? 'hết hạn hôm nay' : `còn ${n} ngày`;
/** How long a paper still runs, out of a year. */
export function PaperBar({ paper, warn }: { paper: Paper; warn: number }) { const bad = paper.left <= warn; return <div className={'paper-bar' + (bad ? ' bad' : '')}><span>{PAPERS[paper.kind] ?? paper.kind}</span><b>{leftSay(paper.left)}</b><i><em style={{ width: Math.max(2, Math.min(100, paper.left / 3.65)) + '%' }} /></i></div>; }
const serviceLeft = (t: TruckView) => t.service === null ? null : t.service; const wants = (t: TruckView, config: App) => soonOf(t.papers, config.fleet.warnDays).length > 0 || (serviceLeft(t) ?? 1e9) < 500;

export default function Fleet({ config, toast }: PageProps) {
  const { data, error } = useApi(trucks); const open = useParam('open') ?? ''; const [form, setForm] = useState<TruckView | 'new' | null>(null); const [tab, setTab] = useState<'own' | 'hired' | 'off'>('own');
  if (!data) return <><PageHead title="Xe" /><div className="home-wait" data-wait>{error ? <p className="empty">{error}</p> : <><i /><i /></>}</div></>;
  const of = { own: data.rows.filter((t) => t.active && !t.partner), hired: data.rows.filter((t) => t.active && t.partner), off: data.rows.filter((t) => !t.active) }; const rows = [...of[tab]].sort((a, b) => Number(wants(b, config)) - Number(wants(a, config)) || Number(Boolean(b.trip)) - Number(Boolean(a.trip)) || a.plate.localeCompare(b.plate)); const one = data.rows.find((t) => t.id === open);
  return <><PageHead title="Xe" sub={`${of.own.filter((t) => t.trip).length} xe đang chạy, ${of.own.filter((t) => wants(t, config)).length} xe cần để ý giấy tờ hoặc bảo dưỡng`}>{can('fleet') && <button className="button primary" onClick={() => setForm('new')}><Icon name="plus" size={18} />Thêm xe</button>}</PageHead>
    <Tabs label="Loại xe" value={tab} onChange={setTab} tabs={[['own', 'Xe nhà', of.own.length], ['hired', 'Xe thuê ngoài', of.hired.length], ...(of.off.length ? [['off', 'Đã ngừng', of.off.length] as ['off', string, number]] : [])]} />
    <ul className="truck-cards">{rows.map((t) => <TruckCard key={t.id} t={t} config={config} />)}{!rows.length && <Empty>Chưa có xe nào ở đây.</Empty>}</ul>
    {one && <TruckSheet key={one.id} t={one} costs={data.costs.filter((c) => c.truck_id === one.id)} config={config} toast={toast} onEdit={() => setForm(one)} />}{form && <TruckForm t={form === 'new' ? null : form} toast={toast} onClose={() => setForm(null)} />}</>;
}

function TruckCard({ t, config }: { t: TruckView; config: App }) {
  const soon = soonOf(t.papers, config.fleet.warnDays); const service = serviceLeft(t); const thirsty = t.used > t.fuel * 1.1 && t.fuel > 0;
  return <li><button type="button" className={'truck-card' + (soon.some((p) => p.left < 0) ? ' bad' : '')} onClick={() => show(t.id)}><TruckPicture kind={t.kind} fill={t.trip ? t.fill : 0} /><span className="truck-name"><Plate>{t.plate}</Plate><em>{kindName(t.kind)}, {kg(t.payload)}</em></span>
    <span className="truck-where">{t.trip ? <><i className="on" />Đang chạy {t.trip}, {t.driver}</> : <><i />Đang rảnh ở {place(t.place_id)}</>}</span>
    <span className="truck-notes">{soon.map((p) => <b key={p.kind} className="late">{PAPERS[p.kind] ?? p.kind} {leftSay(p.left)}</b>)}{service !== null && service < 500 && <b className="late">{service < 0 ? `Quá bảo dưỡng ${km(-service)}` : `Bảo dưỡng sau ${km(service)}`}</b>}{thirsty && <b className="late">Dầu {t.used.toLocaleString('vi-VN')} lít/100 km, định mức {t.fuel}</b>}{!soon.length && !(service !== null && service < 500) && !thirsty && <span>{t.partner || `${km(t.km)}, ${t.trips} chuyến tháng này`}</span>}</span></button></li>;
}

function TruckSheet({ t, costs, config, toast, onEdit }: PageProps & { t: TruckView; costs: TruckList['costs']; onEdit: () => void }) {
  const [cost, setCost] = useState(false); const { act } = useAct(toast); const service = serviceLeft(t); const over = t.fuel > 0 ? t.used / t.fuel - 1 : 0; const most = Math.max(t.used, t.fuel) * 1.15 || 1;
  return <Modal sheet title={t.plate} onClose={() => show('')} sub={<span className="state">{t.trip ? 'Đang chạy' : t.active ? 'Đang rảnh' : 'Đã ngừng'}</span>} footer={can('fleet') ? <><Menu items={[{ label: 'Sửa hồ sơ xe', onClick: onEdit }]} /><button className="button primary" onClick={() => setCost(true)}><Icon name="wrench" size={18} />Ghi chi phí xe</button></> : undefined}>
    <div className="trip-in"><div className="trip-hero"><TruckPicture kind={t.kind} fill={t.trip ? t.fill : 0} /><div><Plate>{t.plate}</Plate><p className="load-say">{t.model || kindName(t.kind)}<small>chở {kg(t.payload)}{t.volume > 0 && ', ' + m3(t.volume)}</small></p></div></div>
      {t.trip_id && <button type="button" className="button" onClick={() => navigate('/?chuyen=' + t.trip_id)}><Icon name="road" size={18} />Xem chuyến {t.trip} trên bản đồ</button>}
      <dl className="facts"><Fact label="Tài xế chính">{t.partner || t.driver || 'Chưa giao'}</Fact><Fact label="Đang ở">{t.trip ? 'Trên đường, đầy ' + pct(t.fill) : place(t.place_id)}</Fact><Fact label="Tháng này">{km(t.km)}<small>{t.trips} chuyến</small></Fact>{!t.partner && <Fact label="Đồng hồ">{km(t.odometer)}</Fact>}</dl>
      {!t.partner && <><section className="sheet-part"><header><h3>Giấy tờ</h3></header>{t.papers.length ? <div className="paper-bars">{t.papers.map((p) => <div key={p.kind}><PaperBar paper={p} warn={config.fleet.warnDays} /><small>đến {fmtDay(p.until)}</small></div>)}</div> : <p className="muted">Chưa ghi hạn giấy tờ.</p>}</section>
        <section className="sheet-part"><header><h3>Máy móc</h3></header><div className="paper-bars">{service !== null && <div><div className={'paper-bar' + (service < 500 ? ' bad' : '')}><span>Bảo dưỡng</span><b>{service < 0 ? 'quá ' + km(-service) : 'còn ' + km(service)}</b><i><em style={{ width: Math.max(2, Math.min(100, service / Math.max(1, t.service_km) * 100)) + '%' }} /></i></div><small>mỗi {km(t.service_km)}</small></div>}
          {t.fuel > 0 && <div><div className={'paper-bar fuel' + (over > .1 ? ' bad' : '')}><span>Dầu cho 100 km</span><b>{t.used ? t.used.toLocaleString('vi-VN') + ' lít' : 'chưa đủ số liệu'}</b><i>{t.used > 0 && <em style={{ width: t.used / most * 100 + '%' }} />}<u style={{ left: t.fuel / most * 100 + '%' }} /></i></div><small>định mức {t.fuel.toLocaleString('vi-VN')} lít{t.used > 0 && Math.abs(over) > .02 && `, đang ${over > 0 ? 'hơn' : 'thấp hơn'} ${pct(Math.abs(over))}`}</small></div>}</div></section></>}
      {costs.length > 0 && <section className="sheet-part"><header><h3>Chi phí riêng của xe</h3></header><ul className="costs">{costs.map((c) => <li key={c.id}><i><Icon name={c.kind} size={17} /></i><span>{COSTS[c.kind]}<small>{near(c.at)}{c.note && ' · ' + c.note}</small></span><b>{fmtMoney(c.amount)}</b>{can('fleet') && <button type="button" className="icon-btn" aria-label="Xóa chi phí" onClick={() => { if (window.confirm('Xóa chi phí này?')) void act(() => removeCost(c.id), 'Đã xóa chi phí.'); }}><Icon name="close" size={14} /></button>}</li>)}</ul></section>}{t.note && <p className="notice">{t.note}</p>}</div>
    {cost && <CostForm truck={t.id} kind="repair" toast={toast} onClose={() => setCost(false)} />}</Modal>;
}

function TruckForm({ t, toast, onClose }: { t: TruckView | null; toast: PageProps['toast']; onClose: () => void }) {
  const { data } = useApi(drivers); const { busy, act } = useAct(toast); const [hired, setHired] = useState(Boolean(t?.partner)); const n = (v?: number) => v ? v.toLocaleString('vi-VN', { useGrouping: false }) : '';
  const { form, on, set } = useForm({ plate: t?.plate ?? '', kind: t?.kind ?? 'medium' as TruckKind, model: t?.model ?? '', payload: t?.payload ?? 0, volume: n(t?.volume), partner: t?.partner ?? '', phone: t?.phone ?? '', driver_id: t?.driver_id ?? '', fuel: n(t?.fuel), odometer: t?.odometer ?? 0, service_km: t?.service_km ?? 10000, serviced_at: t?.serviced_at ?? 0, inspection: t?.inspection ?? '', insurance: t?.insurance ?? '', permit: t?.permit ?? '', place_id: t?.place_id ?? 'hcm', active: t?.active ?? true, note: t?.note ?? '' });
  const save = async (e: FormEvent) => { e.preventDefault(); const data: TruckInput = { ...form, volume: form.volume.replace(',', '.'), fuel: form.fuel.replace(',', '.'), partner: hired ? form.partner : '' }; if (await act(() => saveTruck(t?.id, data), t ? 'Đã lưu hồ sơ xe.' : 'Đã thêm xe ' + form.plate + '.')) onClose(); };
  return <Modal wide title={t ? 'Sửa xe ' + t.plate : 'Thêm xe'} onClose={onClose} footer={<><button className="button" onClick={onClose}>Thôi</button><button className="button primary" form="truck-form" disabled={busy}>Lưu</button></>}><form id="truck-form" className="stack" onSubmit={(e) => void save(e)}>
    <div className="kind-picks">{(Object.keys(KINDS) as TruckKind[]).map((k) => <button key={k} type="button" aria-pressed={form.kind === k} onClick={() => set('kind', k)}><TruckPicture kind={k} />{KINDS[k]}</button>)}</div>
    <div className="form-grid three"><Field label="Biển số"><input required value={form.plate} onChange={on('plate')} maxLength={20} placeholder="51C-123.45" /></Field><Field label="Hiệu xe"><input value={form.model} onChange={on('model')} maxLength={80} /></Field><Field label="Đang ở"><select value={form.place_id} onChange={on('place_id')}>{placeChoices().map((p) => <option key={p.id} value={p.id}>{p.label}</option>)}</select></Field><Field label="Tải trọng (kg)"><MoneyInput value={form.payload} onChange={(v) => set('payload', v)} /></Field><Field label="Thể tích thùng (khối)"><input inputMode="decimal" value={form.volume} onChange={on('volume')} /></Field>
      {!hired && <Field label="Tài xế chính"><select value={form.driver_id} onChange={on('driver_id')}><option value="">Chưa giao</option>{data?.rows.filter((d) => d.active || d.id === form.driver_id).map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}</select></Field>}</div>
    <label className="check"><input type="checkbox" checked={hired} onChange={(e) => setHired(e.target.checked)} />Xe thuê ngoài, của nhà xe khác</label>
    {hired ? <div className="form-grid"><Field label="Tên nhà xe"><input required value={form.partner} onChange={on('partner')} maxLength={120} /></Field><Field label="Điện thoại"><input type="tel" value={form.phone} onChange={on('phone')} maxLength={30} /></Field></div>
      : <div className="form-grid three"><When day label="Đăng kiểm đến" value={form.inspection} onChange={(v) => set('inspection', v)} /><When day label="Bảo hiểm đến" value={form.insurance} onChange={(v) => set('insurance', v)} /><When day label="Phù hiệu đến" value={form.permit} onChange={(v) => set('permit', v)} /><Field label="Định mức dầu (lít/100 km)"><input inputMode="decimal" value={form.fuel} onChange={on('fuel')} /></Field><Field label="Số km hiện tại"><MoneyInput value={form.odometer} onChange={(v) => set('odometer', v)} /></Field><Field label="Bảo dưỡng mỗi (km)"><MoneyInput value={form.service_km} onChange={(v) => set('service_km', v)} /></Field><Field label="Lần bảo dưỡng gần nhất lúc (km)"><MoneyInput value={form.serviced_at} onChange={(v) => set('serviced_at', v)} /></Field></div>}
    <Field label="Ghi chú"><input value={form.note} onChange={on('note')} maxLength={300} /></Field>{t && <label className="check"><input type="checkbox" checked={form.active} onChange={on('active')} />Xe còn hoạt động</label>}</form></Modal>;
}
