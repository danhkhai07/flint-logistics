// The agreed prices, road by road. An order takes the price of its customer first, then the one for everybody.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { List } from '../../kit/list';
import { Combo, Field, Modal, MoneyInput, PageHead, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, normalize } from '../../shared/format';
import { useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { PriceUnit, RateView, TruckKind } from '../../shared/types.gen';
import { customers, rates, removeRate, saveRate } from './api';
import { useAct } from './Steps';
import { kindName, KINDS, km, place, placeChoices, UNITS } from './words';

export default function Rates({ toast }: PageProps) {
  const { data, error } = useApi(rates); const asked = useParam('khach') ?? ''; const [q, setQ] = useState(''); const [values, setValues] = useState({ customer: asked }); const [form, setForm] = useState<RateView | 'new' | null>(null);
  const names = [...new Map(data?.rows.filter((r) => r.customer_id).map((r) => [r.customer_id, r.customer]))].sort((a, b) => a[1].localeCompare(b[1])); const rows = data?.rows.filter((r) => (!values.customer || r.customer_id === values.customer) && (!q || normalize([r.customer, place(r.from_id), place(r.to_id)].join(' ')).includes(normalize(q)))).sort((a, b) => place(a.from_id).localeCompare(place(b.from_id)) || a.km - b.km);
  return <><PageHead title="Bảng giá cước" sub="Tạo đơn là có giá ngay. Giá riêng của khách được dùng trước giá chung.">{can('orders') && <button className="button primary" onClick={() => setForm('new')}><Icon name="plus" size={18} />Thêm giá</button>}</PageHead>
    <List name="rates" rows={rows} error={error} onOpen={can('orders') ? setForm : undefined} group={{ of: (r) => [r.from_id, 'Từ ' + place(r.from_id)] }} search={{ q, onQ: setQ, placeholder: 'Nơi đi, nơi đến, khách…', values, onChange: setValues, fields: [{ key: 'customer', label: 'Khách hàng', type: 'select', options: names }] }} none={{ icon: 'tag', title: 'Chưa có giá nào', note: 'Thêm giá cho các tuyến hay chạy.' }}
      columns={[{ key: 'to', title: 'Đến', at: 'main', cell: (r) => <><b>{place(r.to_id)}</b><small>{km(r.km)}</small></> }, { key: 'who', title: 'Áp dụng cho', at: 'sub', cell: (r) => r.customer || <span className="muted">Mọi khách</span> }, { key: 'kind', title: 'Loại xe', at: 'side', cell: (r) => r.kind ? kindName(r.kind) : <span className="muted">Mọi loại xe</span> }, { key: 'price', title: 'Giá', num: true, at: 'end', cell: (r) => <><b>{fmtMoney(r.price)}</b><small>mỗi {UNITS[r.unit]}</small></> }, { key: 'least', title: 'Ít nhất', num: true, cell: (r) => r.least > 0 ? fmtMoney(r.least) : '' }]} />
    {form && <RateForm r={form === 'new' ? null : form} customer={values.customer} toast={toast} onClose={() => setForm(null)} />}</>;
}
function RateForm({ r, customer, toast, onClose }: { r: RateView | null; customer: string; toast: PageProps['toast']; onClose: () => void }) {
  const { data } = useApi(customers); const { form, on, set } = useForm({ customer_id: r?.customer_id ?? customer, from_id: r?.from_id ?? 'hcm', to_id: r?.to_id ?? '', kind: (r?.kind ?? '') as TruckKind, unit: r?.unit ?? 'trip' as PriceUnit, price: r?.price ?? 0, least: r?.least ?? 0 }); const { busy, act } = useAct(toast);
  const save = async (e: FormEvent) => { e.preventDefault(); if (await act(() => saveRate(r?.id, form), 'Đã lưu giá.')) onClose(); };
  return <Modal title={r ? 'Sửa giá cước' : 'Thêm giá cước'} onClose={onClose}><form className="stack" onSubmit={(e) => void save(e)}><div className="form-grid"><Field label="Từ"><Combo label="Từ" value={form.from_id} options={placeChoices()} onPick={(v) => set('from_id', v)} /></Field><Field label="Đến"><Combo label="Đến" value={form.to_id} options={placeChoices()} onPick={(v) => set('to_id', v)} placeholder="Gõ tên nơi" /></Field><Field label="Khách hàng"><select value={form.customer_id} onChange={on('customer_id')}><option value="">Mọi khách</option>{data?.rows.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select></Field><Field label="Loại xe"><select value={form.kind} onChange={on('kind')}><option value="">Mọi loại xe</option>{Object.entries(KINDS).map(([k, l]) => <option key={k} value={k}>{l}</option>)}</select></Field></div>
    <div className="field"><span>Tính theo</span><div className="pills">{(Object.keys(UNITS) as PriceUnit[]).map((u) => <button key={u} type="button" aria-pressed={form.unit === u} onClick={() => set('unit', u)}>Mỗi {UNITS[u]}</button>)}</div></div><div className="form-grid"><Field label={'Giá mỗi ' + UNITS[form.unit]}><MoneyInput className="big-input" value={form.price} onChange={(v) => set('price', v)} /></Field>{form.unit !== 'trip' && <Field label="Thấp nhất một đơn"><MoneyInput className="big-input" value={form.least} onChange={(v) => set('least', v)} /></Field>}</div>
    <div className="page-actions ends">{r && <button type="button" className="button danger keep" disabled={busy} onClick={() => { if (window.confirm('Xóa giá này?')) void act(() => removeRate(r.id), 'Đã xóa giá.').then((ok) => { if (ok) onClose(); }); }}>Xóa</button>}<button type="button" className="button keep" onClick={onClose}>Thôi</button><button className="button primary" disabled={busy || !form.to_id || !form.price}>Lưu</button></div></form></Modal>;
}
