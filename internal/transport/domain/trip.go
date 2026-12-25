package domain

import (
	"cmp"
	"slices"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
)

type TripStatus string

const (
	Ready   TripStatus = "ready" // planned, still in the yard
	Running TripStatus = "running"
	Done    TripStatus = "done"
	Dropped TripStatus = "cancelled"
)

var TripStatuses = []TripStatus{Ready, Running, Done, Dropped}

// Trip is one run of a truck with the goods of one or more orders (chuyến).
type Trip struct {
	ID        string     `json:"id"`
	Number    string     `json:"number"`
	Status    TripStatus `json:"status"`
	TruckID   string     `json:"truck_id"`
	DriverID  string     `json:"driver_id"`
	SecondID  string     `json:"second_id"`  // takes turns at the wheel, so nobody has to sleep on the way
	DriverTxt string     `json:"driver_txt"` // the driver of a partner, who has no file here
	FromID    string     `json:"from_id"`    // where the truck stands before the trip
	StartAt   string     `json:"start_at"`
	EndAt     string     `json:"end_at"` // as planned
	StartedAt *string    `json:"started_at"`
	EndedAt   *string    `json:"ended_at"`
	KM        float64    `json:"km"`
	EmptyKM   float64    `json:"empty_km"`
	KMFrom    int64      `json:"km_from"` // on the clock of the truck
	KMTo      int64      `json:"km_to"`
	Advance   int64      `json:"advance"` // cash the driver takes along
	Pay       int64      `json:"pay"`     // for the driver
	Hire      int64      `json:"hire"`    // for the partner whose truck it is
	SettledAt *string    `json:"settled_at"`
	Lat       float64    `json:"lat"` // last position sent from the road
	Lng       float64    `json:"lng"`
	SeenAt    string     `json:"seen_at"`
	Note      string     `json:"note"`
	CreatedAt string     `json:"created_at"`
	Rev       int64      `json:"rev"`
}

// StopKind is what happens at a stop.
type StopKind string

const (
	Pick StopKind = "pick"
	Drop StopKind = "drop"
)

var StopKinds = []StopKind{Pick, Drop}

// Stop is one thing to do on the way: fetch or hand over the goods of one order.
type Stop struct {
	ID        string   `json:"id"`
	TripID    string   `json:"trip_id"`
	Seq       int      `json:"seq"`
	OrderID   string   `json:"order_id"`
	Kind      StopKind `json:"kind"`
	PlaceID   string   `json:"place_id"`
	Address   string   `json:"address"`
	KM        float64  `json:"km"` // from the stop before
	PlannedAt string   `json:"planned_at"`
	ArrivedAt *string  `json:"arrived_at"`
	DoneAt    *string  `json:"done_at"`
}

// CostKind is what money on the road goes to.
type CostKind string

var CostKinds = []CostKind{"fuel", "toll", "load", "park", "repair", "fine", "food", "other"}

// Cost is money spent on a trip, or on a truck between trips.
type Cost struct {
	ID       string   `json:"id"`
	TripID   string   `json:"trip_id"`
	TruckID  string   `json:"truck_id"`
	Kind     CostKind `json:"kind"`
	Amount   int64    `json:"amount"`
	Litres   float64  `json:"litres"`
	ByDriver bool     `json:"by_driver"` // out of the driver's cash; otherwise the company paid
	At       string   `json:"at"`
	Note     string   `json:"note"`
	By       string   `json:"by"`
}

// Pace is how fast trips go.
type Pace struct {
	Speed   float64 // km in an hour
	Minutes float64 // at a stop
}

// Journey is a trip with everything its rules look at.
type Journey struct {
	Trip
	Stops  []Stop
	Orders map[string]*Order
	Truck  *Truck
}

// leg is the way between two addresses. The same address costs nothing, another one in the same town a little.
func leg(from, fromAddress, to, toAddress string) float64 {
	if from == to && (fromAddress == toAddress || fromAddress == "") {
		return 0
	}
	km, _ := Road(from, to)
	return km
}

