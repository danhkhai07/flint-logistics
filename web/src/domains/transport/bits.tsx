// The pieces that every transport page draws with: the truck whose body fills up, the plate, and the road of a trip.
import type { CSSProperties, ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { asset } from '../../shared/site';
import type { TripView, TruckKind } from '../../shared/types.gen';
import { kindName, near, place, span } from './words';

// The size of each picture, and where its cargo body starts and ends as a share of the width. All trucks drive to the right, so goods stack up behind the cab first.
const PICTURES: Record<TruckKind, [w: number, h: number, from: number, to: number]> = {
  bike: [301, 211, .0021, .3107], van: [458, 212, .0041, .3302], light: [403, 215, .0031, .6923], medium: [502, 223, .0074, .7481], heavy: [552, 220, .0045, .78], cold: [507, 219, .022, .7543], container: [652, 193, .0019, .769], flatbed: [602, 195, .0021, .7642],
};
/** A truck, painted as far as it is loaded. `fill` is the share of its room that is taken; more than 1 is too much. */
export function TruckPicture({ kind, fill, className = '' }: { kind: string; fill?: number; className?: string }) {
  const k = (kind in PICTURES ? kind : 'medium') as TruckKind; const [w, h, from, to] = PICTURES[k]; const share = Math.min(1, Math.max(0, fill ?? 0)); const mask = `url("${asset(`/trucks/${k}-body.webp`)}")`;
  return <span className={'truck-pic ' + className} style={{ aspectRatio: `${w} / ${h}` }} role="img" aria-label={kindName(k) + (fill === undefined ? '' : `, đầy ${Math.round(fill * 100)}%`)}>
    <img src={asset(`/trucks/${k}.webp`)} alt="" width={w} height={h} draggable={false} />
    {fill !== undefined && <i style={{ maskImage: mask, WebkitMaskImage: mask }}><b className={fill > 1.0001 ? 'over' : ''} style={{ right: (1 - to) * 100 + '%', width: (to - from) * share * 100 + '%' }} /></i>}
  </span>;
}

export const Plate = ({ children }: { children: ReactNode }) => <span className="plate">{children}</span>;

/** The road of a trip as a line: what lies behind, the stops, and the truck where it is now. */
export function RoadStrip({ trip, names }: { trip: TripView; names?: boolean }) {
  const stops = trip.stops.filter((s, i, all) => i === 0 || all[i - 1]?.place_id !== s.place_id); const last = stops.length - 1; const along = trip.status === 'done' ? 1 : trip.along;
  return <div className={'road-strip' + (names ? ' named' : '')}><i style={{ width: along * 100 + '%' }} />
    {stops.map((s, i) => <span key={s.id} className={s.done_at ? 'done' : ''} style={{ left: s.along * 100 + '%' }}>{names && (i === 0 || i === last) && <em className={i === last ? 'end' : ''}>{place(s.place_id)}</em>}</span>)}
    {trip.status === 'running' && <b style={{ left: along * 100 + '%' }} />}</div>;
}

/** The places of a trip, each one once in a row. */
export const wayOf = (t: Pick<TripView, 'stops'>) => t.stops.map((s) => s.place_id).filter((p, i, all) => p !== all[i - 1]).map(place);
export const wayText = (t: Pick<TripView, 'stops'>) => { const way = wayOf(t); return way.length > 3 ? `${way[0]} → ${way.length - 2} điểm → ${way.at(-1)}` : way.join(' → '); };

/** Late in minutes, said in red; nothing when it is on time. */
export const Late = ({ minutes, word = 'trễ' }: { minutes: number; word?: string }) => minutes > 0 && <b className="late">{word} {span(minutes)}</b>;
/** Where it goes next and when it gets there. */
export function NextStop({ trip }: { trip: TripView }) {
  const next = trip.stops[trip.at]; if (!next) return null;
  return <>{next.arrived_at ? (next.kind === 'pick' ? 'Đang lấy hàng ở ' : 'Đang trả hàng ở ') : 'Tới '}<b>{place(next.place_id)}</b>{!next.arrived_at && <> {near(next.expected)}</>}</>;
}
export const Call = ({ phone, label }: { phone: string; label?: string }) => phone ? <a className="button compact" href={'tel:' + phone.replace(/\s/g, '')}><Icon name="phone" size={16} />{label ?? phone}</a> : null;
export const Fact = ({ label, children, tone = '' }: { label: string; children: ReactNode; tone?: string }) => <div className={'fact ' + tone}><dt>{label}</dt><dd>{children}</dd></div>;
/** A picture on top of an empty place. */
export const Nothing = ({ picture, title, children }: { picture: string; title: string; children?: ReactNode }) => <div className="nothing"><img src={asset(`/things/${picture}.webp`)} alt="" /><b>{title}</b>{children && <p>{children}</p>}</div>;
export const vars = (v: Record<string, string | number>) => v as CSSProperties;
