package app

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

// Counts are the numbers on the road that every order takes, shown in the menu.
type Counts struct {
	Waiting int `json:"waiting"` // orders without a truck
	Ready   int `json:"ready"`   // trips that have not left
	Running int `json:"running"`
	Papers  int `json:"papers"`
	Unpaid  int `json:"unpaid"` // customers to bill or to ask for money
	Alerts  int `json:"alerts"`
}

type OrderView struct {
	domain.Order
	Customer   string `json:"customer"`
	TripNumber string `json:"trip_number"`
	Plate      string `json:"plate"`
	Driver     string `json:"driver"`
	ETA        string `json:"eta"`  // when it will be handed over; empty without a truck
	Late       int    `json:"late"` // minutes behind the promise, on the road or when it was handed over
	Days       int    `json:"days"` // since it was handed over, for papers
	Worth      int64  `json:"worth"`
}

// TripView is a trip with where it is now and how it is going.
type TripView struct {
	domain.Trip
	Plate       string          `json:"plate"`
	Kind        string          `json:"kind"`
	Payload     float64         `json:"payload"`
	Volume      float64         `json:"volume"`
	Partner     string          `json:"partner"`
	Driver      string          `json:"driver"`
	Second      string          `json:"second"`
	DriverPhone string          `json:"driver_phone"`
	Stops       []StopView      `json:"stops"`
	Orders      []OrderView     `json:"orders"`
	Weight      float64         `json:"weight"` // on the truck now, or to be loaded
	Filled      float64         `json:"filled"` // m3
	Fill        float64         `json:"fill"`   // share of the truck that is taken, by weight or by room, whichever is more
	At          int             `json:"at"`     // the stop it is on its way to
	Along       float64         `json:"along"`  // share of the whole way that is done
	Passed      []string        `json:"passed"` // places the road went through
	Ahead       []string        `json:"ahead"`
	Fresh       bool            `json:"fresh"` // the position was sent by the driver just now, not worked out
	ETA         string          `json:"eta"`
	Late        int             `json:"late"`
	Trouble     string          `json:"trouble"`
	Freight     int64           `json:"freight"`
	Costs       []domain.Cost   `json:"costs"`
	Result      *domain.Result  `json:"result"`
	Balance     *domain.Balance `json:"balance"`
	Events      []domain.Event  `json:"events"`
}
type StopView struct {
	domain.Stop
	Expected string  `json:"expected"`
	Along    float64 `json:"along"` // where on the whole way it lies
}

// world is what names are looked up in.
type world struct {
	customers map[string]*domain.Customer
	trucks    map[string]*domain.Truck
	drivers   map[string]*domain.Driver
	fleet     []domain.Truck
	people    []domain.Driver
	clients   []domain.Customer
}

func (s *Service) world(ctx context.Context) (*world, error) {
	w := &world{}
	var err error
	if w.clients, err = s.Store.Customers(ctx); err != nil {
		return nil, err
	}
	if w.fleet, err = s.Store.Trucks(ctx); err != nil {
		return nil, err
	}
	if w.people, err = s.Store.Drivers(ctx); err != nil {
		return nil, err
	}
	w.customers = index(w.clients, func(c *domain.Customer) string { return c.ID })
	w.trucks = index(w.fleet, func(t *domain.Truck) string { return t.ID })
	w.drivers = index(w.people, func(d *domain.Driver) string { return d.ID })
	return w, nil
}
func (w *world) customer(id string) string {
	if c := w.customers[id]; c != nil {
		return c.Name
	}
	return ""
}
func (w *world) driver(t *domain.Trip) string {
	if d := w.drivers[t.DriverID]; d != nil {
		return d.Name
	}
	return t.DriverTxt
}

func minutes(from, to string) int {
	a, _ := time.Parse(time.RFC3339, from)
	b, _ := time.Parse(time.RFC3339, to)
	return int(b.Sub(a).Minutes())
}

// behind is how late something is, once it is more than people shrug at.
func (s *Service) behind(promise, at string) int {
	if late := minutes(promise, at); float64(late) > s.fleet().LateMinutes {
		return late
	}
	return 0
}

func (s *Service) orderView(w *world, o domain.Order, j *domain.Journey, eta string) OrderView {
	v := OrderView{Order: o, Customer: w.customer(o.CustomerID), ETA: eta, Worth: o.Worth()}
	if j != nil {
		v.TripNumber, v.Driver = j.Number, w.driver(&j.Trip)
		if j.Truck != nil {
			v.Plate = j.Truck.Plate
		}
	}
	switch {
	case o.Status == domain.Delivered:
		v.Late, v.Days = s.behind(o.DeliverBy, *o.DeliveredAt), s.clock().Since(*o.DeliveredAt)
	case eta != "":
		v.Late = s.behind(o.DeliverBy, eta)
	}
	return v
}

func (s *Service) tripView(w *world, j *domain.Journey, costs []domain.Cost) TripView {
	now, pace := s.time(), s.pace()
	v := TripView{Trip: j.Trip, Driver: w.driver(&j.Trip), Stops: []StopView{}, Orders: []OrderView{}, Costs: costs, Passed: []string{}, Ahead: []string{}, Events: []domain.Event{}}
	if v.Costs == nil {
		v.Costs = []domain.Cost{}
	}
	if d := w.drivers[j.DriverID]; d != nil {
		v.DriverPhone = d.Phone
	} else if j.Truck != nil {
		v.DriverPhone = j.Truck.Phone
	}
	if d := w.drivers[j.SecondID]; d != nil {
		v.Second = d.Name
	}
	if t := j.Truck; t != nil {
		v.Plate, v.Kind, v.Payload, v.Volume, v.Partner = t.Plate, string(t.Kind), t.Payload, t.Volume, t.Partner
	}
	expected, eta := j.Expect(pace, now), map[string]string{}
	at, share := j.Where(pace, now)
	v.At = at
	done, sum := 0.0, 0.0
	for i, x := range j.Stops {
		sum += x.KM
		switch {
		case i < at:
			done += x.KM
		case i == at && j.Status == domain.Running:
			done += x.KM * share
		}
		if x.Kind == domain.Drop {
			eta[x.OrderID] = expected[i]
		}
	}
	if sum > 0 {
		v.Along = done / sum
	}
	run := 0.0
	for i, x := range j.Stops {
		run += x.KM
		y := StopView{Stop: x, Expected: expected[i]}
		if sum > 0 {
			y.Along = run / sum
		}
		v.Stops = append(v.Stops, y)
		if o := j.Orders[x.OrderID]; x.Kind == domain.Pick && o != nil {
			ov := s.orderView(w, *o, j, "")
			v.Orders = append(v.Orders, ov)
		}
	}
	for i := range v.Orders { // the stops of all orders are known only now
		o := &v.Orders[i]
		o.ETA = eta[o.ID]
		if o.Status != domain.Delivered {
			o.Late = s.behind(o.DeliverBy, o.ETA)
		}
		v.Late = max(v.Late, o.Late)
		v.Trouble = cmp.Or(v.Trouble, o.Trouble)
		v.Freight += o.Worth
	}
	if n := len(expected); n > 0 {
		v.ETA = expected[n-1]
	}
	v.Weight, v.Filled = j.Aboard()
	if v.Payload > 0 {
		v.Fill = v.Weight / v.Payload
	}
	if v.Volume > 0 {
		v.Fill = max(v.Fill, v.Filled/v.Volume)
	}
	s.draw(&v, j, at, share)
	r, b := j.Result(costs), j.Balance(costs)
	v.Result, v.Balance = &r, &b
	return v
}

