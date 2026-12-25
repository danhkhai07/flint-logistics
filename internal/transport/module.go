// Package transport is the domain of carrying goods by road (vận tải).
package transport

import (
	"context"
	"strings"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/platform/config"
	"flintsoftware.vn/flint-logistics/internal/platform/database"
	"flintsoftware.vn/flint-logistics/internal/platform/numbering"
	"flintsoftware.vn/flint-logistics/internal/platform/router"
	"flintsoftware.vn/flint-logistics/internal/transport/app"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
	"flintsoftware.vn/flint-logistics/internal/transport/sqlite"
)

const Name = "transport"

var (
	Migrations = sqlite.Migrations
	Tables     = sqlite.Tables
)

func New(db *database.DB, cfg *config.Live, numbers numbering.Numbering, people app.Accounts, asker func(context.Context) app.Viewer) *app.Service {
	return &app.Service{Store: sqlite.Store{DB: db, Numbers: numbers}, Config: cfg, People: people, Asker: asker}
}

func Routes(r *router.Router, s *app.Service) {
	get := func(path string, do func(ctx context.Context, q *router.Request) (any, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) { return router.OK(do(ctx, q)) })
	}
	remove := func(path string, do func(ctx context.Context, id string) error) {
		r.Handle("DELETE "+path, func(ctx context.Context, q *router.Request) (router.Response, error) {
			return router.OK(router.Done, do(ctx, q.Param("id")))
		})
	}
	places(r)
	get("/api/live", func(ctx context.Context, _ *router.Request) (any, error) { return s.Live(ctx) })
	get("/api/dispatch", func(ctx context.Context, _ *router.Request) (any, error) { return s.Dispatch(ctx) })
	r.Handle("GET /api/plan/try", try(s))
	get("/api/mine", func(ctx context.Context, _ *router.Request) (any, error) { return s.Mine(ctx) })

	get("/api/orders", func(ctx context.Context, q *router.Request) (any, error) {
		return s.OrderList(ctx, q.Query.Get("customer"))
	})
	get("/api/orders/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.OrderDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/orders", s.SaveOrder)
	r.Handle("POST /api/orders/{id}/cancel", step(s.CancelOrder))
	r.Handle("POST /api/orders/{id}/release", step(func(ctx context.Context, id string, _ struct{}) error { return s.ReleaseOrder(ctx, id) }))
	get("/api/price", func(ctx context.Context, q *router.Request) (any, error) {
		number := func(name string) float64 {
			var n kernel.Num
			if n.UnmarshalJSON([]byte(`"`+strings.ReplaceAll(q.Query.Get(name), `"`, "")+`"`)) != nil {
				return 0
			}
			v, _ := n.Or(0).Within(0, 1e6)
			return v
		}
		return s.Price(ctx, q.Query.Get("customer"), q.Query.Get("from"), q.Query.Get("to"), domain.TruckKind(q.Query.Get("kind")), number("weight"), number("volume"))
	})
	get("/api/papers", func(ctx context.Context, _ *router.Request) (any, error) { return s.Papers(ctx) })
	r.Handle("POST /api/papers", step(func(ctx context.Context, _ string, in app.PapersInput) error { return s.TakePapers(ctx, in) }))

	get("/api/trips", func(ctx context.Context, q *router.Request) (any, error) {
		return s.TripList(ctx, q.Query.Get("month"), q.Query.Get("unsettled") != "")
	})
	get("/api/trips/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.TripDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/trips", s.SaveTrip)
	r.Handle("POST /api/trips/{id}/start", step(s.StartTrip))
	r.Handle("POST /api/trips/{id}/arrive", step(s.Arrive))
	r.Handle("POST /api/trips/{id}/stop", step(s.FinishStop))
	r.Handle("POST /api/trips/{id}/trouble", step(s.Trouble))
	r.Handle("POST /api/trips/{id}/position", step(s.Position))
	r.Handle("POST /api/trips/{id}/costs", step(s.AddCost))
	r.Handle("POST /api/trips/{id}/finish", step(s.FinishTrip))
	r.Handle("POST /api/trips/{id}/reorder", step(s.ReorderTrip))
	r.Handle("POST /api/trips/{id}/cancel", step(func(ctx context.Context, id string, _ struct{}) error { return s.CancelTrip(ctx, id) }))
	r.Handle("POST /api/trips/{id}/settle", step(func(ctx context.Context, id string, _ struct{}) error { return s.SettleTrip(ctx, id) }))
	r.Handle("POST /api/costs", made(s.SpendOnTruck))
	remove("/api/costs/{id}", s.RemoveCost)

	get("/api/trucks", func(ctx context.Context, _ *router.Request) (any, error) { return s.TruckList(ctx) })
	router.Save(r, "/api/trucks", s.SaveTruck)
	get("/api/drivers", func(ctx context.Context, _ *router.Request) (any, error) { return s.DriverList(ctx) })
	router.Save(r, "/api/drivers", s.SaveDriver)
	get("/api/customers", func(ctx context.Context, _ *router.Request) (any, error) { return s.CustomerList(ctx) })
	router.Save(r, "/api/customers", s.SaveCustomer)
	get("/api/rates", func(ctx context.Context, _ *router.Request) (any, error) { return s.RateList(ctx) })
	router.Save(r, "/api/rates", s.SaveRate)
	remove("/api/rates/{id}", s.RemoveRate)

	get("/api/billing", func(ctx context.Context, _ *router.Request) (any, error) { return s.Billing(ctx) })
	get("/api/bills/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.BillDetail(ctx, q.Param("id")) })
	r.Handle("POST /api/bills", made(s.SaveBill))
	r.Handle("POST /api/bills/{id}/cancel", step(func(ctx context.Context, id string, _ struct{}) error { return s.CancelBill(ctx, id) }))
	r.Handle("POST /api/receipts", made(s.SaveReceipt))
	r.Handle("POST /api/receipts/{id}/cancel", step(func(ctx context.Context, id string, _ struct{}) error { return s.CancelReceipt(ctx, id) }))
	get("/api/report", func(ctx context.Context, q *router.Request) (any, error) { return s.Report(ctx, q.Query.Get("month")) })
}

