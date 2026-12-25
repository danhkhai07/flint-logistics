import { Waiting } from '../../kit/Waiting';
import { useEffect, useState, type ComponentType } from 'react';
import './fonts';
import './css/theme.css';
import './css/base.css';
import './css/logistics.css';
import './css/motion.css';
import './css/print.css';
import { Gatekeeper, Login, PasswordForm, Setup } from '../../domains/access/Access';
import { appConfig, logout } from '../../domains/access/api';
import Audit from '../../domains/access/Audit';
import Users from '../../domains/access/Users';
import { live, places } from '../../domains/transport/api';
import Billing from '../../domains/transport/Billing';
import Customers from '../../domains/transport/Customers';
import Dispatch from '../../domains/transport/Dispatch';
import { DRAWINGS } from '../../domains/transport/drawings';
import Drivers from '../../domains/transport/Drivers';
import Fleet from '../../domains/transport/Fleet';
import Live from '../../domains/transport/Live';
import Mine from '../../domains/transport/Mine';
import OrderForm from '../../domains/transport/OrderForm';
import Orders from '../../domains/transport/Orders';
import Papers from '../../domains/transport/Papers';
import Rates from '../../domains/transport/Rates';
import Report from '../../domains/transport/Report';
import { setPlaces } from '../../domains/transport/words';
import { Icon, setDrawings } from '../../kit/icons';
import { Page } from '../../kit/motion';
import { Menu, Section, useToast, type MenuLink, type PageProps } from '../../kit/ui';
import { hooks, message, read, useApi } from '../../shared/api';
import { setFormats } from '../../shared/format';
import { Link, Redirect, useLocation } from '../../shared/router';
import { can, demoRole, setDemoRole, setMe } from '../../shared/session';
import { asset } from '../../shared/site';
import type { App } from '../../shared/types.gen';
import { setAccent } from './accent';
import { RoadNav, STATIONS } from './Road';
import Settings from './Settings';
import { Tabbar, type PageLink } from './Tabbar';

setDrawings(DRAWINGS);
export interface RouteProps extends PageProps { reloadConfig: () => Promise<void> }

// What is not a step on the road of an order stands beside it. The pages of one group are heads of each other.
const FILES: { label: string; icon: string; links: MenuLink[] }[] = [
  { label: 'Chuyến của tôi', icon: 'driver', links: [['/chuyen', 'Chuyến của tôi', 'drive']] },
  { label: 'Xe', icon: 'truck', links: [['/xe', 'Xe', 'fleet|dispatch']] },
  { label: 'Tài xế', icon: 'person', links: [['/tai-xe', 'Tài xế', 'fleet|dispatch|money']] },
  { label: 'Khách hàng', icon: 'users', links: [['/khach', 'Khách hàng', 'orders|money'], ['/gia-cuoc', 'Bảng giá cước', 'orders|money']] },
  { label: 'Báo cáo', icon: 'chart', links: [['/bao-cao', 'Báo cáo', 'reports']] },
  { label: 'Cấu hình', icon: 'gear', links: [['/cau-hinh', 'Cấu hình', 'settings'], ['/tai-khoan', 'Tài khoản', 'users'], ['/nhat-ky', 'Nhật ký', 'settings']] },
];
const PAGES: Record<string, [page: ComponentType<RouteProps>, need: string]> = {
  '/': [Live, 'orders|dispatch|money|fleet'], '/don': [Orders, 'orders|dispatch|money'], '/don/moi': [OrderForm, 'orders'], '/xep-xe': [Dispatch, 'dispatch'], '/chung-tu': [Papers, 'dispatch|money'], '/thu-tien': [Billing, 'money'], '/chuyen': [Mine, 'drive'], '/xe': [Fleet, 'fleet|dispatch'], '/tai-xe': [Drivers, 'fleet|dispatch|money'],
  '/khach': [Customers, 'orders|money'], '/gia-cuoc': [Rates, 'orders|money'], '/bao-cao': [Report, 'reports'], '/cau-hinh': [Settings, 'settings'], '/tai-khoan': [Users, 'users'], '/nhat-ky': [Audit, 'settings'],
};
const lookOf = (config: App) => { setFormats(config); setMe(config.user); setAccent(config.brand.accent); document.title = config.brand.name; };

