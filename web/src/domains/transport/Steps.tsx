// What happens on the road, in small dialogs: leaving, handing over with a signature and photos, spending money, trouble, coming home. The office and the driver use the same ones.
import { useEffect, useRef, useState, type FormEvent, type PointerEvent, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Field, Modal, MoneyInput, useForm, type Toast } from '../../kit/ui';
import { message } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import type { CostKind, StopKind } from '../../shared/types.gen';
import { addCost, finishStop, finishTrip, reportTrouble, startTrip } from './api';
import { COSTS, place } from './words';

/** What was done, said with a word to say it was saved. `false` when it failed. */
export function useAct(toast: Toast) {
  const [busy, setBusy] = useState(false);
  const act = async (work: () => Promise<unknown>, said?: string) => { if (busy) return false; setBusy(true); try { await work(); if (said) toast(said); return true; } catch (e) { toast(message(e), 'error'); return false; } finally { setBusy(false); } };
  return { busy, act };
}
interface SmallProps { title: string; onClose: () => void; busy: boolean; go: string; onGo: () => void; children: ReactNode; danger?: boolean; disabled?: boolean }
/** A short question with one answer. */
export function Ask({ title, onClose, busy, go, onGo, children, danger, disabled }: SmallProps) {
  const submit = (e: FormEvent) => { e.preventDefault(); onGo(); };
  return <Modal title={title} onClose={onClose}><form className="stack" onSubmit={submit}>{children}<div className="page-actions ends"><button type="button" className="button keep" onClick={onClose}>Thôi</button><button className={'button ' + (danger ? 'danger' : 'primary')} disabled={busy || disabled}>{go}</button></div></form></Modal>;
}

export interface Going { id: string; number: string; plate: string; hired: boolean; odometer: number }
export function Odometer({ trip, end, toast, onClose }: { trip: Going; end?: boolean; toast: Toast; onClose: () => void }) {
  const [km, setKm] = useState(trip.odometer); const { busy, act } = useAct(toast);
  const go = async () => { if (await act(() => end ? finishTrip(trip.id, km) : startTrip(trip.id, km), end ? 'Đã kết thúc chuyến ' + trip.number + '.' : trip.plate + ' đã xuất phát.')) onClose(); };
  return <Ask title={end ? 'Kết thúc chuyến ' + trip.number : trip.plate + ' xuất phát'} onClose={onClose} busy={busy} go={end ? 'Kết thúc chuyến' : 'Xuất phát'} onGo={() => void go()}>
    {trip.hired ? <p className="muted">Xe thuê ngoài, không cần ghi số km.</p> : <Field label="Số km trên đồng hồ" hint={end ? 'Dùng để tính dầu tiêu hao và lịch bảo dưỡng.' : 'Số gợi ý là lần ghi gần nhất.'}><MoneyInput className="big-input" value={km} onChange={setKm} autoFocus /></Field>}</Ask>;
}

const MOST = 560_000;
/** A photo from a phone is far too big to keep: it is drawn again at a size that still can be read. */
async function shrink(file: File): Promise<string> {
  const img = await createImageBitmap(file, { imageOrientation: 'from-image' }); const canvas = document.createElement('canvas');
  for (let side = 1280; side > 300; side *= .75) {
    const by = Math.min(1, side / Math.max(img.width, img.height)); canvas.width = Math.round(img.width * by); canvas.height = Math.round(img.height * by); canvas.getContext('2d')!.drawImage(img, 0, 0, canvas.width, canvas.height);
    const data = canvas.toDataURL('image/jpeg', .74); if (data.length < MOST) return data;
  }
  throw Error('Ảnh quá lớn.');
}

function SignPad({ onChange }: { onChange: (data: string) => void }) {
  const ref = useRef<HTMLCanvasElement>(null); const [signed, setSigned] = useState(false); const last = useRef<[number, number] | null>(null);
  useEffect(() => { const c = ref.current!; c.width = c.clientWidth * 2; c.height = c.clientHeight * 2; const g = c.getContext('2d')!; g.scale(2, 2); g.lineWidth = 2.4; g.lineCap = 'round'; g.lineJoin = 'round'; g.strokeStyle = '#22313a'; }, []);
  const at = (e: PointerEvent): [number, number] => { const r = ref.current!.getBoundingClientRect(); return [e.clientX - r.left, e.clientY - r.top]; };
  const down = (e: PointerEvent<HTMLCanvasElement>) => { e.currentTarget.setPointerCapture(e.pointerId); last.current = at(e); };
  const move = (e: PointerEvent) => { const from = last.current; if (!from) return; const to = at(e); const g = ref.current!.getContext('2d')!; g.beginPath(); g.moveTo(...from); g.lineTo(...to); g.stroke(); last.current = to; if (!signed) setSigned(true); };
  const up = () => { if (last.current && signed) onChange(ref.current!.toDataURL('image/png')); last.current = null; };
  const wipe = () => { const c = ref.current!; c.getContext('2d')!.clearRect(0, 0, c.width, c.height); setSigned(false); onChange(''); };
  return <div className={'sign-pad' + (signed ? ' signed' : '')}><canvas ref={ref} onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} aria-label="Ô ký tên" />{signed ? <button type="button" className="button compact" onClick={wipe}>Ký lại</button> : <span><Icon name="sign" size={20} />Người nhận ký vào đây</span>}</div>;
}