// Arrange lays out the stops of orders: always on to the nearest thing that can be done, goods first on, then off. A
// truck that is full delivers before it fetches more.
func Arrange(from string, payload float64, orders []*Order) []Stop {
	out, at, address, load := []Stop{}, from, "", 0.0
	left, aboard := slices.Clone(orders), []*Order{}
	for len(left)+len(aboard) > 0 {
		var best *Order
		kind, near := Pick, 1e9
		look := func(list []*Order, as StopKind, place func(*Order) End) {
			for _, o := range list {
				if as == Pick && load > 0 && payload > 0 && load+o.Weight > payload {
					continue
				}
				end := place(o)
				if km := leg(at, address, end.PlaceID, end.Address); km < near {
					best, kind, near = o, as, km
				}
			}
		}
		look(left, Pick, (*Order).From)
		look(aboard, Drop, (*Order).To)
		end := best.From()
		if kind == Drop {
			end = best.To()
			aboard = slices.DeleteFunc(aboard, func(o *Order) bool { return o == best })
			load -= best.Weight
		} else {
			left = slices.DeleteFunc(left, func(o *Order) bool { return o == best })
			aboard = append(aboard, best)
			load += best.Weight
		}
		out = append(out, Stop{ID: kernel.NewID(), OrderID: best.ID, Kind: kind, PlaceID: end.PlaceID, Address: end.Address})
		at, address = end.PlaceID, end.Address
	}
	return out
}

// Reorder puts the stops in the order of the ids. Goods have to be fetched before they are handed over.
func (j *Journey) Reorder(ids []string) error {
	if len(ids) != len(j.Stops) {
		return kernel.Refuse(kernel.KindConflict, "Lộ trình vừa thay đổi. Tải lại rồi thử lại.")
	}
	out, fetched := []Stop{}, map[string]bool{}
	for _, id := range ids {
		i := slices.IndexFunc(j.Stops, func(s Stop) bool { return s.ID == id })
		if i < 0 || slices.ContainsFunc(out, func(s Stop) bool { return s.ID == id }) {
			return kernel.Refuse(kernel.KindConflict, "Lộ trình vừa thay đổi. Tải lại rồi thử lại.")
		}
		s := j.Stops[i]
		if s.Kind == Drop && !fetched[s.OrderID] {
			return kernel.Invalid("Đơn %s phải lấy hàng trước khi giao.", j.Orders[s.OrderID].Number)
		}
		fetched[s.OrderID] = true
		out = append(out, s)
	}
	open := false
	for _, s := range out {
		if s.DoneAt == nil {
			open = true
		} else if open {
			return kernel.Invalid("Điểm đã xong phải nằm trước điểm chưa tới.")
		}
	}
	j.Stops = out
	return nil
}

// wheel keeps count of the time at the wheel. The law asks for a quarter of an hour after four hours, and nobody drives
// more than ten hours a day: a driver alone then sleeps, two take turns.
type wheel struct {
	at             time.Time
	pace           Pace
	two            bool
	running, today time.Duration
}

const (
	longestRun = 4 * time.Hour
	shortBreak = 15 * time.Minute
	longestDay = 10 * time.Hour
	night      = 8 * time.Hour
)

func (w *wheel) drive(km float64) {
	left := time.Duration(km / w.pace.Speed * float64(time.Hour))
	for left > 0 {
		part := min(left, longestRun-w.running)
		if !w.two {
			part = min(part, longestDay-w.today)
		}
		w.at, w.running, w.today, left = w.at.Add(part), w.running+part, w.today+part, left-part
		if left <= 0 {
			break
		}
		if !w.two && w.today >= longestDay {
			w.at, w.running, w.today = w.at.Add(night), 0, 0
		} else if w.running >= longestRun {
			w.at, w.running = w.at.Add(shortBreak), 0
		}
	}
}
func (w *wheel) work() {
	w.at = w.at.Add(time.Duration(w.pace.Minutes * float64(time.Minute)))
	if w.pace.Minutes >= 15 {
		w.running = 0
	}
}

func moment(stamp string) time.Time { t, _ := time.Parse(time.RFC3339, stamp); return t }

