package sqlite

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"flintsoftware.vn/flint-logistics/internal/platform/database"
	"flintsoftware.vn/flint-logistics/internal/platform/numbering"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

type Store struct {
	*database.DB
	Numbers numbering.Numbering
}

// row is how a struct lies in its table: every field with a json name is a column of that name.
type row struct {
	fields  [][]int
	columns string // "id,plate,kind"
	upsert  string // "INSERT INTO lg_trucks(...) VALUES (...) ON CONFLICT(id) DO UPDATE SET ..."
}

var rows sync.Map

func rowOf(table string, t reflect.Type) row {
	if r, ok := rows.Load(t); ok {
		return r.(row)
	}
	var r row
	names, marks, sets := []string{}, []string{}, []string{}
	for _, f := range reflect.VisibleFields(t) {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" || f.Anonymous {
			continue
		}
		r.fields = append(r.fields, f.Index)
		names, marks = append(names, name), append(marks, "?")
		if name != "id" {
			sets = append(sets, name+"=excluded."+name)
		}
	}
	r.columns = strings.Join(names, ",")
	r.upsert = fmt.Sprintf("INSERT INTO %s(%s) VALUES (%s) ON CONFLICT(id) DO UPDATE SET %s", table, r.columns, strings.Join(marks, ","), strings.Join(sets, ","))
	rows.Store(t, r)
	return r
}

// plain turns a field into something every driver takes.
func plain(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return plain(v.Elem())
	case reflect.String:
		return v.String()
	case reflect.Bool:
		if v.Bool() {
			return int64(1)
		}
		return int64(0)
	case reflect.Int, reflect.Int64:
		return v.Int()
	case reflect.Float64:
		return v.Float()
	}
	panic("no column for " + v.Type().String())
}

func put[T any](ctx context.Context, s Store, table string, value T) error {
	v := reflect.ValueOf(value)
	r := rowOf(table, v.Type())
	args := make([]any, len(r.fields))
	for i, at := range r.fields {
		args[i] = plain(v.FieldByIndex(at))
	}
	_, err := s.Exec(ctx, r.upsert, args...)
	return err
}

// all reads the rows that fit. where may also hold the order: "status=? ORDER BY number".
func all[T any](ctx context.Context, s Store, table, where string, args ...any) ([]T, error) {
	return database.All[T](ctx, s.DB, "SELECT "+rowOf(table, reflect.TypeFor[T]()).columns+" FROM "+table+" WHERE "+where, args...)
}
func one[T any](ctx context.Context, s Store, table, id string) (*T, error) {
	return database.One[T](ctx, s.DB, "SELECT "+rowOf(table, reflect.TypeFor[T]()).columns+" FROM "+table+" WHERE id=?", id)
}
func (s Store) drop(ctx context.Context, table, id string) error {
	_, err := s.Exec(ctx, "DELETE FROM "+table+" WHERE id=?", id)
	return err
}

// in writes a list of values as "?,?,?".
func in(ids []string) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return strings.TrimSuffix(strings.Repeat("?,", len(ids)), ","), args
}

var series = map[string]numbering.Series{
	"order": {Key: "order", Table: "lg_orders", Column: "number", Width: 5}, "trip": {Key: "trip", Table: "lg_trips", Column: "number", Width: 5}, "bill": {Key: "bill", Table: "lg_bills", Column: "number", Width: 4},
	"receipt": {Key: "receipt", Table: "lg_receipts", Column: "number", Width: 5}, "customer": {Key: "customer", Table: "lg_customers", Column: "code", Width: 3}, "driver": {Key: "driver", Table: "lg_drivers", Column: "code", Width: 2},
}

func (s Store) Next(ctx context.Context, key string) (string, error) {
	return s.Numbers.Next(ctx, series[key])
}

// ---------- the files ----------

func (s Store) Customers(ctx context.Context) ([]domain.Customer, error) {
	return all[domain.Customer](ctx, s, "lg_customers", "1 ORDER BY active DESC, name")
}
func (s Store) Customer(ctx context.Context, id string) (*domain.Customer, error) {
	return one[domain.Customer](ctx, s, "lg_customers", id)
}
func (s Store) SaveCustomer(ctx context.Context, c domain.Customer) error {
	return put(ctx, s, "lg_customers", c)
}
func (s Store) Rates(ctx context.Context) ([]domain.Rate, error) {
	return all[domain.Rate](ctx, s, "lg_rates", "1 ORDER BY customer_id, from_id, to_id, kind")
}
func (s Store) SaveRate(ctx context.Context, r domain.Rate) error {
	return put(ctx, s, "lg_rates", r)
}
func (s Store) DropRate(ctx context.Context, id string) error { return s.drop(ctx, "lg_rates", id) }
func (s Store) Drivers(ctx context.Context) ([]domain.Driver, error) {
	return all[domain.Driver](ctx, s, "lg_drivers", "1 ORDER BY active DESC, code")
}
func (s Store) SaveDriver(ctx context.Context, d domain.Driver) error {
	return put(ctx, s, "lg_drivers", d)
}
func (s Store) Trucks(ctx context.Context) ([]domain.Truck, error) {
	return all[domain.Truck](ctx, s, "lg_trucks", "1 ORDER BY active DESC, partner<>'', payload DESC, plate")
}
func (s Store) SaveTruck(ctx context.Context, t domain.Truck) error {
	return put(ctx, s, "lg_trucks", t)
}