// PublicRoutes are for customers, who have no account: only the way of the one order whose link they were given.
func PublicRoutes(r *router.Router, s *app.Service) {
	places(r)
	r.Handle("GET /api/track/{code}", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.Track(ctx, q.Param("code")))
	})
}

// PlaceList is the map: the same for everybody.
type PlaceList struct {
	Places []domain.Place `json:"places"`
	Roads  [][]string     `json:"roads"` // pairs of places that lie next to each other
}

func places(r *router.Router) {
	r.Handle("GET /api/places", func(context.Context, *router.Request) (router.Response, error) {
		return router.OK(PlaceList{domain.Places, domain.Roads()}, nil)
	})
}

// try reads a trip from the address: it is asked for on every click while planning.
func try(s *app.Service) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		in := app.TripInput{TruckID: q.Query.Get("truck"), DriverID: q.Query.Get("driver"), SecondID: q.Query.Get("second"), StartAt: q.Query.Get("start")}
		if list := q.Query.Get("orders"); list != "" {
			in.OrderIDs = strings.Split(list, ",")
		}
		for name, to := range map[string]*kernel.Num{"hire": &in.Hire, "pay": &in.Pay} {
			if v := strings.ReplaceAll(q.Query.Get(name), `"`, ""); v != "" {
				if err := to.UnmarshalJSON([]byte(`"` + v + `"`)); err != nil {
					return router.Response{}, kernel.Invalid("Số tiền không hợp lệ.")
				}
			}
		}
		return router.OK(s.Try(ctx, q.Query.Get("trip"), in))
	}
}

func step[In any](do func(ctx context.Context, id string, in In) error) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in In
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.OK(router.Done, do(ctx, q.Param("id"), in))
	}
}
func made[In any](do func(ctx context.Context, in In) (string, error)) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in In
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		id, err := do(ctx, in)
		return router.Created(router.IDReply{ID: id}, err)
	}
}

var Types = []any{app.CustomerInput{}, app.RateInput{}, app.DriverInput{}, app.TruckInput{}, app.OrderInput{}, app.PapersInput{}, app.TripInput{}, app.StopInput{}, app.CostInput{}, app.BillInput{}, app.ReceiptInput{},
	PlaceList{}, app.LiveView{}, app.DispatchView{}, app.TryView{}, app.OrderList{}, app.OrderDetail{}, app.PriceView{}, app.TripList{}, app.PapersView{}, app.TruckList{}, app.DriverList{}, app.CustomerList{}, app.RateList{},
	app.BillingView{}, app.BillDetail{}, app.ReportView{}, app.MineView{}, app.TrackView{}}
var Unions = []any{domain.TruckKinds, domain.PriceUnits, domain.OrderStatuses, domain.TripStatuses, domain.StopKinds, domain.CostKinds}