// Lay works out when the truck gets where, and the length of the way. Goods are not fetched before their time.
func (j *Journey) Lay(pace Pace) {
	w := &wheel{at: moment(j.StartAt), pace: pace, two: j.SecondID != ""}
	at, address, load := j.FromID, "", 0.0
	j.KM, j.EmptyKM = 0, 0
	for i := range j.Stops {
		s := &j.Stops[i]
		s.Seq, s.TripID = i+1, j.ID
		s.KM = leg(at, address, s.PlaceID, s.Address)
		w.drive(s.KM)
		o := j.Orders[s.OrderID]
		if s.Kind == Pick && o.PickupAt != "" {
			if ready := moment(o.PickupAt); w.at.Before(ready) {
				w.at, w.running = ready, 0
			}
		}
		s.PlannedAt = kernel.Stamp(w.at)
		if s.KM > 0 || i == 0 || j.Stops[i-1].Kind != s.Kind {
			w.work()
		}
		j.KM += s.KM
		if load == 0 {
			j.EmptyKM += s.KM
		}
		if s.Kind == Pick {
			load += max(1, o.Weight)
		} else {
			load -= max(1, o.Weight)
		}
		at, address = s.PlaceID, s.Address
	}
	j.EndAt = kernel.Stamp(w.at)
}

// InTime picks the start that brings the truck to its first goods when they are ready, but not before the truck itself is free.
func (j *Journey) InTime(pace Pace, free string) {
	j.StartAt = free
	if len(j.Stops) > 0 {
		o := j.Orders[j.Stops[0].OrderID]
		j.StartAt = o.PickupAt
		j.Lay(pace)
		way := moment(j.Stops[0].PlannedAt).Sub(moment(o.PickupAt))
		j.StartAt = kernel.Stamp(moment(o.PickupAt).Add(-way).Truncate(5 * time.Minute))
	}
	if j.StartAt < free {
		j.StartAt = kernel.Stamp(moment(free).Add(5*time.Minute - time.Second).Truncate(5 * time.Minute))
	}
}

// Expect works out when the open stops will really be reached, from the last thing that is known of the trip.
func (j *Journey) Expect(pace Pace, now time.Time) []string {
	out := make([]string, len(j.Stops))
	if j.Status != Running {
		start := moment(j.StartAt)
		behind := time.Duration(0)
		if j.Status == Ready && now.After(start) {
			behind = now.Sub(start)
		}
		for i, s := range j.Stops {
			out[i] = kernel.Stamp(moment(s.PlannedAt).Add(behind))
		}
		return out
	}
	last := moment(*j.StartedAt)
	w := &wheel{at: last, pace: pace, two: j.SecondID != ""}
	first := true
	for i, s := range j.Stops {
		if s.DoneAt != nil {
			out[i] = *s.DoneAt
			if t := moment(*s.DoneAt); t.After(w.at) {
				w.at, w.running = t, 0
			}
			continue
		}
		if s.ArrivedAt != nil {
			out[i] = *s.ArrivedAt
			w.at = moment(*s.ArrivedAt)
		} else {
			w.drive(s.KM)
			if first && w.at.Before(now) { // it should be there, but nobody has said so
				w.at = now
			}
			if o := j.Orders[s.OrderID]; s.Kind == Pick && o.PickupAt != "" && w.at.Before(moment(o.PickupAt)) {
				w.at = moment(o.PickupAt)
			}
			out[i] = kernel.Stamp(w.at)
		}
		first = false
		if s.KM > 0 || i == 0 {
			w.work()
			if w.at.Before(now) && s.ArrivedAt != nil {
				w.at = now
			}
		}
	}
	return out
}

// Where is the truck now: which stops it lies between and how far along. Until somebody says it has arrived it stays
// just short of the next stop.
func (j *Journey) Where(pace Pace, now time.Time) (at int, share float64) {
	next := slices.IndexFunc(j.Stops, func(s Stop) bool { return s.DoneAt == nil })
	if next < 0 {
		return len(j.Stops), 0
	}
	s := j.Stops[next]
	if s.ArrivedAt != nil {
		return next, 1
	}
	if j.Status != Running {
		return 0, 0
	}
	since := moment(*j.StartedAt)
	if next > 0 {
		since = moment(*j.Stops[next-1].DoneAt)
	}
	w := &wheel{at: since, pace: pace, two: j.SecondID != ""}
	w.drive(s.KM)
	whole := w.at.Sub(since)
	if whole <= 0 {
		return next, .5
	}
	return next, min(.96, max(0.02, float64(now.Sub(since))/float64(whole)))
}