// ---------- orders ----------

func (s Store) Order(ctx context.Context, id string) (*domain.Order, error) {
	return one[domain.Order](ctx, s, "lg_orders", id)
}
func (s Store) OrderByCode(ctx context.Context, code string) (*domain.Order, error) {
	found, err := all[domain.Order](ctx, s, "lg_orders", "code=?", code)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}
func (s Store) SaveOrder(ctx context.Context, o domain.Order) error {
	return put(ctx, s, "lg_orders", o)
}

// OrdersWith reads the orders of one state, the ones that should be fetched first on top.
func (s Store) OrdersWith(ctx context.Context, status domain.OrderStatus) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "status=? ORDER BY pickup_at, number", string(status))
}

// OrdersSince reads every order that is not finished, and the finished ones since a moment.
func (s Store) OrdersSince(ctx context.Context, since string) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "status IN ('waiting','planned','moving') OR coalesce(delivered_at,created_at)>=? ORDER BY created_at DESC, number DESC", since)
}
func (s Store) OrdersOf(ctx context.Context, customerID string) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "customer_id=? ORDER BY created_at DESC, number DESC LIMIT 200", customerID)
}

// Handed reads orders that were handed over in a span of time.
func (s Store) Handed(ctx context.Context, from, to string) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "status='delivered' AND delivered_at BETWEEN ? AND ? ORDER BY delivered_at", from, to)
}

// Unbilled reads what has been delivered but not asked to be paid for.
func (s Store) Unbilled(ctx context.Context) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "status='delivered' AND bill_id='' ORDER BY delivered_at")
}
func (s Store) OrdersIn(ctx context.Context, billID string) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "bill_id=? ORDER BY delivered_at", billID)
}

// Paperless reads orders whose signed papers are not back.
func (s Store) Paperless(ctx context.Context) ([]domain.Order, error) {
	return all[domain.Order](ctx, s, "lg_orders", "status='delivered' AND papers=1 AND papers_at IS NULL ORDER BY delivered_at")
}

func (s Store) Proofs(ctx context.Context, orderID string) ([]domain.Proof, error) {
	return all[domain.Proof](ctx, s, "lg_proofs", "order_id=? ORDER BY kind, at", orderID)
}
func (s Store) SaveProof(ctx context.Context, p domain.Proof) error {
	return put(ctx, s, "lg_proofs", p)
}

// ---------- trips ----------

func (s Store) Trip(ctx context.Context, id string) (*domain.Trip, error) {
	return one[domain.Trip](ctx, s, "lg_trips", id)
}
func (s Store) SaveTrip(ctx context.Context, t domain.Trip) error {
	return put(ctx, s, "lg_trips", t)
}

// Trips reads the trips that touch a span of time.
func (s Store) Trips(ctx context.Context, from, to string) ([]domain.Trip, error) {
	return all[domain.Trip](ctx, s, "lg_trips", "status<>'cancelled' AND start_at<=? AND coalesce(ended_at,end_at)>=? ORDER BY start_at, number", to, from)
}

// OpenTrips reads what is planned or on the road.
func (s Store) OpenTrips(ctx context.Context) ([]domain.Trip, error) {
	return all[domain.Trip](ctx, s, "lg_trips", "status IN ('ready','running') ORDER BY start_at, number")
}

// Unsettled reads the finished trips that still have to be settled with the driver.
func (s Store) Unsettled(ctx context.Context) ([]domain.Trip, error) {
	return all[domain.Trip](ctx, s, "lg_trips", "status='done' AND settled_at IS NULL ORDER BY ended_at")
}
func (s Store) TripsBy(ctx context.Context, driverID string, since string) ([]domain.Trip, error) {
	return all[domain.Trip](ctx, s, "lg_trips", "(driver_id=?1 OR second_id=?1) AND (status IN ('ready','running') OR status='done' AND ended_at>=?2) ORDER BY start_at DESC", driverID, since)
}

