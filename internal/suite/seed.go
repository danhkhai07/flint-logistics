package suite

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/platform/database"
	"flintsoftware.vn/flint-logistics/internal/transport/app"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
	"flintsoftware.vn/flint-logistics/internal/transport/sqlite"
)

// seedData is demo.json of the client. Things go by a key. The weeks before today are made up from "work", the kinds of
// loads that customers send again and again; "trips" and "waiting" are what goes on right now, in hours from now.
type seedData struct {
	Customers []struct {
		Key string `json:"key"`
		app.CustomerInput
	} `json:"customers"`
	Drivers []struct {
		Key   string `json:"key"`
		Until int    `json:"until"` // days that the licence is good for
		User  string `json:"user"`
		app.DriverInput
	} `json:"drivers"`
	Trucks []seedTruck `json:"trucks"`
	Rates  []struct {
		Customer string `json:"customer"`
		app.RateInput
	} `json:"rates"`
	Work []struct {
		Kinds []domain.TruckKind `json:"kinds"`
		Hired int                `json:"hired"`
		seedOrder
	} `json:"work"`
	Trips []struct {
		Truck   string      `json:"truck"`
		Driver  string      `json:"driver"`
		Second  string      `json:"second"`
		Start   float64     `json:"start"`
		Trouble string      `json:"trouble"`
		Orders  []seedOrder `json:"orders"`
		app.TripInput
	} `json:"trips"`
	Waiting []seedOrder `json:"waiting"`
	Costs   []struct {
		Truck string `json:"truck"`
		Ago   int    `json:"ago"`
		app.CostInput
	} `json:"costs"`
	Photo string `json:"photo"`
	Sign  string `json:"sign"`
}
type seedTruck struct {
	Key    string  `json:"key"`
	Driver string  `json:"driver"`
	Txt    string  `json:"txt"`   // who drives a partner's truck
	Since  int64   `json:"since"` // km since the last service
	Days   [3]int  `json:"days"`  // that the inspection, the insurance and the permit are good for; 0 has none
	Thirst float64 `json:"thirst"`
	app.TruckInput
}
type seedOrder struct {
	Customer string   `json:"customer"`
	Pickup   float64  `json:"pickup"`
	Due      *float64 `json:"due"`
	Done     int      `json:"done"`   // 1 on the truck, 2 handed over
	Signed   *bool    `json:"papers"` // papers have to come back, unless it says no
	app.OrderInput
}

// run is a trip of the weeks before.
type run struct {
	truck  *seedTruck
	load   seedOrder
	start  time.Time
	pickup time.Time
	due    time.Time
}

type loader struct {
	*app.Service
	data      *seedData
	real      time.Time
	at        time.Time // the moment that is being played
	dice      *rand.Rand
	customers map[string]string
	drivers   map[string]string
	trucks    map[string]string
}

func (data *seedData) load(ctx context.Context, s *Suite) error {
	l := &loader{Service: s.Transport, data: data, real: time.Now(), dice: rand.New(rand.NewPCG(7, 2026)), customers: map[string]string{}, drivers: map[string]string{}, trucks: map[string]string{}}
	if s.Transport.Now != nil {
		l.real = s.Transport.Now()
	}
	now, actor := s.Transport.Now, s.actor
	s.Transport.Now, s.actor = func() time.Time { return l.at }, "Quốc Bảo"
	defer func() { s.Transport.Now, s.actor = now, actor }()
	for _, do := range []func(context.Context, *Suite) error{l.files, l.history, l.money, l.present} {
		if err := do(ctx, s); err != nil {
			return fmt.Errorf("sample data: %w", err)
		}
	}
	return nil
}

func (l *loader) hours(h float64) time.Time {
	return l.real.Add(time.Duration(h * float64(time.Hour))).Truncate(5 * time.Minute)
}
func (l *loader) day(n int) string {
	return kernel.AddDays(l.Config.Get().Clock().Day(kernel.Stamp(l.real)), n)
}
func (l *loader) between(a, b float64) float64 { return a + l.dice.Float64()*(b-a) }

