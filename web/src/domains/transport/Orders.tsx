// Every order of the last two months, by where it stands on its road.
import { useMemo, useState } from 'react';
import { Icon } from '../../kit/icons';
import { List } from '../../kit/list';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, normalize } from '../../shared/format';
import { Link, navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { OrderView } from '../../shared/types.gen';
import { orders } from './api';
import { Late, Plate } from './bits';
import { OrderSheet } from './OrderSheet';
import { dayName, dayOf, kg, near, ORDER_STATES, place, today } from './words';

type Where = 'open' | 'waiting' | 'planned' | 'moving' | 'delivered' | 'cancelled';
const PAGE = 60;
export function StateOf({ o }: { o: OrderView }) {
  if (o.trouble && o.status !== 'delivered') return <span className="order-state bad"><b>{o.trouble}</b><small>{o.plate}</small></span>;
  if (o.status === 'delivered') return <span className="order-state"><span>Đã giao <b>{near(o.delivered_at)}</b></span>{o.late > 0 ? <Late minutes={o.late} /> : o.papers && !o.papers_at ? <small>chờ biên bản</small> : null}</span>;
  if (o.status === 'planned' || o.status === 'moving') return <span className="order-state"><span>{o.status === 'moving' ? 'Đang chở' : 'Đã có xe'}{o.eta && <>, giao <b>{near(o.eta)}</b></>}</span><Late minutes={o.late} /></span>;
  return <span className={'order-state ' + o.status}><b>{ORDER_STATES[o.status]}</b>{o.status === 'waiting' && new Date(o.pickup_at) < new Date() && <Late minutes={(Date.now() - new Date(o.pickup_at).getTime()) / 6e4} word="quá giờ lấy" />}</span>;
}

export default function Orders({ config, toast }: PageProps) {
  const { data, error } = useApi(orders()); const [where, setWhere] = useState<Where>('open'); const [q, setQ] = useState(''); const [values, setValues] = useState({ customer: '' as string }); const [count, setCount] = useState(PAGE); const open = useParam('open') ?? ''; const show = (id: string) => { replaceUrl('/don' + (id && '?open=' + id)); navigateSoft(); };
  const all = data?.rows; const fits = (o: OrderView, w: Where) => w === 'open' ? o.status !== 'delivered' && o.status !== 'cancelled' : o.status === w;
  const found = useMemo(() => all?.filter((o) => (!q || normalize([o.number, o.customer, o.goods, o.plate, o.driver, place(o.from_id), place(o.to_id), o.to_address, o.to_contact].join(' ')).includes(normalize(q))) && (!values.customer || o.customer_id === values.customer)), [all, q, values]);
  const rows = found?.filter((o) => fits(o, where)).sort((a, b) => where === 'delivered' ? ((a.delivered_at ?? '') < (b.delivered_at ?? '') ? 1 : -1) : a.pickup_at < b.pickup_at ? -1 : 1);
  const n = (w: Where) => found?.filter((o) => fits(o, w)).length; const customers = useMemo(() => [...new Map(all?.map((o) => [o.customer_id, o.customer]))].sort((a, b) => a[1].localeCompare(b[1])), [all]);
  const day = (o: OrderView) => where === 'delivered' ? dayOf(o.delivered_at ?? o.pickup_at) : dayOf(o.pickup_at);
  return <><PageHead title="Đơn hàng" sub="Từ lúc khách gọi đến khi giao xong">{can('orders') && <Link className="button primary" to="/don/moi"><Icon name="plus" size={18} />Tạo đơn</Link>}</PageHead>
    <List name="orders" rows={rows?.slice(0, count)} count={rows?.length} onMore={() => setCount(count + PAGE)} error={error} onOpen={(o) => show(o.id)} group={{ of: (o) => { const d = day(o); return [d, (d === today() ? 'Hôm nay, ' : '') + dayName(d)]; }, partial: (rows?.length ?? 0) > count, note: (g) => `${g.length} đơn · ${kg(g.reduce((s, o) => s + o.weight, 0))}` }}
      tabs={{ label: 'Trạng thái', value: where, home: 'open', onChange: (w) => { setWhere(w); setCount(PAGE); }, tabs: [['open', 'Đang làm', n('open')], ['waiting', 'Chờ xe', n('waiting')], ['planned', 'Đã có xe', n('planned')], ['moving', 'Đang chở', n('moving')], ['delivered', 'Đã giao', n('delivered')], ['cancelled', 'Đã hủy', n('cancelled')]] }}
      search={{ q, onQ: (v) => { setQ(v); setCount(PAGE); }, placeholder: 'Mã đơn, khách, nơi đến, biển số…', values, onChange: setValues, fields: [{ key: 'customer', label: 'Khách hàng', type: 'select', options: customers }] }} none={{ icon: 'order', title: 'Chưa có đơn nào', note: 'Tạo đơn khi khách gọi chở hàng.' }}
      columns={[{ key: 'road', title: 'Tuyến', at: 'main', cell: (o) => <span className="order-road"><b>{place(o.from_id)}<Icon name="next" size={14} />{place(o.to_id)}</b><small>{o.number}</small></span> }, { key: 'customer', title: 'Khách và hàng', at: 'sub', cell: (o) => <>{o.customer}<small>{o.goods}{o.packages && ' · ' + o.packages}</small></> }, { key: 'kg', title: 'Khối lượng', at: 'end', num: true, cell: (o) => <b>{kg(o.weight)}</b> },
        { key: 'when', title: 'Lấy, hẹn giao', cell: (o) => <>{near(o.pickup_at)}<small>giao trước {near(o.deliver_by)}</small></> }, { key: 'truck', title: 'Xe', at: 'more', cell: (o) => o.plate ? <span className="order-truck"><Plate>{o.plate}</Plate><small>{o.driver}</small></span> : <span className="muted">Chưa có</span> }, { key: 'state', title: 'Tình trạng', at: 'side', cell: (o) => <StateOf o={o} /> }, { key: 'price', title: 'Cước', num: true, cell: (o) => <b>{fmtMoney(o.worth)}</b> }]} />
    {open && <OrderSheet key={open} id={open} config={config} toast={toast} onClose={() => show('')} />}</>;
}
