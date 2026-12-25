// Made by "make types" from the Go code. Do not edit.

/** A number as a form sends it: typed text, a number or nothing. */
export type NumberInput = number | string | null;

export type AuthMode = 'open' | 'password' | 'own' | 'host' | 'demo';

export type TruckKind = 'bike' | 'van' | 'light' | 'medium' | 'heavy' | 'cold' | 'container' | 'flatbed';

export type PriceUnit = 'trip' | 'ton' | 'm3';

export type OrderStatus = 'waiting' | 'planned' | 'moving' | 'delivered' | 'cancelled';

export type TripStatus = 'ready' | 'running' | 'done' | 'cancelled';

export type StopKind = 'pick' | 'drop';

export type CostKind = 'fuel' | 'toll' | 'load' | 'park' | 'repair' | 'fine' | 'food' | 'other';

export interface App {
  modules: string[];
  brand: Brand;
  currency: Currency;
  quantityDecimals: number;
  utcOffsetMinutes: number;
  numbering: Record<string, string>;
  paymentMethods: string[];
  taxRates: number[];
  defaultTaxRate: number;
  transferMethod: string;
  transfer: Transfer;
  company: Company;
  fleet: Fleet;
  demo: DemoFlags;
  roles: Option[];
  auth: Auth;
  user: Person | null;
  backups: boolean;
  version: string;
}

export interface IDReply {
  id: string;
}

export interface DoneReply {
  ok: boolean;
}

export interface ErrorReply {
  error: string;
  need?: string;
  twin?: string;
}

export interface UserInput {
  username?: string;
  name?: string;
  role?: string;
  active?: boolean;
  password?: string;
}

export interface UsersView {
  roles: Role[];
  permissions: Option[];
  users: AccessUser[];
}

export interface RolesInput {
  roles: RoleInput[];
}

export interface AuditView {
  rows: AccessEntry[];
  count: number;
  users: string[];
}

export interface SetupInput {
  code: string;
  shop: string;
  name: string;
  username: string;
  password: string;
}

export interface CustomerInput {
  name: string;
  contact: string;
  phone: string;
  place_id: string;
  address: string;
  tax_code: string;
  term_days: NumberInput;
  opening: NumberInput;
  active: boolean;
  note: string;
}

export interface RateInput {
  customer_id: string;
  from_id: string;
  to_id: string;
  kind: TruckKind;
  unit: PriceUnit;
  price: NumberInput;
  least: NumberInput;
}

export interface DriverInput {
  name: string;
  phone: string;
  licence: string;
  licence_until: string;
  user_id: string;
  active: boolean;
  note: string;
}

export interface TruckInput {
  plate: string;
  kind: TruckKind;
  model: string;
  payload: NumberInput;
  volume: NumberInput;
  partner: string;
  phone: string;
  driver_id: string;
  fuel: NumberInput;
  odometer: NumberInput;
  service_km: NumberInput;
  serviced_at: NumberInput;
  inspection: string;
  insurance: string;
  permit: string;
  place_id: string;
  active: boolean;
  note: string;
}

export interface OrderInput {
  customer_id: string;
  goods: string;
  packages: string;
  weight: NumberInput;
  volume: NumberInput;
  from_id: string;
  from_address: string;
  from_contact: string;
  from_phone: string;
  to_id: string;
  to_address: string;
  to_contact: string;
  to_phone: string;
  pickup_at: string;
  deliver_by: string;
  price: NumberInput;
  extra: NumberInput;
  extra_note: string;
  cod: NumberInput;
  papers: boolean;
  note: string;
  rev: NumberInput;
}

export interface PapersInput {
  order_ids: string[];
  undo: boolean;
}

export interface TripInput {
  truck_id: string;
  driver_id: string;
  second_id: string;
  driver_txt: string;
  start_at: string;
  order_ids: string[];
  advance: NumberInput;
  pay: NumberInput;
  hire: NumberInput;
  note: string;
  rev: NumberInput;
}

export interface StopInput {
  stop_id: string;
  receiver: string;
  collected: NumberInput;
  photos: string[];
  sign: string;
}

export interface CostInput {
  truck_id: string;
  kind: CostKind;
  amount: NumberInput;
  litres: NumberInput;
  by_driver: boolean;
  at: string;
  note: string;
}

export interface BillInput {
  customer_id: string;
  order_ids: string[];
  tax_rate: NumberInput;
  note: string;
}

export interface ReceiptInput {
  customer_id: string;
  bill_id: string;
  amount: NumberInput;
  method: string;
  note: string;
}

export interface PlaceList {
  places: Place[];
  roads: string[][];
}