func (l *loader) files(ctx context.Context, s *Suite) (err error) {
	l.at = l.hours(-24 * 200)
	for _, c := range l.data.Customers {
		if l.customers[c.Key], err = l.SaveCustomer(ctx, "", c.CustomerInput); err != nil {
			return err
		}
	}
	for _, d := range l.data.Drivers {
		if d.User != "" {
			id, err := database.One[string](ctx, s.DB, "SELECT id FROM users WHERE username=?", d.User)
			if err != nil {
				return err
			}
			if id != nil {
				d.UserID = *id
			}
		}
		d.LicenceUntil = l.day(d.Until)
		if l.drivers[d.Key], err = l.SaveDriver(ctx, "", d.DriverInput); err != nil {
			return err
		}
	}
	for i := range l.data.Trucks {
		t := &l.data.Trucks[i]
		if l.trucks[t.Key], err = l.saveTruck(ctx, "", t, t.Odometer.Float()-24_000); err != nil {
			return err
		}
	}
	for _, r := range l.data.Rates {
		r.CustomerID = l.customers[r.Customer]
		if _, err := l.SaveRate(ctx, "", r.RateInput); err != nil {
			return err
		}
	}
	return nil
}

func (l *loader) saveTruck(ctx context.Context, id string, t *seedTruck, odometer float64) (string, error) {
	in := t.TruckInput
	for i, to := range []*string{&in.Inspection, &in.Insurance, &in.Permit} {
		if t.Days[i] != 0 {
			if *to = l.day(t.Days[i]); id == "" { // it was good for all the trips before
				*to = l.day(400)
			}
		}
	}
	in.Active = true
	in.DriverID, in.Odometer, in.ServicedAt = l.drivers[t.Driver], kernel.N(max(0, odometer)), kernel.N(max(0, odometer-float64(t.Since)))
	return l.SaveTruck(ctx, id, in)
}

// history makes up the trips each truck did: it takes the load that lies nearest to where it stands, and rests.
func (l *loader) history(ctx context.Context, _ *Suite) error {
	runs := []run{}
	for i := range l.data.Trucks {
		t := &l.data.Trucks[i]
		stands, at := t.PlaceID, l.hours(-24*46+l.between(0, 40))
		busy := l.hours(-30)
		for _, x := range l.data.Trips { // it has to be back in time for what it does today
			if x.Truck == t.Key {
				busy = l.hours(min(x.Start, 0) - 14)
			}
		}
		for {
			best, near := -1, 1e9
			for k, w := range l.data.Work {
				if !slices.Contains(w.Kinds, t.Kind) || (w.Hired == 1) != (t.Partner != "") || w.Weight.Float() > t.Payload.Float() {
					continue
				}
				if km, _ := domain.Road(stands, w.FromID); km*l.between(.7, 1.5) < near {
					best, near = k, km
				}
			}
			if best < 0 {
				break
			}
			load := l.data.Work[best].seedOrder
			empty, _ := domain.Road(stands, load.FromID)
			if stands == load.FromID {
				empty = 0
			}
			km, _ := domain.Road(load.FromID, load.ToID)
			takes := func(km float64) float64 { return km/42 + math.Floor(km/470)*8.3 }
			pickup := at.Add(time.Duration((takes(empty) + .3) * float64(time.Hour)))
			eta := pickup.Add(time.Duration((takes(km) + 1.2) * float64(time.Hour)))
			due := eta.Add(time.Duration(l.between(-1.6, 7) * float64(time.Hour)))
			if eta.After(busy) {
				break
			}
			runs = append(runs, run{truck: t, load: load, start: at, pickup: pickup, due: due})
			stands = load.ToID
			at = eta.Add(time.Duration(l.between(11, map[bool]float64{true: 80, false: 44}[t.Partner != "" || t.Kind == "van"]) * float64(time.Hour)))
		}
	}
	slices.SortFunc(runs, func(a, b run) int { return cmp.Or(a.start.Compare(b.start), cmp.Compare(a.truck.Key, b.truck.Key)) })
	real, ok := l.Store.(sqlite.Store)
	if !ok {
		return fmt.Errorf("no place for the past in %T", l.Store)
	}
	memory, err := remember(ctx, real)
	if err != nil {
		return err
	}
	l.Store = memory
	defer func() { l.Store = real }()
	for i, r := range runs {
		if err := l.play(ctx, r, len(runs)-i); err != nil {
			return err
		}
	}
	return memory.save(ctx)
}

func round(v, to float64) kernel.Num { return kernel.N(math.Round(v/to) * to) }

