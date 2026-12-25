import { useEffect, useState } from 'react';
import { backUpNow, backupFile, backups, backupSize, resetDemo } from '../../domains/access/api';
import { logoFile } from '../../domains/access/logo';
import { Section, Words, type ChangePart } from '../../domains/access/Section';
import { BANKS } from '../../domains/money/transfer';
import { TruckPicture, vars } from '../../domains/transport/bits';
import { placeChoices } from '../../domains/transport/words';
import { Icon } from '../../kit/icons';
import { Field, MoneyInput, PageHead, type PageProps } from '../../kit/ui';
import { message, useApi } from '../../shared/api';
import { fmtDateTime } from '../../shared/format';
import { asset } from '../../shared/site';
import type { App, Fleet } from '../../shared/types.gen';
import { ACCENTS, setAccent } from './accent';
import type { RouteProps } from './Shell';

/** The whole app shows a colour as soon as it is picked; leaving without saving brings the old one back. */
function Accent({ value, saved, onChange }: { value: string; saved: string; onChange: (hex: string) => void }) {
  useEffect(() => { setAccent(value); return () => setAccent(saved); }, [value, saved]);
  return <div className="field wide"><span>Màu chính, cũng là màu hàng trên thùng xe</span><div className="accent-row"><div className="accents" role="group" aria-label="Màu chính">
    {ACCENTS.map(([hex, name]) => <button key={hex} type="button" title={name} aria-label={name} aria-pressed={value.toLowerCase() === hex} style={vars({ '--c': hex })} onClick={() => onChange(hex)}>{value.toLowerCase() === hex && <Icon name="check" size={18} />}</button>)}
    <label><input type="color" value={value} onChange={(e) => onChange(e.target.value)} />Màu khác</label></div><TruckPicture kind="medium" fill={.7} /></div></div>;
}
function Backups({ toast }: Pick<PageProps, 'toast'>) {
  const { data, error, reload } = useApi(backups); const [busy, setBusy] = useState(false);
  async function now() { setBusy(true); try { await backUpNow(); reload(); toast('Đã sao lưu.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); } }
  return <section className="setting"><h2>Sao lưu</h2><p className="muted">Máy chủ tự sao lưu mỗi ngày và kiểm tra bản sao đọc được. Nên tải một bản về máy khác mỗi tuần.</p>{error && <p className="form-error">{error}</p>}
    <ul className="rows">{data?.slice(0, 7).map((b) => <li key={b.name}><div className="row"><div>{fmtDateTime(b.at)}<small>{backupSize(b.size)}</small></div><a href={asset(backupFile(b.name))} download>Tải về</a></div></li>)}</ul>
    <div className="page-actions"><button className="button keep" disabled={busy} onClick={() => void now()}>{busy ? 'Đang sao lưu…' : 'Sao lưu ngay'}</button></div></section>;
}
function SampleData({ config, toast, reloadConfig }: RouteProps) {
  const [busy, setBusy] = useState(false);
  async function reset() {
    if (!window.confirm('Xóa toàn bộ dữ liệu hiện tại và nạp lại dữ liệu mẫu?')) return;
    setBusy(true); try { await resetDemo(); await reloadConfig(); toast('Đã nạp lại dữ liệu mẫu.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); }
  }
  return <section className="setting"><h2>Dữ liệu mẫu</h2><p className="muted">{config.demo.local && 'Dữ liệu demo được lưu riêng trên trình duyệt của bạn. '}Nạp lại để trả mọi thứ về ban đầu.</p><div className="page-actions"><button className="button danger keep" disabled={busy} onClick={() => void reset()}>{busy ? 'Đang nạp…' : 'Nạp lại dữ liệu mẫu'}</button></div></section>;
}

type Counted = { [K in keyof Fleet]: Fleet[K] extends number ? K : never }[keyof Fleet];
export default function Settings({ config, toast, reloadConfig }: RouteProps) {
  const common = { config, toast, onSaved: reloadConfig };
  const count = (label: string, f: App, sub: ChangePart, key: Counted, min: number, max: number, hint?: string) => <Field label={label} hint={hint}><input type="number" min={min} max={max} value={f.fleet[key]} onChange={(e) => sub('fleet', { [key]: Number(e.target.value) })} /></Field>;
  return <><PageHead title="Cấu hình" /><div className="settings">
    <Section title="Công ty" keys={['brand', 'company']} {...common}>{(f, _, sub) => <>
      <div className="wide logo-field">{f.brand.logo && <img src={asset(f.brand.logo)} alt="Logo" />}<label className="button">{f.brand.logo ? 'Đổi logo' : 'Chọn logo'}<input type="file" className="sr-only" accept="image/png,image/jpeg,image/webp,image/svg+xml" onChange={async (e) => { const file = e.target.files?.[0]; if (!file) return; try { sub('brand', { logo: await logoFile(file) }); } catch { toast('Không đọc được ảnh này.', 'error'); } }} /></label></div>
      <Field label="Tên hiện trên phần mềm" wide><input value={f.brand.name} maxLength={60} onChange={(e) => sub('brand', { name: e.target.value })} /></Field><Accent value={f.brand.accent} saved={config.brand.accent} onChange={(accent) => sub('brand', { accent })} />
      <Field label="Tên in trên bảng kê" wide><input value={f.company.name} maxLength={160} onChange={(e) => sub('company', { name: e.target.value })} /></Field><Field label="Địa chỉ" wide><input value={f.company.address} maxLength={300} onChange={(e) => sub('company', { address: e.target.value })} /></Field>
      <Field label="Điện thoại"><input value={f.company.phone} maxLength={60} onChange={(e) => sub('company', { phone: e.target.value })} /></Field><Field label="Mã số thuế"><input value={f.company.taxCode} maxLength={40} onChange={(e) => sub('company', { taxCode: e.target.value })} /></Field></>}</Section>
    <Section title="Cách chạy xe" keys={['fleet']} {...common}>{(f, _, sub) => <>
      <Field label="Bãi xe" hint="Nơi xe về khi không có hàng"><select value={f.fleet.base} onChange={(e) => sub('fleet', { base: e.target.value })}>{placeChoices().map((p) => <option key={p.id} value={p.id}>{p.label}</option>)}</select></Field>{count('Tốc độ trung bình (km/giờ)', f, sub, 'speed', 5, 120, 'Để tính giờ tới')}{count('Bốc dỡ mỗi điểm (phút)', f, sub, 'stopMinutes', 0, 600)}{count('Coi là trễ khi quá (phút)', f, sub, 'lateMinutes', 0, 1440)}
      <Field label="Giá dầu một lít"><MoneyInput value={f.fleet.fuelPrice} onChange={(v) => sub('fleet', { fuelPrice: v })} /></Field><Field label="Cầu đường mỗi km" hint="Tính cho xe tải nặng"><MoneyInput value={f.fleet.tollKm} onChange={(v) => sub('fleet', { tollKm: v })} /></Field>{count('Lương chuyến (% cước)', f, sub, 'payPct', 0, 100)}{count('Nhắc biên bản sau (ngày)', f, sub, 'paperDays', 0, 90)}{count('Nhắc giấy tờ trước (ngày)', f, sub, 'warnDays', 0, 365)}
      <label className="check wide"><input type="checkbox" checked={f.fleet.track} onChange={(e) => sub('fleet', { track: e.target.checked })} />Cho khách theo dõi đơn qua link</label><Words label="Loại hàng hay chở" value={f.fleet.goods} onChange={(goods) => sub('fleet', { goods })} /><Words label="Sự cố hay gặp" hint="Tài xế chọn nhanh khi báo sự cố" value={f.fleet.troubles} onChange={(troubles) => sub('fleet', { troubles })} /></>}</Section>
    <Section title="Thu tiền" keys={['transfer', 'paymentMethods', 'taxRates', 'defaultTaxRate', 'company']} {...common}>{(f, set, sub) => <>
      <Field label="Ngân hàng nhận chuyển khoản" hint="Để hiện mã QR khi thu tiền"><select value={f.transfer.bin} onChange={(e) => sub('transfer', { bin: e.target.value })}><option value="">Không dùng mã QR</option>{BANKS.map(([b, n]) => <option key={b} value={b}>{n}</option>)}</select></Field><Field label="Số tài khoản"><input value={f.transfer.account} maxLength={19} inputMode="numeric" onChange={(e) => sub('transfer', { account: e.target.value.replace(/[^A-Za-z0-9]/g, '') })} /></Field>
      <Field label="Tên chủ tài khoản"><input value={f.transfer.name} maxLength={50} onChange={(e) => sub('transfer', { name: e.target.value })} /></Field><Field label="Tài khoản in trên bảng kê"><input value={f.company.bank} maxLength={200} onChange={(e) => sub('company', { bank: e.target.value })} /></Field><Words label="Hình thức thanh toán" hint="Hình thức đầu tiên là tiền mặt" value={f.paymentMethods} onChange={(v) => set('paymentMethods', v)} />
      <Field label="Thuế suất VAT (%)"><input defaultValue={f.taxRates.join(', ')} onBlur={(e) => { const v = e.target.value.split(/[,;\s]+/).filter(Boolean).map(Number); if (v.join() !== f.taxRates.join()) set('taxRates', v); }} /></Field><Field label="Thuế suất mặc định"><select value={f.defaultTaxRate} onChange={(e) => set('defaultTaxRate', Number(e.target.value))}>{f.taxRates.map((r) => <option key={r} value={r}>{r}%</option>)}</select></Field></>}</Section>
    {config.backups && config.user?.role === 'owner' && <Backups toast={toast} />}{config.demo.enabled && <SampleData config={config} toast={toast} reloadConfig={reloadConfig} />}</div></>;
}
