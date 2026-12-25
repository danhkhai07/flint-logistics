// The companies that send goods.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { List } from '../../kit/list';
import { Combo, Field, Menu, Modal, MoneyInput, PageHead, useForm, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay, fmtMoney, normalize } from '../../shared/format';
import { navigate, navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { CustomerView, OrderView } from '../../shared/types.gen';
import { customers, orders, saveCustomer } from './api';
import { Call, Fact } from './bits';
import { StateOf } from './Orders';
import { useAct } from './Steps';
import { place, placeChoices, road } from './words';

const show = (id: string) => { replaceUrl('/khach' + (id && '?open=' + id)); navigateSoft(); };
export default function Customers({ toast }: PageProps) {
  const { data, error } = useApi(customers); const open = useParam('open') ?? ''; const [q, setQ] = useState(''); const [form, setForm] = useState<CustomerView | 'new' | null>(null); const one = data?.rows.find((c) => c.id === open);
  const rows = data?.rows.filter((c) => !q || normalize([c.name, c.code, c.phone, c.contact].join(' ')).includes(normalize(q))).sort((a, b) => Number(b.active) - Number(a.active) || b.orders - a.orders).map((c) => ({ ...c, dim: !c.active }));
  return <><PageHead title="Khách hàng">{can('orders') && <button className="button primary" onClick={() => setForm('new')}><Icon name="plus" size={18} />Thêm khách</button>}</PageHead>
    <List name="customers" rows={rows} error={error} onOpen={(c) => show(c.id)} search={{ q, onQ: setQ, placeholder: 'Tên, mã, số điện thoại…', fields: [], values: {}, onChange: () => {} }} none={{ icon: 'users', title: 'Chưa có khách hàng', note: 'Thêm khách để tạo đơn chở hàng.' }}
      columns={[{ key: 'name', title: 'Khách hàng', at: 'main', cell: (c) => <><b>{c.name}</b><small>{c.code}</small></> }, { key: 'contact', title: 'Liên hệ', at: 'sub', cell: (c) => <>{c.contact}<small>{c.phone}</small></> }, { key: 'place', title: 'Ở', cell: (c) => place(c.place_id) }, { key: 'orders', title: 'Đơn 2 tháng qua', num: true, at: 'more', cell: (c) => c.orders }, { key: 'debt', title: 'Đang nợ', num: true, at: 'end', cell: (c) => <><b>{fmtMoney(c.debt)}</b>{c.overdue > 0 && <small className="text-danger">quá hạn {fmtMoney(c.overdue)}</small>}</> }, { key: 'unbilled', title: 'Chưa lập bảng kê', num: true, cell: (c) => fmtMoney(c.unbilled) }]} />
    {one && <CustomerSheet c={one} onEdit={() => setForm(one)} />}{form && <CustomerForm c={form === 'new' ? undefined : form} toast={toast} onClose={() => setForm(null)} onSaved={() => setForm(null)} />}</>;
}
function CustomerSheet({ c, onEdit }: { c: CustomerView; onEdit: () => void }) {
  const { data } = useApi(orders(c.id)); const list: OrderView[] = [...data?.rows ?? []].sort((a, b) => a.pickup_at < b.pickup_at ? 1 : -1).slice(0, 12);
  return <Modal sheet title={c.name} onClose={() => show('')} footer={<>{can('orders') && <Menu items={[{ label: 'Sửa thông tin', onClick: onEdit }, { label: 'Bảng giá của khách', onClick: () => navigate('/gia-cuoc?khach=' + c.id) }]} />}{can('money') && (c.debt > 0 || c.unbilled > 0) && <button className="button primary" onClick={() => navigate('/thu-tien?khach=' + c.id)}><Icon name="money" size={18} />Thu tiền</button>}</>}><div className="trip-in">
    <div className="trip-who"><span><b>{c.contact || c.name}</b><small>{[place(c.place_id), c.address].filter(Boolean).join(', ')}</small></span><Call phone={c.phone} /></div><dl className="facts"><Fact label="Đang nợ" tone={c.overdue ? 'warn' : ''}>{fmtMoney(c.debt)} ₫{c.overdue > 0 && <small className="text-danger">quá hạn {fmtMoney(c.overdue)}</small>}</Fact><Fact label="Trả tiền trong">{c.term_days} ngày</Fact><Fact label="Đơn gần nhất">{fmtDay(c.last_day) || 'Chưa có'}</Fact>{c.tax_code && <Fact label="Mã số thuế">{c.tax_code}</Fact>}</dl>{c.note && <p className="notice">{c.note}</p>}
    {list.length > 0 && <section className="sheet-part"><header><h3>Đơn gần đây</h3></header><ul className="mini-orders">{list.map((o) => <li key={o.id}><button type="button" onClick={() => navigate('/don?open=' + o.id)}><span><b>{road(o)}</b><small>{o.number} · {o.goods}</small></span><StateOf o={o} /></button></li>)}</ul></section>}</div></Modal>;
}
export function CustomerForm({ c, toast, onClose, onSaved }: { c?: CustomerView; toast: PageProps['toast']; onClose: () => void; onSaved: (id: string) => void }) {
  const { form, on, set } = useForm({ name: c?.name ?? '', contact: c?.contact ?? '', phone: c?.phone ?? '', place_id: c?.place_id ?? '', address: c?.address ?? '', tax_code: c?.tax_code ?? '', term_days: String(c?.term_days ?? 15), opening: c?.opening ?? 0, active: c?.active ?? true, note: c?.note ?? '' }); const { busy, act } = useAct(toast);
  const save = async (e: FormEvent) => { e.preventDefault(); e.stopPropagation(); let id = c?.id ?? ''; if (await act(async () => { id = (await saveCustomer(c?.id, form)).id || id; }, c ? 'Đã lưu khách hàng.' : 'Đã thêm ' + form.name + '.')) onSaved(id); };
  return <Modal title={c ? 'Sửa khách hàng' : 'Thêm khách hàng'} onClose={onClose}><form className="stack" onSubmit={(e) => void save(e)}><div className="form-grid"><Field label="Tên công ty hoặc người gửi" wide><input required autoFocus value={form.name} onChange={on('name')} maxLength={160} /></Field><Field label="Người liên hệ"><input value={form.contact} onChange={on('contact')} maxLength={80} /></Field><Field label="Điện thoại"><input type="tel" value={form.phone} onChange={on('phone')} maxLength={30} /></Field><Field label="Tỉnh, thành phố"><Combo label="Tỉnh, thành phố" value={form.place_id} options={placeChoices()} onPick={(v) => set('place_id', v)} placeholder="Gõ tên nơi" /></Field><Field label="Địa chỉ"><input value={form.address} onChange={on('address')} maxLength={300} /></Field><Field label="Mã số thuế"><input value={form.tax_code} onChange={on('tax_code')} maxLength={20} /></Field><Field label="Trả tiền trong (ngày)"><input type="number" min="0" max="365" value={form.term_days} onChange={on('term_days')} /></Field><Field label="Nợ đầu kỳ" hint="Nợ từ trước khi dùng phần mềm"><MoneyInput value={form.opening} onChange={(v) => set('opening', v)} /></Field><Field label="Ghi chú"><input value={form.note} onChange={on('note')} maxLength={300} /></Field></div>
    {c && <label className="check"><input type="checkbox" checked={form.active} onChange={on('active')} />Còn làm việc với khách này</label>}<div className="page-actions ends"><button type="button" className="button keep" onClick={onClose}>Thôi</button><button className="button primary" disabled={busy}>Lưu</button></div></form></Modal>;
}