func (l *loader) typed(o seedOrder, pickup, due time.Time) app.OrderInput {
	in := o.OrderInput
	if least := pickup.Add(time.Hour); due.Before(least) {
		due = least
	}
	in.CustomerID, in.Papers = l.customers[o.Customer], o.Signed == nil || *o.Signed
	in.PickupAt, in.DeliverBy = kernel.Stamp(pickup.Truncate(15*time.Minute)), kernel.Stamp(due.Truncate(15*time.Minute))
	if in.Price.Float() == 0 {
		in.Price = kernel.Num{}
	}
	for _, c := range l.data.Customers {
		if c.Key == o.Customer {
			in.FromContact, in.FromPhone = c.Contact, c.Phone
			if in.FromAddress == "" && c.PlaceID == in.FromID {
				in.FromAddress = c.Address
			}
		}
	}
	if in.ToContact != "" && in.ToPhone == "" {
		in.ToPhone = "0900 000 099"
	}
	return in
}

// play takes one trip of the past from the order to the papers. left tells how many come after it.
func (l *loader) play(ctx context.Context, r run, left int) error {
	l.at = r.start.Add(-time.Duration(l.between(9, 30) * float64(time.Hour)))
	order, err := l.SaveOrder(ctx, "", l.typed(r.load, r.pickup, r.due))
	if err != nil {
		return err
	}
	o, err := l.Store.Order(ctx, order)
	if err != nil {
		return err
	}
	l.at = l.at.Add(time.Duration(l.between(.3, 5) * float64(time.Hour)))
	in := app.TripInput{TruckID: l.trucks[r.truck.Key], DriverID: l.drivers[r.truck.Driver], DriverTxt: r.truck.Txt, StartAt: kernel.Stamp(r.start), OrderIDs: []string{order}}
	if r.truck.Partner != "" {
		in.Hire = round(float64(o.Price)*.78, 50_000)
	}
	id, err := l.SaveTrip(ctx, "", in)
	if err != nil {
		return err
	}
	j, err := l.Journey(ctx, id)
	if err != nil {
		return err
	}
	tell := func(order, kind, text string) error {
		return l.Store.SaveEvent(ctx, domain.Event{ID: kernel.NewID(), TripID: id, OrderID: order, At: kernel.Stamp(l.at), Kind: kind, Text: text, By: l.Asker(ctx).Name})
	}
	l.at = r.start.Add(time.Duration(l.between(-5, 25)) * time.Minute)
	if err := cmp.Or(j.Depart(kernel.Stamp(l.at), 0), tell("", "start", "")); err != nil {
		return err
	}
	fleet := l.Config.Get().Fleet
	expected := j.Expect(domain.Pace{Speed: fleet.Speed, Minutes: fleet.StopMinutes}, l.at)
	for i := range j.Stops {
		x := &j.Stops[i]
		at, _ := time.Parse(time.RFC3339, expected[i])
		l.at = at.Add(time.Duration(l.between(20, 50)) * time.Minute)
		var h domain.Handing
		if i == len(j.Stops)-1 {
			h.Receiver = []string{"Thủ kho Hùng", "Chị Lan kho", "Anh Tài", "Bảo vệ Phương", "Chị Hoa", "Anh Minh"}[l.dice.IntN(6)]
			if left < 9 {
				if err := l.prove(ctx, x.OrderID, left%2 == 0); err != nil {
					return err
				}
			}
		}
		if err := cmp.Or(j.Complete(x.ID, kernel.Stamp(l.at), h), tell(x.OrderID, string(x.Kind), h.Receiver)); err != nil {
			return err
		}
	}
	if r.truck.Partner == "" {
		if err := l.spend(ctx, id, r.truck, j.KM); err != nil {
			return err
		}
	}
	l.at = l.at.Add(20 * time.Minute)
	if err := cmp.Or(j.Close(kernel.Stamp(l.at), 0), tell("", "end", "")); err != nil {
		return err
	}
	end := l.at
	if back := end.Add(time.Duration(l.between(8, 60) * float64(time.Hour))); back.Before(l.real) && left > 3 {
		l.at = back
		at := kernel.Stamp(back)
		j.SettledAt = &at
		if err := tell("", "settle", ""); err != nil {
			return err
		}
	}
	if back := end.Add(time.Duration(l.between(20, 100) * float64(time.Hour))); back.Before(l.real) && left != 11 && left != 14 && j.Orders[order].WantsPapers() {
		l.at = back
		at := kernel.Stamp(back)
		j.Orders[order].PapersAt = &at
		if err := tell(order, "papers", j.Orders[order].Number); err != nil {
			return err
		}
	}
	return l.Keep(ctx, j)
}