// Heaviest is the most the truck carries at any moment.
func (j *Journey) Heaviest() (weight, volume float64) {
	kg, m3 := 0.0, 0.0
	for _, s := range j.Stops {
		o := j.Orders[s.OrderID]
		if s.Kind == Pick {
			kg, m3 = kg+o.Weight, m3+o.Volume
		} else {
			kg, m3 = kg-o.Weight, m3-o.Volume
		}
		weight, volume = max(weight, kg), max(volume, m3)
	}
	return weight, volume
}

// Aboard is what lies on the truck now. Before the trip it is what will be loaded.
func (j *Journey) Aboard() (weight, volume float64) {
	if j.Status != Running {
		return j.Heaviest()
	}
	for _, o := range j.Orders {
		if o.Status == Moving {
			weight, volume = weight+o.Weight, volume+o.Volume
		}
	}
	return weight, volume
}

// Fits refuses more weight than the truck is registered for.
func (j *Journey) Fits() error {
	kg, _ := j.Heaviest()
	if j.Truck.Payload > 0 && kg > j.Truck.Payload {
		return kernel.Invalid("Quá tải: hàng nặng %s kg, xe %s chở tối đa %s kg.", kernel.FormatVN(kg), j.Truck.Plate, kernel.FormatVN(j.Truck.Payload))
	}
	return nil
}

func (j *Journey) CanPlan() error {
	switch j.Status {
	case Done:
		return kernel.Invalid("Chuyến đã xong.")
	case Dropped:
		return kernel.Invalid("Chuyến đã hủy.")
	}
	if len(j.Stops) == 0 {
		return kernel.Invalid("Chọn ít nhất một đơn hàng.")
	}
	return nil
}

// Depart lets the truck out of the yard.
func (j *Journey) Depart(at string, odometer int64) error {
	if j.Status != Ready {
		return kernel.Invalid("Chuyến đã xuất phát.")
	}
	if len(j.Stops) == 0 {
		return kernel.Invalid("Chuyến chưa có đơn hàng nào.")
	}
	if j.DriverID == "" && j.DriverTxt == "" {
		return kernel.Invalid("Chọn tài xế trước khi xuất phát.")
	}
	if odometer > 0 && odometer < j.Truck.Odometer {
		return kernel.Invalid("Số km thấp hơn lần trước (%s km).", kernel.FormatVN(float64(j.Truck.Odometer)))
	}
	j.Status, j.StartedAt, j.KMFrom = Running, &at, cmp.Or(odometer, j.Truck.Odometer)
	j.Rev++
	return nil
}

func (j *Journey) stop(id string) (*Stop, error) {
	if j.Status != Running {
		return nil, kernel.Invalid("Chuyến chưa xuất phát hoặc đã xong.")
	}
	i := slices.IndexFunc(j.Stops, func(s Stop) bool { return s.ID == id })
	if i < 0 {
		return nil, kernel.NotFound("điểm dừng")
	}
	if j.Stops[i].DoneAt != nil {
		return nil, kernel.Invalid("Điểm này đã xong.")
	}
	return &j.Stops[i], nil
}

func (j *Journey) Arrive(id, at string) error {
	s, err := j.stop(id)
	if err == nil && s.ArrivedAt == nil {
		s.ArrivedAt = &at
		j.Rev++
	}
	return err
}

// Handing is what the driver writes down at a stop.
type Handing struct {
	Receiver  string
	Collected int64
}

// Complete ends the work at a stop. A stop that is done out of turn moves up behind the last one that was done.
func (j *Journey) Complete(id, at string, h Handing) error {
	s, err := j.stop(id)
	if err != nil {
		return err
	}
	o := j.Orders[s.OrderID]
	if s.Kind == Pick {
		err = o.Load(at)
	} else {
		err = o.HandOver(at, h.Receiver, h.Collected)
	}
	if err != nil {
		return err
	}
	if s.ArrivedAt == nil {
		s.ArrivedAt = &at
	}
	s.DoneAt = &at
	slices.SortStableFunc(j.Stops, func(a, b Stop) int {
		switch {
		case (a.DoneAt == nil) != (b.DoneAt == nil):
			if a.DoneAt != nil {
				return -1
			}
			return 1
		case a.DoneAt != nil:
			return cmp.Compare(*a.DoneAt, *b.DoneAt)
		}
		return 0
	})
	j.Measure()
	j.Rev++
	return nil
}