export interface Handing { trip: string; stop: string; kind: StopKind; place_id: string; order: { id: string; number: string; customer: string; goods: string; cod: number; to_contact: string } }
export function HandOver({ of, toast, onClose, onDone }: { of: Handing; toast: Toast; onClose: () => void; onDone?: () => void }) {
  const drop = of.kind === 'drop'; const { form, set, on } = useForm({ receiver: drop ? of.order.to_contact : '', collected: of.order.cod, photos: [] as string[], sign: '' }); const { busy, act } = useAct(toast);
  const pick = async (files: FileList | null) => { if (!files) return; const room = [...files].slice(0, 4 - form.photos.length); await act(async () => { const more = await Promise.all(room.map(shrink)); set('photos', [...form.photos, ...more]); }); };
  const go = async () => { if (await act(() => finishStop(of.trip, { stop_id: of.stop, receiver: form.receiver, collected: drop ? form.collected : 0, photos: form.photos, sign: form.sign }), drop ? `Đã giao ${of.order.number}.` : `Đã lấy hàng ${of.order.number}.`)) { onDone?.(); onClose(); } };
  return <Modal title={drop ? 'Giao hàng ' + of.order.number : 'Lấy hàng ' + of.order.number} className="hand-over" onClose={onClose} sub={<small>{place(of.place_id)}</small>} footer={<button type="button" className="button primary big" disabled={busy} onClick={() => void go()}><Icon name="check" />{drop ? 'Giao xong' : 'Lấy hàng xong'}</button>}>
    <div className="stack"><p><b>{of.order.customer}</b><small>{of.order.goods}</small></p>
      {drop && <Field label="Người nhận"><input value={form.receiver} onChange={on('receiver')} maxLength={80} placeholder="Tên người ký nhận" /></Field>}
      {drop && of.order.cod > 0 && <Field label="Tiền thu hộ đã nhận" hint={form.collected === of.order.cod ? 'Đủ ' + fmtMoney(of.order.cod) + ' ₫' : <span className="text-danger">Phải thu {fmtMoney(of.order.cod)} ₫</span>}><MoneyInput className="big-input" value={form.collected} onChange={(v) => set('collected', v)} /></Field>}
      <div className="photos">{form.photos.map((p, i) => <span key={i}><img src={p} alt={'Ảnh ' + (i + 1)} /><button type="button" aria-label="Bỏ ảnh" onClick={() => set('photos', form.photos.filter((_, k) => k !== i))}><Icon name="close" size={14} /></button></span>)}
        {form.photos.length < 4 && <label><Icon name="camera" size={24} />{drop ? 'Chụp hàng, biên bản' : 'Chụp hàng'}<input type="file" accept="image/*" multiple className="sr-only" onChange={(e) => { void pick(e.target.files); e.target.value = ''; }} /></label>}</div>
      {drop && <SignPad onChange={(v) => set('sign', v)} />}</div></Modal>;
}

const TILES: CostKind[] = ['fuel', 'toll', 'load', 'park', 'repair', 'food', 'fine', 'other'];
/** Money spent on a trip, or on a truck between trips when `trip` is empty. */
export function CostForm({ trip = '', truck = '', driver, kind = '', toast, onClose }: { trip?: string; truck?: string; driver?: boolean; kind?: CostKind | ''; toast: Toast; onClose: () => void }) {
  const { form, set, on } = useForm({ kind: kind as CostKind | '', amount: 0, litres: '', by_driver: Boolean(trip), note: '' }); const { busy, act } = useAct(toast);
  const go = async () => { if (form.kind && await act(() => addCost(trip, { truck_id: truck, kind: form.kind as CostKind, amount: form.amount, litres: form.kind === 'fuel' ? form.litres : 0, by_driver: form.by_driver, at: '', note: form.note }), `Đã ghi ${COSTS[form.kind as CostKind].toLowerCase()} ${fmtMoney(form.amount)} ₫.`)) onClose(); };
  return <Ask title="Ghi chi phí" onClose={onClose} busy={busy} go="Lưu" disabled={!form.kind || !form.amount} onGo={() => void go()}>
    <div className="cost-tiles">{TILES.map((k) => <button key={k} type="button" aria-pressed={form.kind === k} onClick={() => set('kind', k)}><Icon name={k} size={22} />{COSTS[k]}</button>)}</div>
    <div className="form-grid"><Field label="Số tiền" wide={form.kind !== 'fuel'}><MoneyInput className="big-input" value={form.amount} onChange={(v) => set('amount', v)} /></Field>{form.kind === 'fuel' && <Field label="Số lít"><input className="big-input" inputMode="decimal" value={form.litres} onChange={on('litres')} /></Field>}</div>
    <Field label="Ghi chú"><input value={form.note} onChange={on('note')} maxLength={200} /></Field>
    {trip && !driver && <label className="check"><input type="checkbox" checked={form.by_driver} onChange={on('by_driver')} /> Tài xế trả tiền, tính vào quyết toán</label>}</Ask>;
}

export function TroubleForm({ trip, order, words, now = '', toast, onClose }: { trip: string; order: string; words: string[]; now?: string; toast: Toast; onClose: () => void }) {
  const [text, setText] = useState(now); const { busy, act } = useAct(toast); const send = async (t: string, said: string) => { if (await act(() => reportTrouble(trip, order, t), said)) onClose(); };
  return <Ask title="Báo sự cố" onClose={onClose} busy={busy} go="Báo sự cố" disabled={!text.trim()} onGo={() => void send(text, 'Đã báo sự cố.')}><div className="pills">{words.map((w) => <button key={w} type="button" aria-pressed={text === w} onClick={() => setText(w)}>{w}</button>)}</div>
    <Field label="Nói rõ hơn"><textarea rows={2} value={text} maxLength={200} onChange={(e) => setText(e.target.value)} /></Field>{now && <button type="button" className="button" disabled={busy} onClick={() => void send('', 'Sự cố đã xong.')}><Icon name="check" size={16} />Sự cố đã xong</button>}</Ask>;
}