// prove adds what a driver brings back from handing over: the signature, and sometimes a photo.
func (l *loader) prove(ctx context.Context, order string, photo bool) error {
	save := func(kind, data string) error {
		return l.Store.SaveProof(ctx, domain.Proof{ID: kernel.NewID(), OrderID: order, Kind: kind, Data: data, At: kernel.Stamp(l.at)})
	}
	if photo {
		if err := save("photo", l.data.Photo); err != nil {
			return err
		}
	}
	return save("sign", l.data.Sign)
}

// spend is what a driver writes down on the way.
func (l *loader) spend(ctx context.Context, id string, t *seedTruck, km float64) error {
	add := func(kind domain.CostKind, amount, litres float64, driver bool, note string) error {
		if amount = math.Round(amount/5_000) * 5_000; amount == 0 {
			return nil
		}
		return l.Store.SaveCost(ctx, domain.Cost{ID: kernel.NewID(), TripID: id, TruckID: l.trucks[t.Key], Kind: kind, Amount: int64(amount), Litres: math.Round(litres*10) / 10, ByDriver: driver, At: kernel.Stamp(l.at), Note: note, By: t.Driver})
	}
	litres := km * t.Fuel.Float() / 100 * l.between(.95, 1.06) * cmp.Or(t.Thirst, 1)
	big := map[domain.TruckKind]float64{"container": 1.5, "flatbed": 1.2, "heavy": 1, "medium": .7, "cold": .7, "light": .4, "van": .4}[t.Kind]
	return cmp.Or(add("fuel", litres*l.Config.Get().Fleet.FuelPrice, litres, l.dice.IntN(3) == 0, ""), add("toll", km*l.Config.Get().Fleet.TollKM*big*l.between(.85, 1.05), 0, false, "Thu phí không dừng"),
		add("food", km/470*180_000, 0, true, ""), add("load", map[bool]float64{true: l.between(150_000, 450_000)}[l.dice.IntN(3) == 0], 0, true, "Bốc xếp"))
}

// money bills the customers twice a month. Most pay in time.
func (l *loader) money(ctx context.Context, _ *Suite) error {
	for _, ago := range []int{31, 17, 4} {
		l.at = l.hours(float64(-24 * ago))
		for i, c := range l.data.Customers {
			if ago == 4 && i%2 == 0 { // still to be done
				continue
			}
			orders, err := l.Store.Unbilled(ctx)
			if err != nil {
				return err
			}
			in := app.BillInput{CustomerID: l.customers[c.Key]}
			for _, o := range orders {
				if o.CustomerID == in.CustomerID && *o.DeliveredAt < kernel.Stamp(l.at) && !o.WantsPapers() && (o.PapersAt == nil || *o.PapersAt < kernel.Stamp(l.at)) {
					in.OrderIDs = append(in.OrderIDs, o.ID)
				}
			}
			if len(in.OrderIDs) == 0 {
				continue
			}
			bill, err := l.SaveBill(ctx, in)
			if err != nil {
				return err
			}
			b, err := l.Store.Bill(ctx, bill)
			if err != nil {
				return err
			}
			paid := min(ago-1, int(c.TermDays.Float())-l.dice.IntN(6))
			if ago == 4 || c.Key == "gach" && ago == 17 || c.Key == "nongsan" && ago == 17 || c.TermDays.Float() > float64(ago) {
				continue
			}
			at := l.at
			l.at = at.Add(time.Duration(paid) * 24 * time.Hour)
			amount := float64(b.Total)
			if c.Key == "sieuthi" { // pays in parts
				amount = math.Round(amount*.6/1e5) * 1e5
			}
			_, err = l.SaveReceipt(ctx, app.ReceiptInput{BillID: bill, Amount: kernel.N(amount), Method: l.Config.Get().PaymentMethods[1], Note: "Chuyển khoản " + b.Number})
			if l.at = at; err != nil {
				return err
			}
		}
	}
	for _, c := range l.data.Costs {
		l.at = l.hours(float64(-24*c.Ago) - 3)
		c.TruckID = l.trucks[c.Truck]
		if _, err := l.SpendOnTruck(ctx, c.CostInput); err != nil {
			return err
		}
	}
	return nil
}