// draw lays the trip on the map: the places it went through, where it is, and what lies ahead.
func (s *Service) draw(v *TripView, j *domain.Journey, at int, share float64) {
	add := func(list *[]string, more ...string) {
		for _, p := range more {
			if n := len(*list); n == 0 || (*list)[n-1] != p {
				*list = append(*list, p)
			}
		}
	}
	from := j.FromID
	fresh := j.Status == domain.Running && j.SeenAt > kernel.Stamp(s.time().Add(-30*time.Minute))
	if !fresh {
		if p := domain.PlaceOf(from); p != nil {
			v.Lat, v.Lng = p.Lat, p.Lng
		}
	}
	add(&v.Passed, from)
	for i, x := range j.Stops {
		km, through := domain.Road(from, x.PlaceID)
		switch {
		case i < at:
			add(&v.Passed, through...)
			if p := domain.PlaceOf(x.PlaceID); p != nil && !fresh {
				v.Lat, v.Lng = p.Lat, p.Lng
			}
		case i == at && from != x.PlaceID:
			if !fresh {
				v.Lat, v.Lng = domain.Along(through, share)
			}
			gone := 0.0
			for k, p := range through {
				if k > 0 {
					gone += domain.LengthOf(through[k-1 : k+1])
				}
				if gone <= km*share {
					add(&v.Passed, p)
				} else {
					add(&v.Ahead, p)
				}
			}
		default:
			add(&v.Ahead, through...)
		}
		from = x.PlaceID
	}
	v.Fresh = fresh
}

func (s *Service) tripViews(ctx context.Context, w *world, trips []domain.Trip) ([]TripView, []*domain.Journey, error) {
	list, costs, err := s.journeys(ctx, trips)
	if err != nil {
		return nil, nil, err
	}
	out := make([]TripView, len(list))
	for i, j := range list {
		out[i] = s.tripView(w, j, costs[j.ID])
	}
	return out, list, nil
}

func (s *Service) TripDetail(ctx context.Context, id string) (*TripView, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	j, costs, err := s.journey(ctx, id)
	if err != nil {
		return nil, err
	}
	v := s.tripView(w, j, costs)
	v.Events, err = s.Store.Events(ctx, id, "")
	return &v, err
}

type OrderDetail struct {
	OrderView
	Trip   *TripView      `json:"trip"`
	Events []domain.Event `json:"events"`
	Proofs []domain.Proof `json:"proofs"`
	Bill   string         `json:"bill"`
}

func (s *Service) OrderDetail(ctx context.Context, id string) (*OrderDetail, error) {
	o, err := s.order(ctx, id)
	if err != nil {
		return nil, err
	}
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	out := &OrderDetail{OrderView: s.orderView(w, *o, nil, "")}
	if o.TripID != "" {
		t, err := s.Store.Trip(ctx, o.TripID)
		if err != nil {
			return nil, err
		}
		if t != nil {
			views, _, err := s.tripViews(ctx, w, []domain.Trip{*t})
			if err != nil {
				return nil, err
			}
			out.Trip = &views[0]
			if v := find(out.Trip.Orders, id, func(o *OrderView) string { return o.ID }); v != nil {
				out.OrderView = *v
			}
		}
	}
	if o.BillID != "" {
		b, err := s.Store.Bill(ctx, o.BillID)
		if err != nil {
			return nil, err
		}
		if b != nil {
			out.Bill = b.Number
		}
	}
	if out.Events, err = s.Store.Events(ctx, "", id); err != nil {
		return nil, err
	}
	out.Proofs, err = s.Store.Proofs(ctx, id)
	return out, err
}

// ---------- the pages ----------

// Alert is something that needs a person.
type Alert struct {
	Kind       string `json:"kind"` // trouble, late, unplanned, undeparted, papers, overdue, settle, paper, service
	Bad        bool   `json:"bad"`  // cannot wait
	Title      string `json:"title"`
	Text       string `json:"text"`
	TripID     string `json:"trip_id"`
	OrderID    string `json:"order_id"`
	TruckID    string `json:"truck_id"`
	DriverID   string `json:"driver_id"`
	CustomerID string `json:"customer_id"`
	Count      int    `json:"count"`
}
type Today struct {
	Delivered int     `json:"delivered"`
	OnTime    int     `json:"on_time"`
	Due       int     `json:"due"`     // still to be handed over today
	Weight    float64 `json:"weight"`  // on the road now, kg
	Free      int     `json:"free"`    // own trucks without a trip
	Trucks    int     `json:"trucks"`  // own trucks
	Empty     float64 `json:"empty"`   // share of the km of today's trips without goods
	Freight   int64   `json:"freight"` // of what was handed over today
}
type LiveView struct {
	Now    string     `json:"now"`
	Counts Counts     `json:"counts"`
	Trips  []TripView `json:"trips"`
	Alerts []Alert    `json:"alerts"`
	Today  Today      `json:"today"`
	Parked []Parked   `json:"parked"`
}

// Parked is a truck that stands still.
type Parked struct {
	TruckID string `json:"truck_id"`
	Plate   string `json:"plate"`
	Kind    string `json:"kind"`
	PlaceID string `json:"place_id"`
}

func km(v float64) string { return kernel.FormatVN(math.Round(v)) }

func span(min int) string {
	switch {
	case min < 60:
		return kernel.FormatVN(float64(min)) + " phút"
	case min < 60*24:
		if min%60 < 5 {
			return kernel.FormatVN(float64(min/60)) + " giờ"
		}
		return kernel.FormatVN(float64(min/60)) + " giờ " + kernel.FormatVN(float64(min%60)) + " phút"
	}
	return kernel.FormatVN(float64(min/60/24)) + " ngày"
}

func roadOf(o *domain.Order) string {
	return domain.PlaceOf(o.FromID).Name + " → " + domain.PlaceOf(o.ToID).Name
}

