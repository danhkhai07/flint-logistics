// Taking an order the way it comes over the phone: from where to where, what, when. The price of the agreed list appears by itself.
import { useEffect, useMemo, useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { Rolling } from '../../kit/motion';
import { Combo, Field, MoneyInput, PageHead, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, toLocalInput } from '../../shared/format';
import { navigate, useParam } from '../../shared/router';
import type { App, OrderDetail, OrderInput } from '../../shared/types.gen';
import { customers as customersOf, order as orderOf, orders, priceOf, saveOrder } from './api';
import { CustomerForm } from './Customers';
import { useAct } from './Steps';
import { When } from './When';
import { kindName, km, place, placeChoices, span, UNITS } from './words';

interface Props extends PageProps { id?: string }
export default function OrderForm({ id, ...props }: Props) {
  const from = useParam('tu') ?? ''; const source = id ?? from; const { data, error } = useApi(source ? orderOf(source) : null);
  if (source && !data) return <p className="empty" data-wait>{error || 'Đang mở đơn…'}</p>;
  return <Form key={source} id={id} old={data} {...props} />;
}
interface Fields { customer_id: string; goods: string; packages: string; weight: string; volume: string; from_id: string; from_address: string; from_contact: string; from_phone: string; to_id: string; to_address: string; to_contact: string; to_phone: string; pickup: string; due: string; price: number | null; extra: number; extra_note: string; cod: number; papers: boolean; note: string }
const tomorrow = () => toLocalInput(new Date(Date.now() + 864e5).toISOString()).slice(0, 10) + 'T08:00';
function begin(old: OrderDetail | null, copy: boolean, config: App): Fields {
  if (!old) return { customer_id: '', goods: '', packages: '', weight: '', volume: '', from_id: config.fleet.base, from_address: '', from_contact: '', from_phone: '', to_id: '', to_address: '', to_contact: '', to_phone: '', pickup: tomorrow(), due: '', price: null, extra: 0, extra_note: '', cod: 0, papers: true, note: '' };
  const number = (n: number) => n ? n.toLocaleString('vi-VN', { useGrouping: false }) : '';
  return { ...old, weight: number(old.weight), volume: number(old.volume), pickup: copy ? tomorrow() : toLocalInput(old.pickup_at), due: copy ? '' : toLocalInput(old.deliver_by), price: old.price, cod: copy ? 0 : old.cod };
}
const typed = (s: string) => Number(s.replace(/\./g, '').replace(',', '.')) || 0;

function Form({ id, old, config, toast }: Props & { old: OrderDetail | null }) {
  const { form, set, on, change } = useForm<Fields>(() => begin(old, !id, config)); const { busy, act } = useAct(toast); const { data: list } = useApi(customersOf); const [adding, setAdding] = useState(false);
  const { data: past } = useApi(form.customer_id ? orders(form.customer_id) : null); const weight = typed(form.weight); const volume = typed(form.volume);
  const { data: priced } = useApi(form.from_id && form.to_id ? priceOf({ customer: form.customer_id, from: form.from_id, to: form.to_id, kind: '', weight, volume }) : null);
  // What this customer sent before is one press away.
  const usual = useMemo(() => { const seen = new Set<string>(); return [...past?.rows ?? []].reverse().filter((o) => { const key = o.from_id + o.to_id + o.goods; return o.id !== id && !seen.has(key) && seen.add(key); }).slice(0, 4); }, [past]);
  const pickup = form.pickup ? new Date(form.pickup) : null; const soonest = pickup && priced?.hours ? new Date(pickup.getTime() + priced.hours * 36e5 + 2 * 36e5) : null; const due = form.due || (soonest ? toLocalInput(new Date(Math.ceil(soonest.getTime() / 18e5) * 18e5).toISOString()) : ''); const tight = Boolean(form.due && soonest && new Date(form.due) < new Date(soonest.getTime() - 36e5));
  const price = form.price ?? priced?.price ?? 0; const total = price + form.extra; const [tried, setTried] = useState(false); const client = list?.rows.find((c) => c.id === form.customer_id);
  useEffect(() => { if (!client || old || form.from_address) return; if (client.place_id) change({ from_id: client.place_id, from_address: client.address, from_contact: client.contact, from_phone: client.phone }); }, [client?.id]);
  const missing = [!form.customer_id && 'khách hàng', !form.from_id && 'nơi lấy', !form.to_id && 'nơi giao', !form.goods.trim() && 'tên hàng', !weight && 'khối lượng', !form.pickup && 'giờ lấy hàng'].filter(Boolean);
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setTried(true); if (missing.length) { toast('Còn thiếu ' + missing.join(', ') + '.', 'error'); return; }
    const { pickup: _p, due: _d, ...rest } = form; const data: OrderInput = { customer_id: rest.customer_id, goods: rest.goods, packages: rest.packages, weight, volume, from_id: rest.from_id, from_address: rest.from_address, from_contact: rest.from_contact, from_phone: rest.from_phone, to_id: rest.to_id, to_address: rest.to_address, to_contact: rest.to_contact, to_phone: rest.to_phone, pickup_at: new Date(form.pickup).toISOString(), deliver_by: due ? new Date(due).toISOString() : '', price, extra: rest.extra, extra_note: rest.extra_note, cod: rest.cod, papers: rest.papers, note: rest.note, rev: id ? old?.rev ?? 0 : 0 };
    let made = ''; if (await act(async () => { made = (await saveOrder(id, data)).id; }, id ? 'Đã lưu đơn.' : 'Đã tạo đơn.')) navigate('/don?open=' + (id ?? made));
  };
  const end = (side: 'from' | 'to', title: string) => <section className="panel way-end"><h2>{title}</h2><Field label="Tỉnh, thành phố"><Combo label={title} value={form[`${side}_id`]} options={placeChoices()} onPick={(v) => set(`${side}_id`, v)} placeholder="Gõ tên nơi" /></Field><Field label="Địa chỉ"><input value={form[`${side}_address`]} onChange={on(`${side}_address`)} maxLength={300} placeholder="Kho, số nhà, đường" /></Field><div className="form-grid"><Field label="Người liên hệ"><input value={form[`${side}_contact`]} onChange={on(`${side}_contact`)} maxLength={80} /></Field><Field label="Điện thoại"><input type="tel" value={form[`${side}_phone`]} onChange={on(`${side}_phone`)} maxLength={30} /></Field></div>
    {side === 'from' ? <When label="Giờ lấy hàng" required value={form.pickup} onChange={(v) => set('pickup', v)} invalid={tried && !form.pickup} /> : <When label="Hẹn giao trước" value={due} onChange={(v) => set('due', v)} invalid={tight} hint={tight ? <span className="text-danger">Xe chạy khoảng {span((priced?.hours ?? 0) * 60)}, giờ này khó kịp.</span> : !form.due && due ? 'Tính theo quãng đường, sửa được.' : undefined} />}</section>;
  return <form className="order-form" onSubmit={(e) => void submit(e)}><PageHead title={id ? 'Sửa đơn ' + (old?.number ?? '') : 'Tạo đơn hàng'} />
    <div className="order-cols"><div className="order-main">
      <section className="panel order-who"><Field label="Khách hàng"><div className="with-add"><Combo label="Khách hàng" autoFocus={!old} value={form.customer_id} options={(list?.rows ?? []).filter((c) => c.active || c.id === form.customer_id).map((c) => ({ id: c.id, label: c.name, sub: c.phone }))} onPick={(v) => set('customer_id', v)} placeholder="Gõ tên hoặc số điện thoại" /><button type="button" className="button" onClick={() => setAdding(true)}><Icon name="plus" size={18} />Khách mới</button></div></Field>
        {!id && usual.length > 0 && <div className="usual"><small>Khách này hay gửi</small><div>{usual.map((o) => <button key={o.id} type="button" onClick={() => change({ ...begin(o as OrderDetail, true, config), pickup: form.pickup, price: null, extra: 0, extra_note: '', note: '' })}><b>{place(o.from_id)} → {place(o.to_id)}</b><small>{o.goods}, {o.weight.toLocaleString('vi-VN')} kg</small></button>)}</div></div>}
        {client && client.overdue > 0 && <p className="notice red">Khách đang nợ quá hạn {fmtMoney(client.overdue)} ₫.</p>}</section>
      <div className="way-ends">{end('from', 'Lấy hàng')}<div className="way-between"><Icon name="next" size={20} />{priced && priced.km > 0 && <><b>{km(priced.km)}</b><small>chạy {span(priced.hours * 60)}</small></>}</div>{end('to', 'Giao hàng')}</div>
      <section className="panel"><h2>Hàng</h2><div className="form-grid goods"><Field label="Tên hàng"><input value={form.goods} onChange={on('goods')} maxLength={120} list="goods-known" className={tried && !form.goods.trim() ? 'invalid' : ''} /><datalist id="goods-known">{config.fleet.goods.map((g) => <option key={g} value={g} />)}</datalist></Field><Field label="Số kiện"><input value={form.packages} onChange={on('packages')} maxLength={60} placeholder="120 thùng" /></Field><Field label="Khối lượng (kg)"><input inputMode="decimal" value={form.weight} onChange={on('weight')} className={tried && !weight ? 'invalid' : ''} /></Field><Field label="Thể tích (khối)"><input inputMode="decimal" value={form.volume} onChange={on('volume')} /></Field><Field label="Ghi chú cho tài xế" wide><input value={form.note} onChange={on('note')} maxLength={300} placeholder="Cần xe nâng, chỉ nhận hàng giờ hành chính…" /></Field></div></section></div>
      <aside className="panel order-price"><h2>Tiền cước</h2><p className="price-big"><Rolling value={total} format={fmtMoney} /> ₫</p><p className="muted small">{form.price !== null ? <>Giá nhập tay. {priced?.price ? <button type="button" className="linkish" onClick={() => set('price', null)}>Lấy giá trong bảng ({fmtMoney(priced.price)})</button> : null}</> : priced?.rate ? <>Theo bảng giá: {fmtMoney(priced.rate.price)} / {UNITS[priced.rate.unit]}{priced.rate.kind && ', ' + kindName(priced.rate.kind).toLowerCase()}</> : form.to_id && weight ? 'Tuyến này chưa có trong bảng giá, nhập giá ở dưới.' : 'Giá hiện ra khi có tuyến và khối lượng.'}</p>
        <Field label="Cước vận chuyển"><MoneyInput value={price} onChange={(v) => set('price', v)} /></Field><div className="form-grid"><Field label="Phụ phí"><MoneyInput value={form.extra} onChange={(v) => set('extra', v)} /></Field><Field label="Phụ phí gì"><input value={form.extra_note} onChange={on('extra_note')} maxLength={120} placeholder="Bốc xếp" /></Field></div>
        <Field label="Thu hộ tiền hàng" hint="Tài xế thu của người nhận khi giao"><MoneyInput value={form.cod} onChange={(v) => set('cod', v)} /></Field><label className="check"><input type="checkbox" checked={form.papers} onChange={on('papers')} />Phải mang biên bản ký nhận về</label>
        <button className="button primary big" disabled={busy}><Icon name="check" />{id ? 'Lưu đơn' : 'Tạo đơn'}</button><button type="button" className="button quiet-btn" onClick={() => window.history.length > 1 ? window.history.back() : navigate('/don')}>Thôi</button></aside></div>
    {adding && <CustomerForm toast={toast} onClose={() => setAdding(false)} onSaved={(v) => { setAdding(false); set('customer_id', v); }} />}</form>;
}