// present is what goes on right now.
func (l *loader) present(ctx context.Context, _ *Suite) error {
	l.at = l.hours(-40)
	for i := range l.data.Trucks { // after all those trips, each stands where today begins
		t := &l.data.Trucks[i]
		if _, err := l.saveTruck(ctx, l.trucks[t.Key], t, t.Odometer.Float()); err != nil {
			return err
		}
	}
	for i := range l.data.Trips {
		x := &l.data.Trips[i]
		start := l.hours(x.Start)
		in, stands := x.TripInput, ""
		for _, t := range l.data.Trucks {
			if t.Key == x.Truck {
				in.DriverTxt, stands = t.Txt, t.PlaceID
			}
		}
		in.TruckID, in.DriverID, in.SecondID, in.StartAt = l.trucks[x.Truck], l.drivers[x.Driver], l.drivers[x.Second], kernel.Stamp(start)
		done := map[string]int{}
		for k, o := range x.Orders {
			l.at = start.Add(-time.Duration(l.between(5, 20) * float64(time.Hour)))
			if l.at.After(l.real) {
				l.at = l.real.Add(-time.Duration(l.between(1, 4) * float64(time.Hour)))
			}
			empty, _ := domain.Road(stands, o.FromID)
			if stands == o.FromID {
				empty = 0
			}
			km, _ := domain.Road(o.FromID, o.ToID)
			pickup := start.Add(time.Duration(empty / 48 * float64(time.Hour)))
			due := pickup.Add(time.Duration((km/42 + math.Floor(km/480)*8.5 + 3.5 + float64(k)*1.6) * float64(time.Hour)))
			if o.Due != nil {
				due = l.hours(*o.Due)
			}
			id, err := l.SaveOrder(ctx, "", l.typed(o, pickup, due))
			if err != nil {
				return err
			}
			in.OrderIDs, done[id] = append(in.OrderIDs, id), o.Done
		}
		l.at = l.at.Add(35 * time.Minute)
		id, err := l.SaveTrip(ctx, "", in)
		if err != nil {
			return err
		}
		if x.Orders[0].Done == 0 {
			continue
		}
		l.at = start
		if err := l.StartTrip(ctx, id, app.OdometerInput{}); err != nil {
			return err
		}
		for {
			v, err := l.TripDetail(ctx, id)
			if err != nil {
				return err
			}
			next := slices.IndexFunc(v.Stops, func(s app.StopView) bool {
				return s.DoneAt == nil && (s.Kind == domain.Pick && done[s.OrderID] > 0 || s.Kind == domain.Drop && done[s.OrderID] > 1)
			})
			if next < 0 {
				break
			}
			s := v.Stops[next]
			at, _ := time.Parse(time.RFC3339, s.Expected)
			if l.at = at.Add(35 * time.Minute); next > 0 && s.KM == 0 { // the same yard
				l.at = at.Add(4 * time.Minute)
			}
			if l.at.After(l.real) {
				l.at = l.real.Add(-10 * time.Minute)
			}
			stop := app.StopInput{StopID: s.ID}
			if s.Kind == domain.Drop {
				for _, o := range v.Orders {
					if o.ID == s.OrderID {
						stop.Receiver, stop.Collected = o.ToContact, kernel.N(float64(o.COD))
					}
				}
				stop.Sign, stop.Photos = l.data.Sign, []string{l.data.Photo}
			}
			if err := l.FinishStop(ctx, id, stop); err != nil {
				return err
			}
		}
		if x.Trouble != "" {
			l.at = l.hours(-.5)
			if err := l.Trouble(ctx, id, app.TroubleInput{Text: x.Trouble}); err != nil {
				return err
			}
		}
		if x.Driver != "" && x.Start < -2 {
			l.at = start.Add(50 * time.Minute)
			if err := l.AddCost(ctx, id, app.CostInput{Kind: "fuel", Amount: kernel.N(780_000), Litres: kernel.N(40), ByDriver: true}); err != nil {
				return err
			}
		}
	}
	for _, o := range l.data.Waiting {
		l.at = l.hours(-l.between(1, 9))
		if _, err := l.SaveOrder(ctx, "", l.typed(o, l.hours(o.Pickup), l.hours(*o.Due))); err != nil {
			return err
		}
	}
	return nil
}