export interface LiveView {
  now: string;
  counts: Counts;
  trips: TripView[];
  alerts: Alert[];
  today: Today;
  parked: Parked[];
}

export interface DispatchView {
  now: string;
  counts: Counts;
  waiting: OrderView[];
  lanes: Lane[];
  drivers: Driver[];
}

export interface TryView {
  refusal: string;
  warnings: string[];
  trip: TripView | null;
  fuel: number;
  guess: number;
  profit: number;
  trucks: TruckFit[];
}

export interface OrderList {
  rows: OrderView[];
}

export interface OrderDetail {
  id: string;
  number: string;
  code: string;
  status: OrderStatus;
  customer_id: string;
  goods: string;
  packages: string;
  weight: number;
  volume: number;
  from_id: string;
  from_address: string;
  from_contact: string;
  from_phone: string;
  to_id: string;
  to_address: string;
  to_contact: string;
  to_phone: string;
  pickup_at: string;
  deliver_by: string;
  price: number;
  extra: number;
  extra_note: string;
  cod: number;
  papers: boolean;
  trip_id: string;
  loaded_at: string | null;
  delivered_at: string | null;
  receiver: string;
  collected: number;
  papers_at: string | null;
  bill_id: string;
  trouble: string;
  reason: string;
  note: string;
  created_at: string;
  rev: number;
  customer: string;
  trip_number: string;
  plate: string;
  driver: string;
  eta: string;
  late: number;
  days: number;
  worth: number;
  trip: TripView | null;
  events: Event[];
  proofs: Proof[];
  bill: string;
}

export interface PriceView {
  price: number;
  rate: Rate | null;
  km: number;
  hours: number;
}

export interface TripList {
  rows: TripView[];
}

export interface PapersView {
  rows: OrderView[];
  days: number;
}

export interface TruckList {
  rows: TruckView[];
  costs: Cost[];
}

export interface DriverList {
  rows: DriverView[];
  accounts: Account[];
  open: TripView[];
}

export interface CustomerList {
  rows: CustomerView[];
}

export interface RateList {
  rows: RateView[];
}

export interface BillingView {
  customers: CustomerView[];
  unbilled: OrderView[];
  bills: BillView[];
  receipts: ReceiptView[];
  got: number;
}

export interface BillDetail {
  id: string;
  number: string;
  customer_id: string;
  from_day: string;
  to_day: string;
  orders: number;
  freight: number;
  tax_rate: number;
  tax: number;
  cod: number;
  total: number;
  due_day: string;
  note: string;
  created_at: string;
  cancelled_at: string | null;
  customer: string;
  paid: number;
  left: number;
  overdue: number;
  client: Customer;
  lines: OrderView[];
  receipts: ReceiptView[];
}

export interface ReportView {
  month: string;
  total: Share;
  before: Share;
  by_kind: Record<string, number>;
  days: DayFreight[];
  trucks: Share[];
  customers: Share[];
  roads: Share[];
}

export interface MineView {
  now: string;
  me: Driver;
  trips: MyTrip[];
  my_pay: number;
  km: number;
  done: number;
}

export interface TrackView {
  company: string;
  phone: string;
  number: string;
  status: OrderStatus;
  goods: string;
  packages: string;
  weight: number;
  from_id: string;
  to_id: string;
  pickup_at: string;
  deliver_by: string;
  created_at: string;
  planned_at: string;
  loaded_at: string | null;
  delivered_at: string | null;
  receiver: string;
  eta: string;
  plate: string;
  kind: string;
  driver: string;
  call: string;
  lat: number;
  lng: number;
  along: number;
  road: string[];
}

export interface BackupCopy {
  name: string;
  size: number;
  at: string;
}

export interface Brand {
  name: string;
  tagline: string;
  accent: string;
  logo: string;
}

export interface Currency {
  code: string;
  symbol: string;
  decimals: number;
}

export interface Transfer {
  bin: string;
  account: string;
  name: string;
}

export interface Company {
  name: string;
  address: string;
  phone: string;
  taxCode: string;
  bank: string;
}

export interface Fleet {
  base: string;
  speed: number;
  stopMinutes: number;
  fuelPrice: number;
  tollKm: number;
  payPct: number;
  paperDays: number;
  warnDays: number;
  lateMinutes: number;
  track: boolean;
  goods: string[];
  troubles: string[];
}

export interface DemoFlags {
  enabled: boolean;
  local: boolean;
}

export interface Option {
  id: string;
  label: string;
}

export interface Auth {
  mode: AuthMode;
  signedIn: boolean;
  setup: boolean;
}

export interface Person {
  id: string;
  name: string;
  username: string;
  role: string;
  can: string[];
  maxDiscount: number;
}

