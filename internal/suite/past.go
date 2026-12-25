package suite

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/transport/app"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
	"flintsoftware.vn/flint-logistics/internal/transport/sqlite"
)

// past keeps the weeks behind the sample data in memory while they are played, and stores the outcome once. In a
// browser every statement costs time, and a visitor waits for all of them. What it does not know has no store behind it,
// so asking for that fails loudly instead of giving an old answer.
type past struct {
	app.Store
	real      sqlite.Store
	customers []domain.Customer
	rates     []domain.Rate
	drivers   []domain.Driver
	trucks    []domain.Truck
	orders    map[string]domain.Order
	trips     map[string]domain.Trip
	stops     map[string][]domain.Stop
	costs     []domain.Cost
	proofs    []domain.Proof
	events    []domain.Event
	last      map[string]string // the last number given out
}

func remember(ctx context.Context, real sqlite.Store) (p *past, err error) {
	p = &past{real: real, orders: map[string]domain.Order{}, trips: map[string]domain.Trip{}, stops: map[string][]domain.Stop{}, last: map[string]string{}}
	if p.customers, err = real.Customers(ctx); err != nil {
		return nil, err
	}
	if p.rates, err = real.Rates(ctx); err != nil {
		return nil, err
	}
	if p.drivers, err = real.Drivers(ctx); err != nil {
		return nil, err
	}
	p.trucks, err = real.Trucks(ctx)
	return p, err
}

func (p *past) save(ctx context.Context) error {
	all := sqlite.Past{Trucks: p.trucks, Costs: p.costs, Proofs: p.proofs, Events: p.events}
	all.Orders = slices.SortedFunc(maps.Values(p.orders), func(a, b domain.Order) int { return cmp.Compare(a.Number, b.Number) })
	all.Trips = slices.SortedFunc(maps.Values(p.trips), func(a, b domain.Trip) int { return cmp.Compare(a.Number, b.Number) })
	for _, t := range all.Trips {
		all.Stops = append(all.Stops, p.stops[t.ID]...)
	}
	return p.real.SavePast(ctx, all)
}

func (p *past) Next(ctx context.Context, series string) (string, error) {
	last, known := p.last[series]
	if !known {
		first, err := p.real.Next(ctx, series)
		p.last[series] = first
		return first, err
	}
	digits := strings.TrimLeft(last, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	n, err := strconv.Atoi(digits)
	if err != nil {
		return "", err
	}
	p.last[series] = fmt.Sprintf("%s%0*d", strings.TrimSuffix(last, digits), len(digits), n+1)
	return p.last[series], nil
}

func (p *past) Customers(context.Context) ([]domain.Customer, error) {
	return slices.Clone(p.customers), nil
}
func (p *past) Customer(_ context.Context, id string) (*domain.Customer, error) {
	return pick(p.customers, func(c domain.Customer) bool { return c.ID == id }), nil
}
func (p *past) Rates(context.Context) ([]domain.Rate, error)     { return slices.Clone(p.rates), nil }
func (p *past) Drivers(context.Context) ([]domain.Driver, error) { return slices.Clone(p.drivers), nil }
func (p *past) Trucks(context.Context) ([]domain.Truck, error)   { return slices.Clone(p.trucks), nil }
func (p *past) SaveTruck(_ context.Context, t domain.Truck) error {
	i := slices.IndexFunc(p.trucks, func(x domain.Truck) bool { return x.ID == t.ID })
	if i < 0 {
		return kernel.NotFound("xe")
	}
	p.trucks[i] = t
	return nil
}

func (p *past) Order(_ context.Context, id string) (*domain.Order, error) {
	if o, ok := p.orders[id]; ok {
		return &o, nil
	}
	return nil, nil
}
func (p *past) SaveOrder(_ context.Context, o domain.Order) error { p.orders[o.ID] = o; return nil }
func (p *past) Trip(_ context.Context, id string) (*domain.Trip, error) {
	if t, ok := p.trips[id]; ok {
		return &t, nil
	}
	return nil, nil
}
func (p *past) SaveTrip(_ context.Context, t domain.Trip) error { p.trips[t.ID] = t; return nil }

// OpenTrips is empty: every trip of the past is played to its end before the next one is planned.
func (p *past) OpenTrips(context.Context) ([]domain.Trip, error) { return nil, nil }
func (p *past) SaveStops(_ context.Context, trip string, stops []domain.Stop) error {
	stops = slices.Clone(stops)
	for i := range stops {
		stops[i].TripID, stops[i].Seq = trip, i+1
	}
	p.stops[trip] = stops
	return nil
}
func (p *past) Aboard(_ context.Context, trips []string) (stops []domain.Stop, orders []domain.Order, costs []domain.Cost, err error) {
	for _, id := range trips {
		stops = append(stops, p.stops[id]...)
		for _, x := range p.stops[id] {
			if o := p.orders[x.OrderID]; x.Kind == domain.Pick {
				orders = append(orders, o)
			}
		}
		for _, c := range p.costs {
			if c.TripID == id {
				costs = append(costs, c)
			}
		}
	}
	return stops, orders, costs, nil
}
func (p *past) SaveCost(_ context.Context, c domain.Cost) error {
	p.costs = append(p.costs, c)
	return nil
}
func (p *past) SaveProof(_ context.Context, x domain.Proof) error {
	p.proofs = append(p.proofs, x)
	return nil
}
func (p *past) SaveEvent(_ context.Context, e domain.Event) error {
	p.events = append(p.events, e)
	return nil
}

func pick[T any](list []T, fits func(T) bool) *T {
	if i := slices.IndexFunc(list, fits); i >= 0 {
		x := list[i]
		return &x
	}
	return nil
}