function Person({ config, onSignOut, onPassword }: { config: App; onSignOut: () => void; onPassword: () => void }) {
  const { auth, roles, user } = config;
  if (auth.mode === 'demo') return <label className="role"><span>Xem với vai trò</span><select aria-label="Bản demo, xem với vai trò" value={demoRole()} onChange={(e) => setDemoRole(e.target.value)}>{roles.map((r) => <option key={r.id} value={r.id}>{r.label}</option>)}</select></label>;
  if (auth.mode !== 'own') return <b>{user?.name}</b>;
  return <><div><b>{user?.name}</b><small>{roles.find((r) => r.id === user?.role)?.label}</small></div><Menu label="⋯" items={[{ label: 'Đổi mật khẩu', onClick: onPassword }, { label: 'Đăng xuất', onClick: onSignOut }]} /></>;
}

export default function Shell({ first: opened }: { first: App }) {
  const [config, setConfig] = useState(() => { lookOf(opened); return opened; }); const [error, setError] = useState('');
  const load = () => read(appConfig).then((c) => { lookOf(c); setConfig(c); }).catch((e: unknown) => setError(message(e))); useEffect(() => { hooks.signedOut = () => void load(); }, []);
  if (error) return <p className="empty">{error}</p>;
  if (!config.auth.signedIn) return config.auth.mode === 'host' ? <p className="empty">Đăng nhập ở trang chính rồi mở lại trang này.</p> : config.auth.setup ? <Setup config={config} onDone={() => void load()} /> : <Login config={config} onDone={() => void load()} />;
  return <Office config={config} load={load} />;
}

function Office({ config, load }: { config: App; load: () => Promise<void> }) {
  const loc = useLocation(); const path = (loc.split('?')[0] ?? '').replace(/\/$/, '') || '/'; const [toastEl, toast] = useToast(); const [password, setPassword] = useState(false);
  const [ready, setReady] = useState(false); const [error, setError] = useState(''); useEffect(() => { read(places).then((p) => { setPlaces(p.places, p.roads); setReady(true); }).catch((e: unknown) => setError(message(e))); }, []);
  const stations = STATIONS.filter((s) => can(s.need)); const files = FILES.map((f) => ({ ...f, links: f.links.filter(([, , need]) => can(need)) })).filter((f) => f.links.length); const office = stations.length > 0;
  const { data: now } = useApi(office ? live : null); const counts = now?.counts; const edit = /^\/don\/([\w-]+)\/sua$/.exec(path)?.[1]; const at = path.startsWith('/don') ? '/don' : path;
  if (!ready) return error ? <p className="empty">{error}</p> : <Waiting />;
  if (path === '/' && !office) return <Redirect to={files[0]?.links[0]?.[0] ?? '/chuyen'} />;
  const props = { config, toast, reloadConfig: load }; const [Found, need] = PAGES[path] ?? (edit ? [OrderForm, 'orders'] : [null, '']); const section = files.find((f) => f.links.some(([to]) => to === path));
  const pages: PageLink[] = [...stations, ...files.filter((f) => f.label !== 'Chuyến của tôi' || !office).flatMap((f) => f.links.map(([to, label], i) => ({ to, label, icon: i ? { '/gia-cuoc': 'tag', '/tai-khoan': 'users', '/nhat-ky': 'clock' }[to] ?? f.icon : f.icon })))];
  const person = <Person config={config} onPassword={() => setPassword(true)} onSignOut={() => void logout().then(load)} />;
  return <div className={'app' + (path === '/' ? ' on-map' : '')}>
    <header className="topbar"><Link to="/" className="brand" aria-label={config.brand.name}>{config.brand.logo && <img src={asset(config.brand.logo)} alt="" />}<span>{config.brand.name.replace(/^Flint /, '')}</span></Link>
      {office && <RoadNav stations={stations} at={at} counts={counts} />}
      <nav className="files" aria-label="Hồ sơ">{files.filter((f) => f.label !== 'Chuyến của tôi' || !office).map((f) => <Link key={f.label} to={f.links[0]![0]} aria-current={f === section ? 'page' : undefined} title={f.label}><Icon name={f.icon} size={19} /><span>{f.label}</span></Link>)}</nav><div className="me">{person}</div></header>
    <main className="content"><Page key={path} path={path}><Section.Provider value={section && { ...section, path }}>{!Found ? <p className="empty">Không tìm thấy trang. <Link to="/">Về trang đầu</Link></p> : !can(need) ? <p className="empty">Bạn không có quyền xem trang này.</p> : edit ? <OrderForm key={edit} id={edit} {...props} /> : <Found {...props} />}</Section.Provider></Page></main>
    {pages.length > 1 && <Tabbar pages={pages} at={at} loc={loc} counts={counts} person={person} />}{pages.length <= 1 && <div className="me alone">{person}</div>}
    {toastEl}{password && <PasswordForm toast={toast} onClose={() => setPassword(false)} />}<Gatekeeper config={config} /></div>;
}