export interface Role {
  id: string;
  label: string;
  can: string[];
  maxDiscount: number;
}

export interface AccessUser {
  id: string;
  username: string;
  name: string;
  role: string;
  active: boolean;
  created_at: string;
  last_login: string | null;
}

export interface RoleInput {
  id: string;
  label: string;
  can: string[];
  maxDiscount: NumberInput;
}

export interface AccessEntry {
  id: number;
  at: string;
  user_id: string;
  user_name: string;
  action: string;
  event: string;
  target: string;
  detail: string;
  approved_by: string;
}

export interface Place {
  id: string;
  name: string;
  lat: number;
  lng: number;
  hint: string;
}

export interface Counts {
  waiting: number;
  ready: number;
  running: number;
  papers: number;
  unpaid: number;
  alerts: number;
}

export interface TripView {
  id: string;
  number: string;
  status: TripStatus;
  truck_id: string;
  driver_id: string;
  second_id: string;
  driver_txt: string;
  from_id: string;
  start_at: string;
  end_at: string;
  started_at: string | null;
  ended_at: string | null;
  km: number;
  empty_km: number;
  km_from: number;
  km_to: number;
  advance: number;
  pay: number;
  hire: number;
  settled_at: string | null;
  lat: number;
  lng: number;
  seen_at: string;
  note: string;
  created_at: string;
  rev: number;
  plate: string;
  kind: string;
  payload: number;
  volume: number;
  partner: string;
  driver: string;
  second: string;
  driver_phone: string;
  stops: StopView[];
  orders: OrderView[];
  weight: number;
  filled: number;
  fill: number;
  at: number;
  along: number;
  passed: string[];
  ahead: string[];
  fresh: boolean;
  eta: string;
  late: number;
  trouble: string;
  freight: number;
  costs: Cost[];
  result: TransportResult | null;
  balance: Balance | null;
  events: Event[];
}

export interface Alert {
  kind: string;
  bad: boolean;
  title: string;
  text: string;
  trip_id: string;
  order_id: string;
  truck_id: string;
  driver_id: string;
  customer_id: string;
  count: number;
}

export interface Today {
  delivered: number;
  on_time: number;
  due: number;
  weight: number;
  free: number;
  trucks: number;
  empty: number;
  freight: number;
}

export interface Parked {
  truck_id: string;
  plate: string;
  kind: string;
  place_id: string;
}

export interface OrderView {
  id: string;
  number: string;
  code: string;
  status: OrderStatus;
  customer_id: string;
  goods: string;
  packages: string;
  weight: number;
  volume: number;
  from_id: string;
  from_address: string;
  from_contact: string;
  from_phone: string;
  to_id: string;
  to_address: string;
  to_contact: string;
  to_phone: string;
  pickup_at: string;
  deliver_by: string;
  price: number;
  extra: number;
  extra_note: string;
  cod: number;
  papers: boolean;
  trip_id: string;
  loaded_at: string | null;
  delivered_at: string | null;
  receiver: string;
  collected: number;
  papers_at: string | null;
  bill_id: string;
  trouble: string;
  reason: string;
  note: string;
  created_at: string;
  rev: number;
  customer: string;
  trip_number: string;
  plate: string;
  driver: string;
  eta: string;
  late: number;
  days: number;
  worth: number;
}

export interface Lane {
  truck: Truck;
  driver: string;
  trips: TripView[];
  free_at: string;
  place: string;
  back: string[];
  stop: string;
}

export interface Driver {
  id: string;
  code: string;
  name: string;
  phone: string;
  licence: string;
  licence_until: string;
  user_id: string;
  active: boolean;
  note: string;
  created_at: string;
}

export interface TruckFit {
  truck_id: string;
  empty: number;
  fill: number;
  free_at: string;
}

export interface Event {
  id: string;
  trip_id: string;
  order_id: string;
  at: string;
  kind: string;
  text: string;
  by: string;
}

export interface Proof {
  id: string;
  order_id: string;
  kind: string;
  data: string;
  at: string;
}

export interface Rate {
  id: string;
  customer_id: string;
  from_id: string;
  to_id: string;
  kind: TruckKind;
  unit: PriceUnit;
  price: number;
  least: number;
  created_at: string;
}

export interface TruckView {
  id: string;
  plate: string;
  kind: TruckKind;
  model: string;
  payload: number;
  volume: number;
  partner: string;
  phone: string;
  driver_id: string;
  fuel: number;
  odometer: number;
  service_km: number;
  serviced_at: number;
  inspection: string;
  insurance: string;
  permit: string;
  place_id: string;
  active: boolean;
  note: string;
  created_at: string;
  driver: string;
  trip: string;
  trip_id: string;
  fill: number;
  papers: Paper[];
  service: number | null;
  km: number;
  trips: number;
  used: number;
}