func (s *Service) Live(ctx context.Context) (*LiveView, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	open, err := s.Store.OpenTrips(ctx)
	if err != nil {
		return nil, err
	}
	out := &LiveView{Now: s.now(), Alerts: []Alert{}, Parked: []Parked{}}
	if out.Trips, _, err = s.tripViews(ctx, w, open); err != nil {
		return nil, err
	}
	waiting, err := s.Store.OrdersWith(ctx, domain.Waiting)
	if err != nil {
		return nil, err
	}
	now, today, f := s.time(), s.today(), s.fleet()
	busy := map[string]bool{}
	whole, empty := 0.0, 0.0
	add := func(a Alert) { out.Alerts = append(out.Alerts, a) }
	for _, t := range out.Trips {
		busy[t.TruckID] = true
		whole, empty = whole+t.KM, empty+t.EmptyKM
		if t.Status == domain.Running {
			out.Counts.Running++
			out.Today.Weight += t.Weight
		} else {
			out.Counts.Ready++
			if late := s.behind(t.StartAt, out.Now); late > 0 {
				add(Alert{Kind: "undeparted", Bad: true, Title: t.Number + " chưa xuất phát", Text: "Trễ " + span(late) + " · " + t.Plate, TripID: t.ID})
			}
		}
		for _, o := range t.Orders {
			if o.Trouble != "" {
				add(Alert{Kind: "trouble", Bad: true, Title: o.Trouble, Text: t.Plate + " · " + o.Number + " · " + o.Customer, TripID: t.ID, OrderID: o.ID})
			} else if o.Late > 0 && o.Status != domain.Delivered && t.Status == domain.Running {
				add(Alert{Kind: "late", Bad: true, Title: o.Number + " trễ " + span(o.Late), Text: t.Plate + " · " + roadOf(&o.Order), TripID: t.ID, OrderID: o.ID})
			}
			if o.Status != domain.Delivered && s.clock().Day(o.ETA) == today {
				out.Today.Due++
			}
		}
	}
	if whole > 0 {
		out.Today.Empty = empty / whole
	}
	out.Counts.Waiting = len(waiting)
	soon := kernel.Stamp(now.Add(4 * time.Hour))
	for i := range waiting {
		if o := &waiting[i]; o.PickupAt < soon {
			text := "Lấy hàng lúc " + s.short(o.PickupAt)
			if o.PickupAt < out.Now {
				text = "Quá giờ lấy " + span(minutes(o.PickupAt, out.Now))
			}
			add(Alert{Kind: "unplanned", Bad: true, Title: o.Number + " chưa có xe", Text: text + " · " + roadOf(o), OrderID: o.ID})
		}
	}
	for i := range w.fleet {
		t := &w.fleet[i]
		if !t.Active {
			continue
		}
		if !t.Hired() {
			out.Today.Trucks++
			if !busy[t.ID] {
				out.Today.Free++
			}
		}
		if !busy[t.ID] && !t.Hired() {
			out.Parked = append(out.Parked, Parked{t.ID, t.Plate, string(t.Kind), t.PlaceID})
		}
	}
	s.papersOf(w, today, add)

	papers, err := s.Store.Paperless(ctx)
	if err != nil {
		return nil, err
	}
	out.Counts.Papers = len(papers)
	old := 0
	for _, o := range papers {
		if float64(s.clock().Since(*o.DeliveredAt)) > f.PaperDays {
			old++
		}
	}
	if old > 0 {
		add(Alert{Kind: "papers", Title: kernel.FormatVN(float64(old)) + " đơn chưa có biên bản về", Text: "Quá " + kernel.FormatVN(f.PaperDays) + " ngày, chưa lập bảng kê được", Count: old})
	}
	accounts, err := s.accounts(ctx, w)
	if err != nil {
		return nil, err
	}
	for _, a := range accounts {
		if a.Unbilled > 0 || a.Debt != 0 {
			out.Counts.Unpaid++
		}
		if a.Overdue > 0 && s.Asker(ctx).Money {
			add(Alert{Kind: "overdue", Bad: true, Title: a.Name + " quá hạn", Text: kernel.FormatVN(float64(a.Overdue)) + " ₫, trễ " + kernel.FormatVN(float64(a.OverdueDays)) + " ngày", CustomerID: a.ID})
		}
	}
	unsettled, err := s.Store.Unsettled(ctx)
	if err != nil {
		return nil, err
	}
	unsettled = slices.DeleteFunc(unsettled, func(t domain.Trip) bool { return t.DriverID == "" })
	if n := len(unsettled); n > 0 && s.Asker(ctx).Money {
		add(Alert{Kind: "settle", Title: kernel.FormatVN(float64(n)) + " chuyến chưa quyết toán", Text: "Tạm ứng, tiền thu hộ và chi phí của tài xế", Count: n})
	}
	done, err := s.Store.Handed(ctx, s.clock().Start(today), s.clock().End(today))
	if err != nil {
		return nil, err
	}
	for _, o := range done {
		out.Today.Delivered++
		out.Today.Freight += o.Worth()
		if s.behind(o.DeliverBy, *o.DeliveredAt) == 0 {
			out.Today.OnTime++
		}
	}
	rank := []string{"trouble", "late", "unplanned", "undeparted", "overdue", "paper", "service", "papers", "settle"}
	slices.SortStableFunc(out.Alerts, func(a, b Alert) int {
		return cmp.Or(cmp.Compare(map[bool]int{true: 0, false: 1}[a.Bad], map[bool]int{true: 0, false: 1}[b.Bad]), slices.Index(rank, a.Kind)-slices.Index(rank, b.Kind))
	})
	out.Counts.Alerts = len(out.Alerts)
	return out, nil
}

// papersOf warns about papers that run out and services that are due.
func (s *Service) papersOf(w *world, today string, add func(Alert)) {
	tell := func(who string, papers []domain.Paper, a Alert) {
		for _, p := range papers {
			if float64(p.Left) > s.fleet().WarnDays {
				continue
			}
			a.Kind, a.Bad, a.Title = "paper", p.Left < 0, p.Kind+" "+who
			switch {
			case p.Left < 0:
				a.Text = "Hết hạn " + kernel.FormatVN(float64(-p.Left)) + " ngày rồi"
			case p.Left == 0:
				a.Text = "Hết hạn hôm nay"
			default:
				a.Text = "Còn " + kernel.FormatVN(float64(p.Left)) + " ngày"
			}
			add(a)
		}
	}
	for i := range w.fleet {
		t := &w.fleet[i]
		if !t.Active || t.Hired() {
			continue
		}
		tell(t.Plate, t.Papers(today), Alert{TruckID: t.ID})
		if left, ok := t.ServiceLeft(); ok && left < 1000 {
			text := "Còn " + km(float64(left)) + " km"
			if left <= 0 {
				text = "Quá " + km(float64(-left)) + " km"
			}
			add(Alert{Kind: "service", Title: "Bảo dưỡng " + t.Plate, Text: text, TruckID: t.ID})
		}
	}
	for i := range w.people {
		if d := &w.people[i]; d.Active {
			tell(d.Name, d.Papers(today), Alert{DriverID: d.ID})
		}
	}
}

// ---------- planning ----------

type Lane struct {
	Truck  domain.Truck `json:"truck"`
	Driver string       `json:"driver"`
	Trips  []TripView   `json:"trips"`
	FreeAt string       `json:"free_at"` // empty when it stands ready
	Place  string       `json:"place"`   // where it will stand then
	Back   []string     `json:"back"`    // waiting orders near that place, so it need not come home empty
	Stop   string       `json:"stop"`    // why it may not go
}
type DispatchView struct {
	Now     string          `json:"now"`
	Counts  Counts          `json:"counts"`
	Waiting []OrderView     `json:"waiting"`
	Lanes   []Lane          `json:"lanes"`
	Drivers []domain.Driver `json:"drivers"`
}

const near = 70 // km that are worth going for a load on the way back

