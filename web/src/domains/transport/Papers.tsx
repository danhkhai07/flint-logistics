// Signed papers that are still with the drivers. Without them a customer does not pay, so they are asked for driver by driver.
import { useMemo, useState } from 'react';
import { Icon } from '../../kit/icons';
import { useRows } from '../../kit/motion';
import { PageHead, Search, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney, normalize } from '../../shared/format';
import type { OrderView } from '../../shared/types.gen';
import { markPapers, papers } from './api';
import { Nothing, Plate } from './bits';
import { OrderSheet } from './OrderSheet';
import { useAct } from './Steps';
import { near, road } from './words';

export default function Papers({ config, toast }: PageProps) {
  const { data, error } = useApi(papers); const [picked, setPicked] = useState<string[]>([]); const [open, setOpen] = useState(''); const [q, setQ] = useState(''); const { busy, act } = useAct(toast); const box = useRows<HTMLDivElement>();
  const groups = useMemo(() => {
    const by = new Map<string, OrderView[]>(); for (const o of data?.rows ?? []) if (!q || normalize([o.number, o.customer, o.driver, o.plate].join(' ')).includes(normalize(q))) by.set(o.driver || o.plate, [...by.get(o.driver || o.plate) ?? [], o]);
    return [...by].map(([name, rows]) => ({ name, rows: rows.sort((a, b) => b.days - a.days), days: Math.max(...rows.map((o) => o.days)) })).sort((a, b) => b.days - a.days);
  }, [data, q]);
  if (!data) return <><PageHead title="Chứng từ" /><div className="home-wait" data-wait>{error ? <p className="empty">{error}</p> : <><i /><i /></>}</div></>;
  const old = data.rows.filter((o) => o.days > data.days); const stuck = data.rows.reduce((n, o) => n + o.worth, 0); const here = picked.filter((id) => data.rows.some((o) => o.id === id)); const toggle = (ids: string[]) => setPicked((l) => ids.every((x) => l.includes(x)) ? l.filter((x) => !ids.includes(x)) : [...new Set([...l, ...ids])]);
  const take = async (ids: string[]) => { if (await act(() => markPapers(ids), `Đã nhận biên bản của ${ids.length} đơn.`)) setPicked([]); };
  return <><PageHead title="Chứng từ" sub="Biên bản đã ký còn nằm ở tài xế, chưa về thì chưa lập bảng kê thu tiền được">{data.rows.length > 6 && <Search value={q} onChange={setQ} placeholder="Tài xế, khách, mã đơn…" />}</PageHead>
    {!data.rows.length ? <section className="panel"><Nothing picture="clipboard" title="Biên bản đã về đủ">Đơn giao xong mà cần biên bản sẽ hiện ở đây.</Nothing></section> : <>
      <div className="paper-top"><p className="hero-num"><b>{data.rows.length}</b><span>biên bản chưa về<small>{groups.length} người đang giữ</small></span></p><dl><div><dt>Tiền cước đang chờ</dt><dd>{fmtMoney(stuck)} ₫</dd></div><div className={old.length ? 'warn' : ''}><dt>Quá {data.days} ngày</dt><dd>{old.length} đơn</dd></div></dl></div>
      <div className="paper-groups" ref={box}>{groups.map((g) => { const ids = g.rows.map((o) => o.id); const on = ids.filter((x) => here.includes(x)).length; return <section key={g.name} data-key={g.name} className="panel paper-group"><header><span><b>{g.name}</b><Plate>{g.rows[0]?.plate}</Plate></span><button type="button" className="linkish" onClick={() => toggle(ids)}>{on === ids.length ? 'Bỏ chọn' : 'Chọn hết'}</button></header>
        <ul>{g.rows.map((o) => <li key={o.id}><label><input type="checkbox" checked={here.includes(o.id)} onChange={() => toggle([o.id])} /><span><b>{road(o)}</b><small>{o.customer}</small></span><em className={o.days > data.days ? 'late' : ''}>{o.days ? o.days + ' ngày' : 'hôm nay'}<small>giao {near(o.delivered_at)}</small></em></label><button type="button" className="icon-btn" aria-label={'Mở ' + o.number} onClick={() => setOpen(o.id)}><Icon name="next" size={16} /></button></li>)}</ul></section>; })}</div>
      {here.length > 0 && <div className="take-bar"><span><b>{here.length} biên bản</b><small>{fmtMoney(data.rows.filter((o) => here.includes(o.id)).reduce((n, o) => n + o.worth, 0))} ₫ tiền cước</small></span><button type="button" className="button" onClick={() => setPicked([])}>Bỏ chọn</button><button type="button" className="button primary" disabled={busy} onClick={() => void take(here)}><Icon name="check" size={18} />Đã nhận đủ</button></div>}</>}
    {open && <OrderSheet id={open} config={config} toast={toast} onClose={() => setOpen('')} />}</>;
}
