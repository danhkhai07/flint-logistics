// Package app holds the use cases of carrying goods: taking orders, planning trips, following them on the road, and
// getting paid.
package app

import (
	"context"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/platform/config"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

// Viewer is who is asking. Somebody who does not see all trips only gets the ones they drive themselves.
type Viewer struct {
	ID, Name string
	All      bool // sees every trip, not only the own ones
	Money    bool // collects and settles
}

// Account is somebody who can sign in.
type Account struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// Accounts knows who can sign in.
type Accounts interface {
	Accounts(ctx context.Context) ([]Account, error)
}

type Store interface {
	Next(ctx context.Context, series string) (string, error)

	Customers(ctx context.Context) ([]domain.Customer, error)
	Customer(ctx context.Context, id string) (*domain.Customer, error)
	SaveCustomer(ctx context.Context, c domain.Customer) error
	Rates(ctx context.Context) ([]domain.Rate, error)
	SaveRate(ctx context.Context, r domain.Rate) error
	DropRate(ctx context.Context, id string) error
	Drivers(ctx context.Context) ([]domain.Driver, error)
	SaveDriver(ctx context.Context, d domain.Driver) error
	Trucks(ctx context.Context) ([]domain.Truck, error)
	SaveTruck(ctx context.Context, t domain.Truck) error

	Order(ctx context.Context, id string) (*domain.Order, error)
	OrderByCode(ctx context.Context, code string) (*domain.Order, error)
	SaveOrder(ctx context.Context, o domain.Order) error
	OrdersWith(ctx context.Context, status domain.OrderStatus) ([]domain.Order, error)
	OrdersSince(ctx context.Context, since string) ([]domain.Order, error)
	OrdersOf(ctx context.Context, customerID string) ([]domain.Order, error)
	Handed(ctx context.Context, from, to string) ([]domain.Order, error)
	Unbilled(ctx context.Context) ([]domain.Order, error)
	OrdersIn(ctx context.Context, billID string) ([]domain.Order, error)
	Paperless(ctx context.Context) ([]domain.Order, error)
	Proofs(ctx context.Context, orderID string) ([]domain.Proof, error)
	SaveProof(ctx context.Context, p domain.Proof) error

	Trip(ctx context.Context, id string) (*domain.Trip, error)
	SaveTrip(ctx context.Context, t domain.Trip) error
	Trips(ctx context.Context, from, to string) ([]domain.Trip, error)
	OpenTrips(ctx context.Context) ([]domain.Trip, error)
	Unsettled(ctx context.Context) ([]domain.Trip, error)
	TripsBy(ctx context.Context, driverID, since string) ([]domain.Trip, error)
	Aboard(ctx context.Context, trips []string) ([]domain.Stop, []domain.Order, []domain.Cost, error)
	SaveStops(ctx context.Context, tripID string, stops []domain.Stop) error
	Cost(ctx context.Context, id string) (*domain.Cost, error)
	SaveCost(ctx context.Context, c domain.Cost) error
	DropCost(ctx context.Context, id string) error
	TruckCosts(ctx context.Context, from, to string) ([]domain.Cost, error)
	Events(ctx context.Context, tripID, orderID string) ([]domain.Event, error)
	SaveEvent(ctx context.Context, e domain.Event) error

	Bills(ctx context.Context) ([]domain.Bill, error)
	Bill(ctx context.Context, id string) (*domain.Bill, error)
	SaveBill(ctx context.Context, b domain.Bill) error
	Receipts(ctx context.Context) ([]domain.Receipt, error)
	Receipt(ctx context.Context, id string) (*domain.Receipt, error)
	SaveReceipt(ctx context.Context, r domain.Receipt) error
}

type Service struct {
	Store  Store
	People Accounts
	Config *config.Live
	Asker  func(ctx context.Context) Viewer
	Now    func() time.Time // the sample data plays days that are over; otherwise nil
}

func (s *Service) time() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
func (s *Service) now() string          { return kernel.Stamp(s.time()) }
func (s *Service) today() string        { return s.clock().Day(s.now()) }
func (s *Service) clock() kernel.Clock  { return s.Config.Get().Clock() }
func (s *Service) fleet() *config.Fleet { return &s.Config.Get().Fleet }
func (s *Service) pace() domain.Pace {
	return domain.Pace{Speed: s.fleet().Speed, Minutes: s.fleet().StopMinutes}
}

// tell adds a line to the story of a trip, an order or both.
func (s *Service) tell(ctx context.Context, tripID, orderID, kind, text string) error {
	return s.Store.SaveEvent(ctx, domain.Event{ID: kernel.NewID(), TripID: tripID, OrderID: orderID, At: s.now(), Kind: kind, Text: text, By: s.Asker(ctx).Name})
}

func find[T any](list []T, id string, name func(*T) string) *T {
	for i := range list {
		if name(&list[i]) == id {
			return &list[i]
		}
	}
	return nil
}

func index[T any](list []T, name func(*T) string) map[string]*T {
	out := make(map[string]*T, len(list))
	for i := range list {
		out[name(&list[i])] = &list[i]
	}
	return out
}

// stale refuses a change made on a page that somebody else has overtaken.
func stale(sent kernel.Num, now int64) error {
	if sent.Filled() && int64(sent.Float()) != now {
		return kernel.Refuse(kernel.KindConflict, "Có người vừa sửa. Tải lại rồi thử lại.")
	}
	return nil
}