// Measure works the distances out again after the order of the stops has changed.
func (j *Journey) Measure() {
	at, address := j.FromID, ""
	j.KM = 0
	for i := range j.Stops {
		s := &j.Stops[i]
		s.Seq, s.KM = i+1, leg(at, address, s.PlaceID, s.Address)
		j.KM += s.KM
		at, address = s.PlaceID, s.Address
	}
}

// Leave takes the goods of an order off the trip.
func (j *Journey) Leave(orderID string) error {
	o := j.Orders[orderID]
	if o == nil {
		return kernel.NotFound("đơn trong chuyến")
	}
	if j.Status == Done || j.Status == Dropped {
		return kernel.Invalid("Chuyến đã đóng.")
	}
	if err := o.Release(); err != nil {
		return err
	}
	j.Stops = slices.DeleteFunc(j.Stops, func(s Stop) bool { return s.OrderID == orderID })
	j.Measure()
	j.Rev++
	return nil
}

// Close ends the trip once everything on it has been handed over.
func (j *Journey) Close(at string, odometer int64) error {
	if j.Status != Running {
		return kernel.Invalid("Chuyến không đang chạy.")
	}
	for _, s := range j.Stops {
		if s.DoneAt == nil {
			return kernel.Invalid("Đơn %s chưa giao xong.", j.Orders[s.OrderID].Number)
		}
	}
	if odometer > 0 && odometer < j.KMFrom {
		return kernel.Invalid("Số km thấp hơn lúc xuất phát (%s km).", kernel.FormatVN(float64(j.KMFrom)))
	}
	j.Status, j.EndedAt = Done, &at
	j.KMTo = cmp.Or(odometer, j.KMFrom+kernel.Round(j.KM))
	if n := len(j.Stops); n > 0 { // the next trip starts where this one ended
		j.Truck.PlaceID = j.Stops[n-1].PlaceID
	}
	j.Truck.Odometer = max(j.Truck.Odometer, j.KMTo)
	j.Rev++
	return nil
}

func (j *Journey) Cancel() error {
	if j.Status != Ready {
		return kernel.Invalid("Chuyến đã xuất phát, không hủy được.")
	}
	for _, o := range j.Orders {
		if o.TripID == "" { // has been taken off already
			continue
		}
		if err := o.Release(); err != nil {
			return err
		}
	}
	j.Status = Dropped
	j.Rev++
	return nil
}

// Balance is what is settled with the driver after a trip (quyết toán): the cash taken along and collected on the way,
// less what was spent. Above zero the driver hands money in, below zero the company pays it back.
type Balance struct {
	Advance   int64 `json:"advance"`
	Collected int64 `json:"collected"`
	Spent     int64 `json:"spent"`
	Due       int64 `json:"due"`
}

func (j *Journey) Balance(costs []Cost) Balance {
	b := Balance{Advance: j.Advance}
	for _, o := range j.Orders {
		b.Collected += o.Collected
	}
	for _, c := range costs {
		if c.ByDriver {
			b.Spent += c.Amount
		}
	}
	b.Due = b.Advance + b.Collected - b.Spent
	return b
}

// Result is what a trip brought in and what it cost.
type Result struct {
	Freight int64 `json:"freight"`
	Spent   int64 `json:"trip_costs"`
	Pay     int64 `json:"driver_pay"`
	Hire    int64 `json:"hire_cost"`
	Profit  int64 `json:"profit"`
}

func (j *Journey) Result(costs []Cost) Result {
	r := Result{Pay: j.Pay, Hire: j.Hire}
	for _, o := range j.Orders {
		r.Freight += o.Worth()
	}
	for _, c := range costs {
		r.Spent += c.Amount
	}
	r.Profit = r.Freight - r.Spent - r.Pay - r.Hire
	return r
}