func (s *Service) Dispatch(ctx context.Context) (*DispatchView, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	waiting, err := s.Store.OrdersWith(ctx, domain.Waiting)
	if err != nil {
		return nil, err
	}
	trips, err := s.Store.Trips(ctx, kernel.Stamp(s.time().Add(-18*time.Hour)), "9999")
	if err != nil {
		return nil, err
	}
	views, journeys, err := s.tripViews(ctx, w, trips)
	if err != nil {
		return nil, err
	}
	out := &DispatchView{Now: s.now(), Waiting: []OrderView{}, Lanes: []Lane{}, Drivers: []domain.Driver{}}
	for _, o := range waiting {
		out.Waiting = append(out.Waiting, s.orderView(w, o, nil, ""))
	}
	for _, d := range w.people {
		if d.Active {
			out.Drivers = append(out.Drivers, d)
		}
	}
	open := slices.DeleteFunc(slices.Clone(journeys), func(j *domain.Journey) bool { return j.Status == domain.Done })
	for i := range w.fleet {
		t := &w.fleet[i]
		if !t.Active {
			continue
		}
		l := Lane{Truck: *t, Trips: []TripView{}, Back: []string{}}
		if d := w.drivers[t.DriverID]; d != nil {
			l.Driver = d.Name
		}
		for _, v := range views {
			if v.TruckID == t.ID {
				l.Trips = append(l.Trips, v)
				if v.Status != domain.Done && v.ETA > l.FreeAt {
					l.FreeAt = v.ETA
				}
			}
		}
		l.Place, _ = standsAt(t, open, "", "")
		if err := t.Roadworthy(s.today()); err != nil {
			l.Stop = err.Error()
		}
		if away, _ := domain.Road(l.Place, s.fleet().Base); away > near && l.Stop == "" {
			for _, o := range waiting {
				if to, _ := domain.Road(l.Place, o.FromID); to <= near && o.Weight <= t.Payload && o.DeliverBy > l.FreeAt {
					l.Back = append(l.Back, o.ID)
				}
			}
		}
		out.Lanes = append(out.Lanes, l)
	}
	return out, nil
}

// TryView is what a trip would look like. Nothing is stored.
type TryView struct {
	Refusal  string     `json:"refusal"`
	Warnings []string   `json:"warnings"`
	Trip     *TripView  `json:"trip"`
	Fuel     float64    `json:"fuel"`  // litres
	Guess    int64      `json:"guess"` // fuel and tolls
	Profit   int64      `json:"profit"`
	Trucks   []TruckFit `json:"trucks"` // the ones that suit these goods best come first
}
type TruckFit struct {
	TruckID string  `json:"truck_id"`
	Empty   float64 `json:"empty"` // km to the goods
	Fill    float64 `json:"fill"`
	FreeAt  string  `json:"free_at"`
}

func (s *Service) guess(j *domain.Journey) (litres float64, money int64) {
	if j.Truck.Hired() {
		return 0, 0
	}
	litres = j.KM * j.Truck.Fuel / 100
	return litres, kernel.Round((litres*s.fleet().FuelPrice+j.KM*s.fleet().TollKM*tollShare[j.Truck.Kind])/1000) * 1000
}

// tollShare is what each kind of truck pays at a toll gate, next to a big one.
var tollShare = map[domain.TruckKind]float64{"bike": 0, "van": .4, "light": .4, "medium": .7, "heavy": 1, "cold": .7, "container": 1.6, "flatbed": 1.2}