// Aboard reads the stops, orders and costs of some trips in one go.
func (s Store) Aboard(ctx context.Context, trips []string) (stops []domain.Stop, orders []domain.Order, costs []domain.Cost, err error) {
	for from := 0; from < len(trips); from += 400 { // SQLite takes only so many values at once
		marks, args := in(trips[from:min(len(trips), from+400)])
		a, err := all[domain.Stop](ctx, s, "lg_stops", "trip_id IN ("+marks+") ORDER BY trip_id, seq", args...)
		if err != nil {
			return nil, nil, nil, err
		}
		b, err := all[domain.Order](ctx, s, "lg_orders", "trip_id IN ("+marks+") ORDER BY number", args...)
		if err != nil {
			return nil, nil, nil, err
		}
		c, err := all[domain.Cost](ctx, s, "lg_costs", "trip_id IN ("+marks+") ORDER BY at", args...)
		if err != nil {
			return nil, nil, nil, err
		}
		stops, orders, costs = append(stops, a...), append(orders, b...), append(costs, c...)
	}
	return stops, orders, costs, nil
}
func (s Store) SaveStops(ctx context.Context, tripID string, stops []domain.Stop) error {
	if _, err := s.Exec(ctx, "DELETE FROM lg_stops WHERE trip_id=?", tripID); err != nil {
		return err
	}
	for i, x := range stops {
		x.TripID, x.Seq = tripID, i+1
		if err := put(ctx, s, "lg_stops", x); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) Cost(ctx context.Context, id string) (*domain.Cost, error) {
	return one[domain.Cost](ctx, s, "lg_costs", id)
}
func (s Store) SaveCost(ctx context.Context, c domain.Cost) error {
	return put(ctx, s, "lg_costs", c)
}
func (s Store) DropCost(ctx context.Context, id string) error { return s.drop(ctx, "lg_costs", id) }

// TruckCosts reads what was spent on trucks between trips.
func (s Store) TruckCosts(ctx context.Context, from, to string) ([]domain.Cost, error) {
	return all[domain.Cost](ctx, s, "lg_costs", "trip_id='' AND at BETWEEN ? AND ? ORDER BY at DESC", from, to)
}

func (s Store) Events(ctx context.Context, tripID, orderID string) ([]domain.Event, error) {
	if tripID != "" {
		return all[domain.Event](ctx, s, "lg_events", "trip_id=? ORDER BY at DESC, rowid DESC", tripID)
	}
	return all[domain.Event](ctx, s, "lg_events", "order_id=? ORDER BY at DESC, rowid DESC", orderID)
}
func (s Store) SaveEvent(ctx context.Context, e domain.Event) error {
	return put(ctx, s, "lg_events", e)
}

// ---------- money ----------

func (s Store) Bills(ctx context.Context) ([]domain.Bill, error) {
	return all[domain.Bill](ctx, s, "lg_bills", "cancelled_at IS NULL ORDER BY created_at DESC, number DESC")
}
func (s Store) Bill(ctx context.Context, id string) (*domain.Bill, error) {
	return one[domain.Bill](ctx, s, "lg_bills", id)
}
func (s Store) SaveBill(ctx context.Context, b domain.Bill) error {
	return put(ctx, s, "lg_bills", b)
}
func (s Store) Receipts(ctx context.Context) ([]domain.Receipt, error) {
	return all[domain.Receipt](ctx, s, "lg_receipts", "cancelled_at IS NULL ORDER BY at DESC, number DESC")
}
func (s Store) Receipt(ctx context.Context, id string) (*domain.Receipt, error) {
	return one[domain.Receipt](ctx, s, "lg_receipts", id)
}
func (s Store) SaveReceipt(ctx context.Context, r domain.Receipt) error {
	return put(ctx, s, "lg_receipts", r)
}

// Past is a stretch of finished work that is stored in one go.
type Past struct {
	Trucks []domain.Truck
	Orders []domain.Order
	Trips  []domain.Trip
	Stops  []domain.Stop
	Costs  []domain.Cost
	Proofs []domain.Proof
	Events []domain.Event
}

func (s Store) SavePast(ctx context.Context, p Past) error {
	return cmp.Or(putAll(ctx, s, "lg_trucks", p.Trucks), putAll(ctx, s, "lg_orders", p.Orders), putAll(ctx, s, "lg_trips", p.Trips), putAll(ctx, s, "lg_stops", p.Stops),
		putAll(ctx, s, "lg_costs", p.Costs), putAll(ctx, s, "lg_proofs", p.Proofs), putAll(ctx, s, "lg_events", p.Events))
}

// putAll stores many rows with few statements.
func putAll[T any](ctx context.Context, s Store, table string, values []T) error {
	r := rowOf(table, reflect.TypeFor[T]())
	marks := "(" + strings.TrimSuffix(strings.Repeat("?,", len(r.fields)), ",") + ")"
	head, tail, _ := strings.Cut(r.upsert, marks)
	for some := range slices.Chunk(values, max(1, 3000/len(r.fields))) {
		args := make([]any, 0, len(some)*len(r.fields))
		for _, value := range some {
			v := reflect.ValueOf(value)
			for _, at := range r.fields {
				args = append(args, plain(v.FieldByIndex(at)))
			}
		}
		if _, err := s.Exec(ctx, head+strings.TrimSuffix(strings.Repeat(marks+",", len(some)), ",")+tail, args...); err != nil {
			return err
		}
	}
	return nil
}