export interface Cost {
  id: string;
  trip_id: string;
  truck_id: string;
  kind: CostKind;
  amount: number;
  litres: number;
  by_driver: boolean;
  at: string;
  note: string;
  by: string;
}

export interface DriverView {
  id: string;
  code: string;
  name: string;
  phone: string;
  licence: string;
  licence_until: string;
  user_id: string;
  active: boolean;
  note: string;
  created_at: string;
  papers: Paper[];
  account: string;
  trip: string;
  trip_id: string;
  plate: string;
  trips: number;
  km: number;
  driver_pay: number;
  on_time: number;
  delivered: number;
  due: number;
  unsettled: number;
}

export interface Account {
  id: string;
  name: string;
  active: boolean;
}

export interface CustomerView {
  id: string;
  code: string;
  name: string;
  contact: string;
  phone: string;
  place_id: string;
  address: string;
  tax_code: string;
  term_days: number;
  opening: number;
  active: boolean;
  note: string;
  created_at: string;
  debt: number;
  overdue: number;
  overdue_days: number;
  unbilled: number;
  ready: number;
  papers: number;
  old: number;
  orders: number;
  last_day: string;
}

export interface RateView {
  id: string;
  customer_id: string;
  from_id: string;
  to_id: string;
  kind: TruckKind;
  unit: PriceUnit;
  price: number;
  least: number;
  created_at: string;
  customer: string;
  km: number;
}

export interface BillView {
  id: string;
  number: string;
  customer_id: string;
  from_day: string;
  to_day: string;
  orders: number;
  freight: number;
  tax_rate: number;
  tax: number;
  cod: number;
  total: number;
  due_day: string;
  note: string;
  created_at: string;
  cancelled_at: string | null;
  customer: string;
  paid: number;
  left: number;
  overdue: number;
}

export interface ReceiptView {
  id: string;
  number: string;
  customer_id: string;
  bill_id: string;
  amount: number;
  method: string;
  at: string;
  note: string;
  cancelled_at: string | null;
  customer: string;
  bill: string;
}

export interface Customer {
  id: string;
  code: string;
  name: string;
  contact: string;
  phone: string;
  place_id: string;
  address: string;
  tax_code: string;
  term_days: number;
  opening: number;
  active: boolean;
  note: string;
  created_at: string;
}

export interface Share {
  id: string;
  label: string;
  kind: string;
  trips: number;
  orders: number;
  km: number;
  empty: number;
  fill: number;
  freight: number;
  costs: number;
  profit: number;
  fuel: number;
  used: number;
  on_time: number;
}

export interface DayFreight {
  day: string;
  freight: number;
  profit: number;
}

export interface MyTrip {
  id: string;
  number: string;
  status: TripStatus;
  plate: string;
  kind: string;
  payload: number;
  fill: number;
  start_at: string;
  ended_at: string | null;
  from_id: string;
  km: number;
  along: number;
  at: number;
  eta: string;
  odometer: number;
  second: string;
  note: string;
  seen_at: string;
  stops: StopView[];
  loads: Load[];
  costs: Cost[];
  balance: Balance | null;
  my_pay: number;
  settled_at: string | null;
}

export interface StopView {
  id: string;
  trip_id: string;
  seq: number;
  order_id: string;
  kind: StopKind;
  place_id: string;
  address: string;
  km: number;
  planned_at: string;
  arrived_at: string | null;
  done_at: string | null;
  expected: string;
  along: number;
}

export interface TransportResult {
  freight: number;
  trip_costs: number;
  driver_pay: number;
  hire_cost: number;
  profit: number;
}

export interface Balance {
  advance: number;
  collected: number;
  spent: number;
  due: number;
}

export interface Truck {
  id: string;
  plate: string;
  kind: TruckKind;
  model: string;
  payload: number;
  volume: number;
  partner: string;
  phone: string;
  driver_id: string;
  fuel: number;
  odometer: number;
  service_km: number;
  serviced_at: number;
  inspection: string;
  insurance: string;
  permit: string;
  place_id: string;
  active: boolean;
  note: string;
  created_at: string;
}

export interface Paper {
  kind: string;
  until: string;
  left: number;
}

export interface Load {
  id: string;
  number: string;
  status: OrderStatus;
  customer: string;
  goods: string;
  packages: string;
  weight: number;
  volume: number;
  from: End;
  to: End;
  pickup_at: string;
  deliver_by: string;
  cod: number;
  papers: boolean;
  trouble: string;
  note: string;
  late: number;
}

export interface End {
  place_id: string;
  address: string;
  contact: string;
  phone: string;
}
