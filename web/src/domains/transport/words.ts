// How people in a transport company say things: hours, distances, weights, and the names of trucks and states.
import { toLocalInput } from '../../shared/format';
import type { CostKind, Event, OrderStatus, Place, PriceUnit, TripStatus, TruckKind } from '../../shared/types.gen';

export const KINDS: Record<TruckKind, string> = { bike: 'Xe máy', van: 'Xe van', light: 'Tải nhẹ', medium: 'Tải trung', heavy: 'Tải nặng', cold: 'Xe lạnh', container: 'Đầu kéo container', flatbed: 'Đầu kéo mooc sàn' };
export const kindName = (kind: string) => KINDS[kind as TruckKind] ?? 'Xe';
export const ORDER_STATES: Record<OrderStatus, string> = { waiting: 'Chờ xếp xe', planned: 'Đã có xe', moving: 'Đang chở', delivered: 'Đã giao', cancelled: 'Đã hủy' };
export const TRIP_STATES: Record<TripStatus, string> = { ready: 'Chưa xuất phát', running: 'Đang chạy', done: 'Đã xong', cancelled: 'Đã hủy' };
export const COSTS: Record<CostKind, string> = { fuel: 'Dầu', toll: 'Cầu đường', load: 'Bốc xếp', park: 'Bến bãi', repair: 'Sửa xe', fine: 'Phạt', food: 'Ăn nghỉ', other: 'Khác' };
export const costName = (kind: string) => kind === 'pay' ? 'Lương chuyến' : kind === 'hire' ? 'Thuê xe ngoài' : COSTS[kind as CostKind] ?? kind;
export const UNITS: Record<PriceUnit, string> = { trip: 'chuyến', ton: 'tấn', m3: 'khối' };
export const PAPERS: Record<string, string> = { inspection: 'Đăng kiểm', insurance: 'Bảo hiểm', permit: 'Phù hiệu', licence: 'Bằng lái' };

// ---------- places ----------

let known = new Map<string, Place>(); let all: Place[] = []; let joined: string[][] = [];
export function setPlaces(list: Place[], roads: string[][]) { all = list; joined = roads; known = new Map(list.map((p) => [p.id, p])); }
export const placeList = () => all;
export const roadList = () => joined;
export const placeAt = (id: string) => known.get(id);
export const place = (id: string) => known.get(id)?.name ?? '';
export const placeChoices = () => all.map((p) => ({ id: p.id, label: p.name, sub: p.hint }));
export const road = (o: { from_id: string; to_id: string }) => `${place(o.from_id)} → ${place(o.to_id)}`;

// ---------- time ----------

const pad = (n: number) => String(n).padStart(2, '0');
const DAYS = ['Chủ nhật', 'Thứ 2', 'Thứ 3', 'Thứ 4', 'Thứ 5', 'Thứ 6', 'Thứ 7'];
/** 2026-12-25 -> "Thứ 6, 25/12" */
export function dayName(day: string) { const d = new Date(day + 'T00:00:00Z'); return `${DAYS[d.getUTCDay()]}, ${pad(d.getUTCDate())}/${pad(d.getUTCMonth() + 1)}`; }
export const dayOf = (iso: string) => toLocalInput(iso).slice(0, 10);
export const today = () => toLocalInput().slice(0, 10);
export const plusDays = (day: string, n: number) => { const d = new Date(day + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() + n); return d.toISOString().slice(0, 10); };
export const clock = (iso: string | null | undefined) => iso ? toLocalInput(iso).slice(11, 16) : '';
/** "14:30", "mai 07:00", "hôm qua 17:00", "28/12 08:00" */
export function near(iso: string | null | undefined) {
  if (!iso) return ''; const day = dayOf(iso); const now = today();
  return (day === now ? '' : day === plusDays(now, 1) ? 'mai ' : day === plusDays(now, -1) ? 'hôm qua ' : day.slice(8) + '/' + day.slice(5, 7) + ' ') + clock(iso);
}
export const hoursFrom = (iso: string, from = Date.now()) => (new Date(iso).getTime() - from) / 36e5;
/** 130 -> "2 giờ 10" */
export function span(minutes: number) {
  const m = Math.round(Math.abs(minutes)); if (m < 60) return m + ' phút'; const h = Math.floor(m / 60);
  return h >= 48 ? Math.round(h / 24) + ' ngày' : h + ' giờ' + (m % 60 && h < 10 ? ' ' + pad(m % 60) : '');
}
export const since = (iso: string) => { const m = -hoursFrom(iso) * 60; return m < 2 ? 'vừa xong' : span(m) + ' trước'; };

// ---------- amounts ----------

const say = (n: number, digits: number) => n.toLocaleString('vi-VN', { maximumFractionDigits: digits });
export const kg = (n: number) => n >= 1000 ? say(n / 1000, 1) + ' tấn' : say(n, 0) + ' kg';
export const m3 = (n: number) => say(n, 1) + ' khối';
export const km = (n: number) => say(Math.round(n), 0) + ' km';
export const pct = (n: number) => Math.round(n * 100) + '%';
/** 12500000 -> "12,5 tr" */
export const short = (n: number) => Math.abs(n) >= 1e9 ? say(n / 1e9, 2) + ' tỷ' : Math.abs(n) >= 1e6 ? say(n / 1e6, 1) + ' tr' : Math.abs(n) >= 1e3 ? say(n / 1e3, 0) + 'k' : say(n, 0);
export const goodsOf = (o: { goods: string; packages: string; weight: number }) => [o.goods, o.packages, kg(o.weight)].filter(Boolean).join(' · ');

// ---------- the story of an order or a trip ----------

const STORY: Record<string, (text: string) => string> = {
  made: () => 'Nhận đơn', cancel: (t) => 'Đã hủy' + (t && ': ' + t), release: (t) => `Bỏ ${t} khỏi chuyến`, planned: (t) => 'Xếp vào ' + t, papers: () => 'Biên bản đã về', papers_undo: () => 'Biên bản chưa về', bill: (t) => 'Lên bảng kê ' + t,
  start: () => 'Xuất phát', arrive: (t) => 'Tới ' + t, pick: () => 'Lấy hàng xong', drop: (t) => 'Giao xong' + (t && ', người nhận: ' + t), trouble: (t) => 'Sự cố: ' + t, clear: () => 'Sự cố đã xong', end: () => 'Kết thúc chuyến', settle: () => 'Đã quyết toán',
};
export const tellOf = (e: Event) => STORY[e.kind]?.(e.text) ?? e.text;
