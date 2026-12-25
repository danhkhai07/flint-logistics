// A month in figures: what came in, what is left, and which truck, customer and road it came from. One colour carries every bar; red marks only a truck that drinks too much.
import { useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { PageHead, Tabs, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { can } from '../../shared/session';
import type { ReportView, Share } from '../../shared/types.gen';
import { report } from './api';
import { Plate, TruckPicture } from './bits';
import { costName, dayName, km, pct, short, today } from './words';

const turn = (month: string, by: number) => { const [y = 0, m = 0] = month.split('-').map(Number); return new Date(Date.UTC(y, m - 1 + by, 1)).toISOString().slice(0, 7); };
const change = (now: number, was: number) => was > 0 ? Math.round((now / was - 1) * 100) : null;
function Against({ now, was, less }: { now: number; was: number; less?: boolean }) { const n = change(now, was); return n === null ? null : <small className={(less ? n > 5 : n < -5) ? 'text-danger' : ''}>{n === 0 ? 'bằng' : n > 0 ? `hơn ${n}%` : `kém ${-n}%`} tháng trước</small>; }

export default function Report(_: PageProps) {
  const now = today().slice(0, 7); const [month, setMonth] = useState(Number(today().slice(8)) > 3 ? now : turn(now, -1)); /* the first days of a month say little yet */ const { data: r, error } = useApi(report(month)); const [by, setBy] = useState<'trucks' | 'customers' | 'roads'>('trucks'); const [y, m] = month.split('-');
  const head = <PageHead title="Báo cáo"><div className="month-turn"><button type="button" className="icon-btn back" aria-label="Tháng trước" onClick={() => setMonth(turn(month, -1))}><Icon name="next" size={18} /></button><b>Tháng {Number(m)}, {y}</b><button type="button" className="icon-btn" aria-label="Tháng sau" disabled={month >= now} onClick={() => setMonth(turn(month, 1))}><Icon name="next" size={18} /></button></div></PageHead>;
  if (!r) return <>{head}<div className="home-wait" data-wait>{error ? <p className="empty">{error}</p> : <><i /><i /></>}</div></>;
  const t = r.total; const b = r.before; const seesCost = can('cost'); const kinds = Object.entries(r.by_kind).filter(([, v]) => v > 0).sort((x, z) => z[1] - x[1]); const most = kinds[0]?.[1] ?? 1;
  return <>{head}<div className="report">
    <section className="panel report-top"><div className="lead"><h2>{seesCost ? 'Lãi sau chi phí' : 'Doanh thu cước'}</h2><p>{fmtMoney(seesCost ? t.profit : t.freight)} ₫</p><Against now={seesCost ? t.profit : t.freight} was={seesCost ? b.profit : b.freight} /></div><dl>{seesCost && <div><dt>Doanh thu cước</dt><dd>{short(t.freight)}</dd><Against now={t.freight} was={b.freight} /></div>}<div><dt>Chuyến đã xong</dt><dd>{t.trips}</dd><small>{km(t.km)}</small></div><div><dt>Giao đúng hẹn</dt><dd>{t.orders ? pct(t.on_time / t.orders) : '–'}</dd><small>{t.on_time} trên {t.orders} đơn</small></div><div><dt>Chạy rỗng</dt><dd>{t.km ? pct(t.empty / t.km) : '–'}</dd><Against less now={t.km ? t.empty / t.km : 0} was={b.km ? b.empty / b.km : 0} /></div><div><dt>Xe đầy trung bình</dt><dd>{pct(t.fill)}</dd><small>lúc nặng nhất</small></div></dl></section>
    <section className="panel report-days"><header><h2>Doanh thu cước từng ngày</h2><small>tính theo ngày xong chuyến</small></header><Days days={r.days} profit={seesCost} /></section>
    {seesCost && <section className="panel report-costs"><header><h2>Tiền đi đâu</h2><b>{fmtMoney(t.costs)} ₫</b></header><ul className="ranks">{kinds.map(([k, v]) => <li key={k}><span>{costName(k)}</span><i><span style={{ width: Math.max(1, v / most * 100) + '%' }} /></i><b>{short(v)}</b><small>{pct(v / Math.max(1, t.costs))}</small></li>)}</ul></section>}
    <section className="panel report-by"><Tabs label="Xem theo" value={by} onChange={setBy} tabs={[['trucks', 'Theo xe', r.trucks.length], ['customers', 'Theo khách', r.customers.length], ['roads', 'Theo tuyến', r.roads.length]]} /><By rows={r[by]} by={by} cost={seesCost} /></section></div></>;
}

function Days({ days, profit }: { days: ReportView['days']; profit: boolean }) {
  const [on, setOn] = useState(-1); const top = Math.max(1, ...days.map((d) => d.freight)); const step = [1, 2, 5, 10, 20, 50, 100, 200, 500, 1000].map((x) => x * 1e6).find((x) => top / x <= 4) ?? top; const max = Math.ceil(top / step) * step; const d = days[on];
  return <div className="days-chart" onMouseLeave={() => setOn(-1)}><div className="days-grid" aria-hidden="true">{Array.from({ length: Math.round(max / step) + 1 }, (_, i) => <span key={i} style={{ bottom: i * step / max * 100 + '%' }}>{i ? short(i * step) : '0'}</span>)}</div>
    <div className="flow-bars">{days.map((x, i) => <button key={x.day} type="button" className={i === on ? 'on' : ''} aria-label={`${dayName(x.day)}: ${fmtMoney(x.freight)} đồng`} onMouseEnter={() => setOn(i)} onFocus={() => setOn(i)} onClick={() => setOn(i)}><span style={{ height: x.freight / max * 100 + '%' }} /><em>{i % (days.length > 16 ? 5 : 2) === 0 ? Number(x.day.slice(8)) : ''}</em></button>)}</div>
    {d && <div className="flow-tip" style={{ left: Math.min(84, Math.max(12, (on + .5) / days.length * 100)) + '%' }}><b>{fmtMoney(d.freight)} ₫</b><small>{dayName(d.day)}{profit && `, còn lại ${short(d.profit)}`}</small></div>}</div>;
}

function By({ rows, by, cost }: { rows: Share[]; by: string; cost: boolean }) {
  const [all, setAll] = useState(false); const top = Math.max(1, ...rows.map((r) => r.freight)); const list = all ? rows : rows.slice(0, 10); const trucks = by === 'trucks'; const head = (text: string, on = true): ReactNode => on && <th className="num">{text}</th>;
  return <><div className="table-wrap"><table className="table"><thead><tr><th>{trucks ? 'Xe' : by === 'customers' ? 'Khách hàng' : 'Tuyến'}</th><th>Cước</th>{head('Còn lại', cost)}{head('Đơn')}{head('Đúng hẹn')}{head('Chạy rỗng', trucks)}{head('Đầy xe', trucks)}{head('Dầu / 100 km', trucks)}</tr></thead><tbody>{list.map((r) => { const over = r.fuel > 0 && r.used > r.fuel * 1.1; return <tr key={r.id}><td>{trucks ? <span className="report-truck"><TruckPicture kind={r.kind} /><Plate>{r.label}</Plate></span> : <b>{r.label}</b>}</td><td className="bar-cell"><b>{fmtMoney(r.freight)}</b><i><span style={{ width: r.freight / top * 100 + '%' }} /></i></td>{cost && <td className={'num' + (r.profit < 0 ? ' text-danger' : '')}>{fmtMoney(r.profit)}</td>}<td className="num">{r.orders}</td><td className="num">{r.orders ? pct(r.on_time / r.orders) : '–'}</td>{trucks && <><td className="num">{r.km ? pct(r.empty / r.km) : '–'}</td><td className="num">{r.trips ? pct(r.fill) : '–'}</td><td className={'num' + (over ? ' text-danger' : '')}>{r.used ? <>{r.used.toLocaleString('vi-VN')} lít<small className={over ? 'text-danger' : ''}>định mức {r.fuel}</small></> : '–'}</td></>}</tr>; })}</tbody></table></div>{rows.length > list.length && <p className="more"><button type="button" className="linkish" onClick={() => setAll(true)}>Xem đủ {rows.length} dòng</button></p>}</>;
}
