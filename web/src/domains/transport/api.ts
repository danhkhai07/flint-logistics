// What the transport pages ask of the server.
import { api, save, withParams, type Query } from '../../shared/api';
import type { BillDetail, BillingView, BillInput, CostInput, CustomerInput, CustomerList, DispatchView, DoneReply, DriverInput, DriverList, IDReply, LiveView, MineView, OrderDetail, OrderInput, OrderList, PapersView, PlaceList, PriceView, RateInput, RateList, ReceiptInput, ReportView, StopInput, TrackView, TripInput, TripList, TripView, TruckInput, TruckList, TryView } from '../../shared/types.gen';

export const places: Query<PlaceList> = '/api/places';
export const live: Query<LiveView> = '/api/live';
export const dispatch: Query<DispatchView> = '/api/dispatch';
export const mine: Query<MineView> = '/api/mine';
export const papers: Query<PapersView> = '/api/papers';
export const trucks: Query<TruckList> = '/api/trucks';
export const drivers: Query<DriverList> = '/api/drivers';
export const customers: Query<CustomerList> = '/api/customers';
export const rates: Query<RateList> = '/api/rates';
export const billing: Query<BillingView> = '/api/billing';
export const orders = (customer = ''): Query<OrderList> => withParams('/api/orders', { customer });
export const order = (id: string): Query<OrderDetail> => '/api/orders/' + id;
export const trip = (id: string): Query<TripView> => '/api/trips/' + id;
export const trips = (month: string): Query<TripList> => withParams('/api/trips', { month });
export const bill = (id: string): Query<BillDetail> => '/api/bills/' + id;
export const report = (month: string): Query<ReportView> => withParams('/api/report', { month });
export const track = (code: string): Query<TrackView> => '/api/track/' + encodeURIComponent(code);
export const priceOf = (q: { customer: string; from: string; to: string; kind: string; weight: number; volume: number }): Query<PriceView> => withParams('/api/price', q);

export interface Plan { truck_id: string; driver_id: string; second_id: string; order_ids: string[]; start_at: string; hire: number; pay: number }
/** What a trip would look like. Nothing is stored. */
export const tryPlan = (id: string, p: Plan): Query<TryView> => withParams('/api/plan/try', { trip: id, truck: p.truck_id, driver: p.driver_id, second: p.second_id, orders: p.order_ids.join(','), start: p.start_at, hire: p.hire, pay: p.pay });

const post = (path: string, data: object = {}) => api<DoneReply>(path, 'POST', data);
export const saveOrder = (id: string | undefined, data: OrderInput) => save<IDReply>('/api/orders', id, data);
export const cancelOrder = (id: string, reason: string) => post(`/api/orders/${id}/cancel`, { reason });
export const releaseOrder = (id: string) => post(`/api/orders/${id}/release`);
export const markPapers = (order_ids: string[], undo = false) => post('/api/papers', { order_ids, undo });

export const saveTrip = (id: string | undefined, data: TripInput) => save<IDReply>('/api/trips', id, data);
export const startTrip = (id: string, odometer: number) => post(`/api/trips/${id}/start`, { odometer });
export const arrive = (id: string, stop_id: string) => post(`/api/trips/${id}/arrive`, { stop_id });
export const finishStop = (id: string, data: StopInput) => post(`/api/trips/${id}/stop`, data);
export const reportTrouble = (id: string, order_id: string, text: string) => post(`/api/trips/${id}/trouble`, { order_id, text });
export const sendPosition = (id: string, lat: number, lng: number) => post(`/api/trips/${id}/position`, { lat, lng });
export const addCost = (id: string, data: CostInput) => post(id ? `/api/trips/${id}/costs` : '/api/costs', data);
export const removeCost = (id: string) => api<DoneReply>('/api/costs/' + id, 'DELETE');
export const finishTrip = (id: string, odometer: number) => post(`/api/trips/${id}/finish`, { odometer });
export const reorder = (id: string, stop_ids: string[]) => post(`/api/trips/${id}/reorder`, { stop_ids });
export const cancelTrip = (id: string) => post(`/api/trips/${id}/cancel`);
export const settle = (id: string) => post(`/api/trips/${id}/settle`);

export const saveTruck = (id: string | undefined, data: TruckInput) => save<IDReply>('/api/trucks', id, data);
export const saveDriver = (id: string | undefined, data: DriverInput) => save<IDReply>('/api/drivers', id, data);
export const saveCustomer = (id: string | undefined, data: CustomerInput) => save<IDReply>('/api/customers', id, data);
export const saveRate = (id: string | undefined, data: RateInput) => save<IDReply>('/api/rates', id, data);
export const removeRate = (id: string) => api<DoneReply>('/api/rates/' + id, 'DELETE');
export const saveBill = (data: BillInput) => save<IDReply>('/api/bills', undefined, data);
export const cancelBill = (id: string) => post(`/api/bills/${id}/cancel`);
export const saveReceipt = (data: ReceiptInput) => save<IDReply>('/api/receipts', undefined, data);
export const cancelReceipt = (id: string) => post(`/api/receipts/${id}/cancel`);