func (s *Service) Try(ctx context.Context, tripID string, in TripInput) (*TryView, error) {
	out := &TryView{Warnings: []string{}, Trucks: []TruckFit{}}
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	if out.Trucks, err = s.suit(ctx, w, tripID, in); err != nil {
		return nil, err
	}
	if in.TruckID == "" || len(in.OrderIDs) == 0 {
		return out, nil
	}
	p, err := s.lay(ctx, tripID, in)
	if e := kernel.AsError(err); e != nil {
		out.Refusal = e.Message
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	v := s.tripView(w, p.Journey, nil)
	out.Trip, out.Warnings = &v, append(out.Warnings, p.warnings...)
	out.Fuel, out.Guess = s.guess(p.Journey)
	out.Profit = v.Result.Profit - out.Guess
	return out, nil
}

// suit looks for trucks that can take the goods in time: the least empty road first, then the fullest.
func (s *Service) suit(ctx context.Context, w *world, except string, in TripInput) ([]TruckFit, error) {
	out := []TruckFit{}
	kg, m3, from, by := 0.0, 0.0, "", ""
	for _, id := range in.OrderIDs {
		o, err := s.order(ctx, id)
		if err != nil {
			return nil, err
		}
		kg, m3 = kg+o.Weight, m3+o.Volume
		if from == "" || o.PickupAt < by {
			from, by = o.FromID, o.PickupAt
		}
	}
	if from == "" {
		return out, nil
	}
	open, err := s.Store.OpenTrips(ctx)
	if err != nil {
		return nil, err
	}
	journeys, _, err := s.journeys(ctx, open)
	if err != nil {
		return nil, err
	}
	latest := kernel.Stamp(time.Unix(0, 0))
	if t, err := time.Parse(time.RFC3339, by); err == nil {
		if t.Before(s.time()) {
			t = s.time()
		}
		latest = kernel.Stamp(t.Add(2 * time.Hour))
	}
	for i := range w.fleet {
		t := &w.fleet[i]
		if t.Roadworthy(s.today()) != nil || kg > t.Payload || t.Volume > 0 && m3 > t.Volume {
			continue
		}
		at, free := standsAt(t, journeys, "", except)
		away, _ := domain.Road(at, from)
		ready, err := time.Parse(time.RFC3339, free)
		if err != nil || ready.Before(s.time()) {
			ready = s.time()
		}
		if there := ready.Add(time.Duration(away / s.pace().Speed * float64(time.Hour))); from != "" && kernel.Stamp(there) > latest { // it would come too late to load
			continue
		}
		fit := TruckFit{TruckID: t.ID, FreeAt: free, Fill: kg / t.Payload}
		if t.Volume > 0 {
			fit.Fill = max(fit.Fill, m3/t.Volume)
		}
		fit.Empty = away
		out = append(out, fit)
	}
	score := func(f TruckFit) float64 {
		cost := f.Empty + (1-f.Fill)*120
		if w.trucks[f.TruckID].Hired() { // the own trucks go first
			cost += 80
		}
		return cost
	}
	slices.SortStableFunc(out, func(a, b TruckFit) int { return cmp.Compare(score(a), score(b)) })
	return out, nil
}

// ---------- lists ----------

type OrderList struct {
	Rows []OrderView `json:"rows"`
}

func (s *Service) OrderList(ctx context.Context, customerID string) (*OrderList, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	var list []domain.Order
	if customerID != "" {
		list, err = s.Store.OrdersOf(ctx, customerID)
	} else {
		list, err = s.Store.OrdersSince(ctx, kernel.Stamp(s.time().AddDate(0, 0, -62)))
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.named(ctx, w, list)
	return &OrderList{rows}, err
}

// named adds to orders which truck has them and when they will be there.
func (s *Service) named(ctx context.Context, w *world, list []domain.Order) ([]OrderView, error) {
	trips, seen := []domain.Trip{}, map[string]bool{}
	for _, o := range list {
		if o.TripID != "" && !seen[o.TripID] {
			seen[o.TripID] = true
			t, err := s.Store.Trip(ctx, o.TripID)
			if err != nil {
				return nil, err
			}
			if t != nil {
				trips = append(trips, *t)
			}
		}
	}
	journeys, _, err := s.journeys(ctx, trips)
	if err != nil {
		return nil, err
	}
	on, now, pace := map[string]*domain.Journey{}, s.time(), s.pace()
	for _, j := range journeys {
		on[j.ID] = j
	}
	rows := []OrderView{}
	for _, o := range list {
		j, eta := on[o.TripID], ""
		if j != nil && o.Status != domain.Delivered {
			for i, x := range j.Stops {
				if x.OrderID == o.ID && x.Kind == domain.Drop {
					eta = j.Expect(pace, now)[i]
				}
			}
		}
		rows = append(rows, s.orderView(w, o, j, eta))
	}
	return rows, nil
}

type TripList struct {
	Rows []TripView `json:"rows"`
}

// TripList reads the trips of a month, or the finished ones that still have to be settled.
func (s *Service) TripList(ctx context.Context, month string, unsettled bool) (*TripList, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	var trips []domain.Trip
	if unsettled {
		trips, err = s.Store.Unsettled(ctx)
	} else {
		from, to := s.month(month)
		trips, err = s.Store.Trips(ctx, from, to)
	}
	if err != nil {
		return nil, err
	}
	rows, _, err := s.tripViews(ctx, w, trips)
	slices.Reverse(rows)
	return &TripList{rows}, err
}

func (s *Service) month(month string) (from, to string) {
	first := kernel.DayOr(month + "-01")
	if first == "" {
		first = s.today()[:7] + "-01"
	}
	return s.clock().Start(first), s.clock().End(kernel.AddDays(kernel.AddMonths(first[:7], 1)+"-01", -1))
}

type PapersView struct {
	Rows []OrderView `json:"rows"`
	Days float64     `json:"days"`
}

func (s *Service) Papers(ctx context.Context) (*PapersView, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.Store.Paperless(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.named(ctx, w, list)
	return &PapersView{rows, s.fleet().PaperDays}, err
}

// ---------- the files ----------

type TruckView struct {
	domain.Truck
	Driver  string         `json:"driver"`
	Trip    string         `json:"trip"` // the number of the trip it is on
	TripID  string         `json:"trip_id"`
	Fill    float64        `json:"fill"`
	Papers  []domain.Paper `json:"papers"`
	Service *int64         `json:"service"` // km left
	KM      float64        `json:"km"`      // this month
	Trips   int            `json:"trips"`
	Used    float64        `json:"used"` // litres for 100 km, from what was filled up in the last two months
}
type TruckList struct {
	Rows  []TruckView   `json:"rows"`
	Costs []domain.Cost `json:"costs"` // between trips, the last three months
}

// thirst is what each truck really drinks, from trips on which it was filled up.
func thirst(journeys []*domain.Journey, costs map[string][]domain.Cost) map[string]float64 {
	litres, km := map[string]float64{}, map[string]float64{}
	for _, j := range journeys {
		n := 0.0
		for _, c := range costs[j.ID] {
			n += c.Litres
		}
		if n > 0 && j.Status == domain.Done {
			litres[j.TruckID] += n
			km[j.TruckID] += float64(j.KMTo - j.KMFrom)
		}
	}
	out := map[string]float64{}
	for id, n := range litres {
		if km[id] > 0 {
			out[id] = math.Round(n/km[id]*1000) / 10
		}
	}
	return out
}

func (s *Service) TruckList(ctx context.Context) (*TruckList, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	from, to := s.month("")
	trips, err := s.Store.Trips(ctx, kernel.Stamp(s.time().AddDate(0, 0, -62)), "9999")
	if err != nil {
		return nil, err
	}
	journeys, spent, err := s.journeys(ctx, trips)
	if err != nil {
		return nil, err
	}
	used := thirst(journeys, spent)
	out := &TruckList{Rows: []TruckView{}}
	for i := range w.fleet {
		t := w.fleet[i]
		v := TruckView{Truck: t, Papers: t.Papers(s.today()), Used: used[t.ID]}
		if d := w.drivers[t.DriverID]; d != nil {
			v.Driver = d.Name
		}
		if left, ok := t.ServiceLeft(); ok {
			v.Service = &left
		}
		for _, j := range journeys {
			if j.TruckID != t.ID {
				continue
			}
			if j.Status == domain.Done && *j.EndedAt >= from && *j.EndedAt <= to {
				v.Trips++
				v.KM += j.KM
			}
			if j.Status == domain.Running {
				view := s.tripView(w, j, nil)
				v.Trip, v.TripID, v.Fill, v.Driver = j.Number, j.ID, view.Fill, view.Driver
			}
		}
		out.Rows = append(out.Rows, v)
	}
	out.Costs, err = s.Store.TruckCosts(ctx, kernel.Stamp(s.time().AddDate(0, -3, 0)), "9999")
	return out, err
}

type DriverView struct {
	domain.Driver
	Papers    []domain.Paper `json:"papers"`
	Account   string         `json:"account"`
	Trip      string         `json:"trip"`
	TripID    string         `json:"trip_id"`
	Plate     string         `json:"plate"`
	Trips     int            `json:"trips"` // this month
	KM        float64        `json:"km"`
	Pay       int64          `json:"driver_pay"`
	OnTime    int            `json:"on_time"`
	Delivered int            `json:"delivered"`
	Due       int64          `json:"due"`       // to be settled
	Unsettled int            `json:"unsettled"` // trips
}
type DriverList struct {
	Rows     []DriverView `json:"rows"`
	Accounts []Account    `json:"accounts"`
	Open     []TripView   `json:"open"` // to be settled
}

func (s *Service) DriverList(ctx context.Context) (*DriverList, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	accounts, err := s.People.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	unsettled, err := s.Store.Unsettled(ctx)
	if err != nil {
		return nil, err
	}
	from, to := s.month("")
	trips, err := s.Store.Trips(ctx, from, "9999")
	if err != nil {
		return nil, err
	}
	month, _, err := s.tripViews(ctx, w, trips)
	if err != nil {
		return nil, err
	}
	out := &DriverList{Rows: []DriverView{}, Accounts: slices.DeleteFunc(accounts, func(a Account) bool { return !a.Active })}
	if out.Open, _, err = s.tripViews(ctx, w, slices.DeleteFunc(unsettled, func(t domain.Trip) bool { return t.DriverID == "" })); err != nil {
		return nil, err
	}
	for _, d := range w.people {
		v := DriverView{Driver: d, Papers: d.Papers(s.today())}
		if a := find(accounts, d.UserID, func(a *Account) string { return a.ID }); a != nil {
			v.Account = a.Name
		}
		for _, t := range month {
			if t.DriverID != d.ID && t.SecondID != d.ID {
				continue
			}
			if t.Status == domain.Running {
				v.Trip, v.TripID, v.Plate = t.Number, t.ID, t.Plate
			}
			if t.Status != domain.Done || *t.EndedAt > to {
				continue
			}
			v.Trips++
			v.KM += t.KM
			if t.DriverID == d.ID {
				v.Pay += t.Pay
			}
			for _, o := range t.Orders {
				v.Delivered++
				if o.Late == 0 {
					v.OnTime++
				}
			}
		}
		for _, t := range out.Open {
			if t.DriverID == d.ID {
				v.Unsettled++
				v.Due += t.Balance.Due
			}
		}
		out.Rows = append(out.Rows, v)
	}
	return out, nil
}

type RateView struct {
	domain.Rate
	Customer string  `json:"customer"`
	KM       float64 `json:"km"`
}
type RateList struct {
	Rows []RateView `json:"rows"`
}

func (s *Service) RateList(ctx context.Context) (*RateList, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	rates, err := s.Store.Rates(ctx)
	out := &RateList{[]RateView{}}
	for _, r := range rates {
		length, _ := domain.Road(r.FromID, r.ToID)
		out.Rows = append(out.Rows, RateView{r, w.customer(r.CustomerID), length})
	}
	return out, err
}

// ---------- money ----------

// CustomerView is a customer with what they owe.
type CustomerView struct {
	domain.Customer
	Debt        int64  `json:"debt"`
	Overdue     int64  `json:"overdue"`
	OverdueDays int    `json:"overdue_days"`
	Unbilled    int64  `json:"unbilled"` // delivered, not asked for yet
	Ready       int    `json:"ready"`    // orders that can be billed
	Papers      int    `json:"papers"`   // orders that wait for their papers first
	Old         int64  `json:"old"`      // still owed from before this program
	Orders      int    `json:"orders"`   // of the last two months
	LastDay     string `json:"last_day"`
}

func (s *Service) accounts(ctx context.Context, w *world) ([]CustomerView, error) {
	book, err := s.book(ctx)
	if err != nil {
		return nil, err
	}
	unbilled, err := s.Store.Unbilled(ctx)
	if err != nil {
		return nil, err
	}
	recent, err := s.Store.OrdersSince(ctx, kernel.Stamp(s.time().AddDate(0, 0, -62)))
	if err != nil {
		return nil, err
	}
	out, today := make([]CustomerView, len(w.clients)), s.today()
	for i, c := range w.clients {
		v := CustomerView{Customer: c, Old: c.Opening - book.old[c.ID]}
		v.Debt = v.Old
		for _, b := range book.bills {
			if b.CustomerID != c.ID {
				continue
			}
			left := b.Total - book.paid[b.ID]
			v.Debt += left
			if left > 0 && b.DueDay < today {
				v.Overdue += left
				v.OverdueDays = max(v.OverdueDays, kernel.DaysBetween(b.DueDay, today))
			}
		}
		for _, o := range unbilled {
			if o.CustomerID == c.ID {
				v.Unbilled += o.Worth()
				if o.WantsPapers() {
					v.Papers++
				} else {
					v.Ready++
				}
			}
		}
		for _, o := range recent {
			if o.CustomerID == c.ID && o.Status != domain.Cancelled {
				v.Orders++
				v.LastDay = max(v.LastDay, s.clock().Day(o.CreatedAt))
			}
		}
		out[i] = v
	}
	return out, nil
}

type CustomerList struct {
	Rows []CustomerView `json:"rows"`
}

func (s *Service) CustomerList(ctx context.Context) (*CustomerList, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.accounts(ctx, w)
	return &CustomerList{rows}, err
}

type BillView struct {
	domain.Bill
	Customer string `json:"customer"`
	Paid     int64  `json:"paid"`
	Left     int64  `json:"left"`
	Overdue  int    `json:"overdue"` // days
}
type ReceiptView struct {
	domain.Receipt
	Customer string `json:"customer"`
	Bill     string `json:"bill"`
}
type BillingView struct {
	Customers []CustomerView `json:"customers"`
	Unbilled  []OrderView    `json:"unbilled"`
	Bills     []BillView     `json:"bills"`
	Receipts  []ReceiptView  `json:"receipts"`
	Got       int64          `json:"got"` // this month
}

func (s *Service) billView(w *world, b domain.Bill, paid int64) BillView {
	v := BillView{Bill: b, Customer: w.customer(b.CustomerID), Paid: paid, Left: b.Total - paid}
	if v.Left > 0 && b.DueDay < s.today() {
		v.Overdue = kernel.DaysBetween(b.DueDay, s.today())
	}
	return v
}

func (s *Service) Billing(ctx context.Context) (*BillingView, error) {
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	out := &BillingView{Bills: []BillView{}, Receipts: []ReceiptView{}}
	if out.Customers, err = s.accounts(ctx, w); err != nil {
		return nil, err
	}
	unbilled, err := s.Store.Unbilled(ctx)
	if err != nil {
		return nil, err
	}
	if out.Unbilled, err = s.named(ctx, w, unbilled); err != nil {
		return nil, err
	}
	book, err := s.book(ctx)
	if err != nil {
		return nil, err
	}
	numbers := map[string]string{}
	for _, b := range book.bills {
		out.Bills = append(out.Bills, s.billView(w, b, book.paid[b.ID]))
		numbers[b.ID] = b.Number
	}
	month := s.today()[:7]
	for _, r := range book.receipts {
		out.Receipts = append(out.Receipts, ReceiptView{r, w.customer(r.CustomerID), numbers[r.BillID]})
		if strings.HasPrefix(s.clock().Day(r.At), month) {
			out.Got += r.Amount
		}
	}
	return out, nil
}

type BillDetail struct {
	BillView
	Client   domain.Customer `json:"client"`
	Lines    []OrderView     `json:"lines"`
	Receipts []ReceiptView   `json:"receipts"`
}

func (s *Service) BillDetail(ctx context.Context, id string) (*BillDetail, error) {
	b, err := s.bill(ctx, id)
	if err != nil {
		return nil, err
	}
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	book, err := s.book(ctx)
	if err != nil {
		return nil, err
	}
	orders, err := s.Store.OrdersIn(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &BillDetail{BillView: s.billView(w, *b, book.paid[id]), Receipts: []ReceiptView{}}
	if c := w.customers[b.CustomerID]; c != nil {
		out.Client = *c
	}
	if out.Lines, err = s.named(ctx, w, orders); err != nil {
		return nil, err
	}
	for _, r := range book.receipts {
		if r.BillID == id {
			out.Receipts = append(out.Receipts, ReceiptView{r, out.Customer, b.Number})
		}
	}
	return out, nil
}

// ---------- the report ----------

type Share struct {
	ID      string  `json:"id"`
	Label   string  `json:"label"`
	Kind    string  `json:"kind"`
	Trips   int     `json:"trips"`
	Orders  int     `json:"orders"`
	KM      float64 `json:"km"`
	Empty   float64 `json:"empty"`
	Fill    float64 `json:"fill"` // how full the truck was, on the average
	Freight int64   `json:"freight"`
	Costs   int64   `json:"costs"`
	Profit  int64   `json:"profit"`
	Fuel    float64 `json:"fuel"` // litres for 100 km, set
	Used    float64 `json:"used"` // and real
	OnTime  int     `json:"on_time"`
	fills   float64
}
type DayFreight struct {
	Day     string `json:"day"`
	Freight int64  `json:"freight"`
	Profit  int64  `json:"profit"`
}
type ReportView struct {
	Month     string           `json:"month"`
	Total     Share            `json:"total"`
	Before    Share            `json:"before"` // the month before, up to the same day if this month is not over
	ByKind    map[string]int64 `json:"by_kind"`
	Days      []DayFreight     `json:"days"`
	Trucks    []Share          `json:"trucks"`
	Customers []Share          `json:"customers"`
	Roads     []Share          `json:"roads"`
}

func (s *Service) Report(ctx context.Context, month string) (*ReportView, error) {
	from, to := s.month(month)
	out := &ReportView{Month: s.clock().Day(from)[:7], ByKind: map[string]int64{}, Days: []DayFreight{}}
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	trips, err := s.finished(ctx, from, to)
	if err != nil {
		return nil, err
	}
	journeys, costs, err := s.journeys(ctx, trips)
	if err != nil {
		return nil, err
	}
	between, err := s.Store.TruckCosts(ctx, from, to)
	if err != nil {
		return nil, err
	}
	trucks, customers, roads, days := map[string]*Share{}, map[string]*Share{}, map[string]*Share{}, map[string]*DayFreight{}
	get := func(m map[string]*Share, id, label string) *Share {
		if m[id] == nil {
			m[id] = &Share{ID: id, Label: label}
		}
		return m[id]
	}
	last := min(s.clock().Day(to), s.today())
	for d := s.clock().Day(from); d <= last; d = kernel.AddDays(d, 1) {
		days[d] = &DayFreight{Day: d}
	}
	used := thirst(journeys, costs)
	for _, j := range journeys {
		r := j.Result(costs[j.ID])
		all := r.Spent + r.Pay + r.Hire
		t := get(trucks, j.TruckID, j.Truck.Plate)
		t.Kind, t.Fuel, t.Used = string(j.Truck.Kind), j.Truck.Fuel, used[j.TruckID]
		kg, m3 := j.Heaviest()
		fill := kg / max(1, j.Truck.Payload)
		if j.Truck.Volume > 0 {
			fill = max(fill, m3/j.Truck.Volume)
		}
		for _, x := range []*Share{t, &out.Total} {
			x.Trips++
			x.KM, x.Empty, x.fills = x.KM+j.KM, x.Empty+j.EmptyKM, x.fills+fill
			x.Freight, x.Costs, x.Profit = x.Freight+r.Freight, x.Costs+all, x.Profit+r.Profit
		}
		if d := days[s.clock().Day(*j.EndedAt)]; d != nil {
			d.Freight, d.Profit = d.Freight+r.Freight, d.Profit+r.Profit
		}
		for _, c := range costs[j.ID] {
			out.ByKind[string(c.Kind)] += c.Amount
		}
		out.ByKind["pay"] += r.Pay
		out.ByKind["hire"] += r.Hire
		weights := 0.0
		for _, o := range j.Orders {
			weights += o.Weight
		}
		for _, o := range j.Orders { // what the trip cost is shared out by weight
			part := kernel.Round(float64(all) * o.Weight / max(1, weights))
			for _, x := range []*Share{get(customers, o.CustomerID, w.customer(o.CustomerID)), get(roads, o.FromID+"-"+o.ToID, roadOf(o))} {
				x.Orders++
				x.Freight, x.Costs, x.Profit = x.Freight+o.Worth(), x.Costs+part, x.Profit+o.Worth()-part
				if s.behind(o.DeliverBy, *o.DeliveredAt) == 0 {
					x.OnTime++
				}
			}
			out.Total.Orders++
			t.Orders++
			if s.behind(o.DeliverBy, *o.DeliveredAt) == 0 {
				out.Total.OnTime++
				t.OnTime++
			}
		}
	}
	for _, c := range between {
		if t := w.trucks[c.TruckID]; t != nil {
			x := get(trucks, t.ID, t.Plate)
			x.Kind, x.Fuel = string(t.Kind), t.Fuel
			x.Costs, x.Profit = x.Costs+c.Amount, x.Profit-c.Amount
		}
		out.Total.Costs += c.Amount
		out.Total.Profit -= c.Amount
		out.ByKind[string(c.Kind)] += c.Amount
		if d := days[s.clock().Day(c.At)]; d != nil {
			d.Profit -= c.Amount
		}
	}
	list := func(m map[string]*Share) []Share {
		rows := []Share{}
		for _, x := range m {
			if x.Trips > 0 {
				x.Fill = x.fills / float64(x.Trips)
			}
			rows = append(rows, *x)
		}
		slices.SortFunc(rows, func(a, b Share) int {
			return cmp.Or(cmp.Compare(b.Freight, a.Freight), strings.Compare(a.Label, b.Label))
		})
		return rows
	}
	if out.Total.Trips > 0 {
		out.Total.Fill = out.Total.fills / float64(out.Total.Trips)
	}
	out.Trucks, out.Customers, out.Roads = list(trucks), list(customers), list(roads)
	for _, d := range days {
		out.Days = append(out.Days, *d)
	}
	slices.SortFunc(out.Days, func(a, b DayFreight) int { return strings.Compare(a.Day, b.Day) })
	return out, s.before(ctx, out)
}

// before adds the month before, as far as this one has come.
func (s *Service) before(ctx context.Context, r *ReportView) error {
	from, to := s.month(kernel.AddMonths(r.Month, -1))
	if r.Month == s.today()[:7] {
		to = min(to, s.clock().End(kernel.AddDays(s.clock().Day(from), kernel.DaysBetween(r.Month+"-01", s.today()))))
	}
	trips, err := s.finished(ctx, from, to)
	if err != nil {
		return err
	}
	journeys, costs, err := s.journeys(ctx, trips)
	if err != nil {
		return err
	}
	for _, j := range journeys {
		x := j.Result(costs[j.ID])
		r.Before.Trips++
		r.Before.KM, r.Before.Empty = r.Before.KM+j.KM, r.Before.Empty+j.EmptyKM
		r.Before.Freight, r.Before.Profit = r.Before.Freight+x.Freight, r.Before.Profit+x.Profit
	}
	between, err := s.Store.TruckCosts(ctx, from, to)
	for _, c := range between {
		r.Before.Profit -= c.Amount
	}
	return err
}

func (s *Service) finished(ctx context.Context, from, to string) ([]domain.Trip, error) {
	trips, err := s.Store.Trips(ctx, from, to)
	return slices.DeleteFunc(trips, func(t domain.Trip) bool {
		return t.Status != domain.Done || *t.EndedAt < from || *t.EndedAt > to
	}), err
}

// ---------- the driver, and the customer ----------

// Load is an order as the driver sees it: no prices.
type Load struct {
	ID       string             `json:"id"`
	Number   string             `json:"number"`
	Status   domain.OrderStatus `json:"status"`
	Customer string             `json:"customer"`
	Goods    string             `json:"goods"`
	Packages string             `json:"packages"`
	Weight   float64            `json:"weight"`
	Volume   float64            `json:"volume"`
	From     domain.End         `json:"from"`
	To       domain.End         `json:"to"`
	PickupAt string             `json:"pickup_at"`
	Deliver  string             `json:"deliver_by"`
	COD      int64              `json:"cod"`
	Papers   bool               `json:"papers"`
	Trouble  string             `json:"trouble"`
	Note     string             `json:"note"`
	Late     int                `json:"late"`
}
type MyTrip struct {
	ID        string            `json:"id"`
	Number    string            `json:"number"`
	Status    domain.TripStatus `json:"status"`
	Plate     string            `json:"plate"`
	Kind      string            `json:"kind"`
	Payload   float64           `json:"payload"`
	Fill      float64           `json:"fill"`
	StartAt   string            `json:"start_at"`
	EndedAt   *string           `json:"ended_at"`
	FromID    string            `json:"from_id"`
	KM        float64           `json:"km"`
	Along     float64           `json:"along"`
	At        int               `json:"at"`
	ETA       string            `json:"eta"`
	Odometer  int64             `json:"odometer"`
	Second    string            `json:"second"`
	Note      string            `json:"note"`
	SeenAt    string            `json:"seen_at"`
	Stops     []StopView        `json:"stops"`
	Loads     []Load            `json:"loads"`
	Costs     []domain.Cost     `json:"costs"`
	Balance   *domain.Balance   `json:"balance"`
	MyPay     int64             `json:"my_pay"`
	SettledAt *string           `json:"settled_at"`
}
type MineView struct {
	Now   string        `json:"now"`
	Me    domain.Driver `json:"me"` // without an id when the account belongs to no driver
	Trips []MyTrip      `json:"trips"`
	Pay   int64         `json:"my_pay"` // this month
	KM    float64       `json:"km"`
	Done  int           `json:"done"`
}

func (s *Service) Mine(ctx context.Context) (*MineView, error) {
	out := &MineView{Now: s.now(), Trips: []MyTrip{}}
	me, err := s.me(ctx, s.Asker(ctx))
	if me == nil || err != nil {
		return out, err
	}
	out.Me = *me
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	from, _ := s.month("")
	trips, err := s.Store.TripsBy(ctx, me.ID, min(from, kernel.Stamp(s.time().AddDate(0, 0, -14))))
	if err != nil {
		return nil, err
	}
	views, journeys, err := s.tripViews(ctx, w, trips)
	if err != nil {
		return nil, err
	}
	for i, v := range views {
		t := MyTrip{ID: v.ID, Number: v.Number, Status: v.Status, Plate: v.Plate, Kind: v.Kind, Payload: v.Payload, Fill: v.Fill, StartAt: v.StartAt, EndedAt: v.EndedAt, FromID: v.FromID, KM: v.KM, Along: v.Along, At: v.At, ETA: v.ETA,
			Odometer: journeys[i].Truck.Odometer, Second: v.Second, Note: v.Note, SeenAt: v.SeenAt, Stops: v.Stops, Loads: []Load{}, Costs: v.Costs, Balance: v.Balance, SettledAt: v.SettledAt}
		if v.SecondID == me.ID {
			t.Second = v.Driver
		} else {
			t.MyPay = v.Pay
		}
		for _, o := range v.Orders {
			t.Loads = append(t.Loads, Load{o.ID, o.Number, o.Status, o.Customer, o.Goods, o.Packages, o.Weight, o.Volume, o.From(), o.To(), o.PickupAt, o.DeliverBy, o.COD, o.Papers, o.Trouble, o.Note, o.Late})
		}
		if v.Status == domain.Done && *v.EndedAt >= from {
			out.Pay, out.KM, out.Done = out.Pay+t.MyPay, out.KM+v.KM, out.Done+1
		}
		out.Trips = append(out.Trips, t)
	}
	return out, nil
}

// TrackView is what a customer sees behind the link of an order. No prices, and nothing of other customers.
type TrackView struct {
	Company   string             `json:"company"`
	Phone     string             `json:"phone"`
	Number    string             `json:"number"`
	Status    domain.OrderStatus `json:"status"`
	Goods     string             `json:"goods"`
	Packages  string             `json:"packages"`
	Weight    float64            `json:"weight"`
	FromID    string             `json:"from_id"`
	ToID      string             `json:"to_id"`
	PickupAt  string             `json:"pickup_at"`
	DeliverBy string             `json:"deliver_by"`
	CreatedAt string             `json:"created_at"`
	PlannedAt string             `json:"planned_at"`
	LoadedAt  *string            `json:"loaded_at"`
	Delivered *string            `json:"delivered_at"`
	Receiver  string             `json:"receiver"`
	ETA       string             `json:"eta"`
	Plate     string             `json:"plate"`
	Kind      string             `json:"kind"`
	Driver    string             `json:"driver"`
	Call      string             `json:"call"` // the driver's phone, while the goods are on the way
	Lat       float64            `json:"lat"`
	Lng       float64            `json:"lng"`
	Along     float64            `json:"along"` // of the way between the two ends
	Road      []string           `json:"road"`
}

func (s *Service) Track(ctx context.Context, code string) (*TrackView, error) {
	if !s.fleet().Track {
		return nil, kernel.NotFound("đơn hàng")
	}
	o, err := s.Store.OrderByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, kernel.NotFound("đơn hàng")
	}
	cfg := s.Config.Get()
	out := &TrackView{Company: cmp.Or(cfg.Company.Name, cfg.Brand.Name), Phone: cfg.Company.Phone, Number: o.Number, Status: o.Status, Goods: o.Goods, Packages: o.Packages, Weight: o.Weight, FromID: o.FromID, ToID: o.ToID,
		PickupAt: o.PickupAt, DeliverBy: o.DeliverBy, CreatedAt: o.CreatedAt, LoadedAt: o.LoadedAt, Delivered: o.DeliveredAt, Receiver: o.Receiver}
	_, out.Road = domain.Road(o.FromID, o.ToID)
	if o.TripID == "" {
		return out, nil
	}
	t, err := s.Store.Trip(ctx, o.TripID)
	if err != nil || t == nil {
		return out, err
	}
	w, err := s.world(ctx)
	if err != nil {
		return nil, err
	}
	views, _, err := s.tripViews(ctx, w, []domain.Trip{*t})
	if err != nil {
		return nil, err
	}
	v := &views[0]
	mine := find(v.Orders, o.ID, func(o *OrderView) string { return o.ID })
	if mine == nil {
		return out, nil
	}
	events, err := s.Store.Events(ctx, "", o.ID)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		if e.Kind == "planned" {
			out.PlannedAt = e.At
			break
		}
	}
	out.ETA, out.Plate, out.Kind, out.Driver = mine.ETA, v.Plate, v.Kind, v.Driver
	switch o.Status {
	case domain.Delivered:
		out.Along = 1
	case domain.Moving:
		out.Lat, out.Lng, out.Call = v.Lat, v.Lng, v.DriverPhone
		a, b := 0.0, 1.0 // of the whole trip
		for _, x := range v.Stops {
			if x.OrderID == o.ID && x.Kind == domain.Pick {
				a = x.Along
			} else if x.OrderID == o.ID {
				b = x.Along
			}
		}
		if b > a {
			out.Along = min(.98, max(.02, (v.Along-a)/(b-a)))
		}
	}
	return out, nil
}
