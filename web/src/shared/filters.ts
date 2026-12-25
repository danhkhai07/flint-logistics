export type Choice = [value: string, label: string];
export interface DateRange { preset: string }

export const DATE_PRESETS: Choice[] = [
  ['today', 'Hôm nay'], ['yesterday', 'Hôm qua'], ['7d', '7 ngày qua'], ['30d', '30 ngày qua'],
  ['month', 'Tháng này'], ['lastmonth', 'Tháng trước'],
];
// Returns [fromIso, toIso) for a daterange value { preset }.
export function dateRange(v: DateRange | null): [from?: string, to?: string] {
  if (!v?.preset) return [];
  const t = new Date(); t.setHours(0, 0, 0, 0);
  const day = (n: number) => new Date(t.getTime() + n * 864e5);
  const map: Record<string, [Date, Date]> = {
    today: [t, day(1)], yesterday: [day(-1), t], '7d': [day(-6), day(1)], '30d': [day(-29), day(1)],
    month: [new Date(t.getFullYear(), t.getMonth(), 1), day(1)],
    lastmonth: [new Date(t.getFullYear(), t.getMonth() - 1, 1), new Date(t.getFullYear(), t.getMonth(), 1)],
  };
  const [from, to] = map[v.preset] ?? [];
  return [from?.toISOString(), to?.toISOString()];
}
