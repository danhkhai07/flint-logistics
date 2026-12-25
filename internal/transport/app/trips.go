package app

import (
	"cmp"
	"context"
	"math"
	"regexp"
	"slices"
	"strings"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

type TripInput struct {
	TruckID   string     `json:"truck_id"`
	DriverID  string     `json:"driver_id"`
	SecondID  string     `json:"second_id"`
	DriverTxt string     `json:"driver_txt"`
	StartAt   string     `json:"start_at"`
	OrderIDs  []string   `json:"order_ids"`
	Advance   kernel.Num `json:"advance"`
	Pay       kernel.Num `json:"pay"`  // nothing takes the share of the freight that is set
	Hire      kernel.Num `json:"hire"` // for a truck of a partner
	Note      string     `json:"note"`
	Rev       kernel.Num `json:"rev"`
}

// journeys gathers what belongs to some trips.
func (s *Service) journeys(ctx context.Context, trips []domain.Trip) ([]*domain.Journey, map[string][]domain.Cost, error) {
	ids := make([]string, len(trips))
	for i, t := range trips {
		ids[i] = t.ID
	}
	stops, orders, costs, err := s.Store.Aboard(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	trucks, err := s.Store.Trucks(ctx)
	if err != nil {
		return nil, nil, err
	}
	fleet := index(trucks, func(t *domain.Truck) string { return t.ID })
	out, byID, spent := make([]*domain.Journey, len(trips)), map[string]*domain.Journey{}, map[string][]domain.Cost{}
	for i, t := range trips {
		out[i] = &domain.Journey{Trip: t, Stops: []domain.Stop{}, Orders: map[string]*domain.Order{}, Truck: fleet[t.TruckID]}
		byID[t.ID] = out[i]
	}
	for _, x := range stops {
		byID[x.TripID].Stops = append(byID[x.TripID].Stops, x)
	}
	for i := range orders {
		byID[orders[i].TripID].Orders[orders[i].ID] = &orders[i]
	}
	for _, c := range costs {
		spent[c.TripID] = append(spent[c.TripID], c)
	}
	return out, spent, nil
}

// journey reads one trip. Drivers only get at their own.
func (s *Service) journey(ctx context.Context, id string) (*domain.Journey, []domain.Cost, error) {
	t, err := s.Store.Trip(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if t == nil {
		return nil, nil, kernel.NotFound("chuyến")
	}
	if v := s.Asker(ctx); !v.All {
		me, err := s.me(ctx, v)
		if err != nil {
			return nil, nil, err
		}
		if me == nil || t.DriverID != me.ID && t.SecondID != me.ID {
			return nil, nil, kernel.Refuse(kernel.KindForbidden, "Chuyến này không phải của bạn.")
		}
	}
	list, costs, err := s.journeys(ctx, []domain.Trip{*t})
	if err != nil {
		return nil, nil, err
	}
	return list[0], costs[id], nil
}

// me finds the driver behind an account.
func (s *Service) me(ctx context.Context, v Viewer) (*domain.Driver, error) {
	if v.ID == "" {
		return nil, nil
	}
	drivers, err := s.Store.Drivers(ctx)
	return find(drivers, v.ID, func(d *domain.Driver) string { return d.UserID }), err
}

// keep stores a trip with its stops and orders.
func (s *Service) keep(ctx context.Context, j *domain.Journey) error {
	if err := s.Store.SaveTrip(ctx, j.Trip); err != nil {
		return err
	}
	for _, o := range j.Orders {
		if err := s.Store.SaveOrder(ctx, *o); err != nil {
			return err
		}
	}
	return s.Store.SaveStops(ctx, j.ID, j.Stops)
}

// Journey reads a trip with its stops and orders, to work on; Keep stores it with its truck. An import of old trips uses them to
// tell a whole trip in one go. People on the road go through the steps below.
func (s *Service) Journey(ctx context.Context, id string) (*domain.Journey, error) {
	j, _, err := s.journey(ctx, id)
	return j, err
}
func (s *Service) Keep(ctx context.Context, j *domain.Journey) error {
	if err := s.keep(ctx, j); err != nil {
		return err
	}
	return s.Store.SaveTruck(ctx, *j.Truck)
}

// plan is a trip as it would be, not stored yet.
type plan struct {
	*domain.Journey
	driver, second *domain.Driver
	freed          []*domain.Order // taken off the trip
	added          []*domain.Order
	warnings       []string
}

// standsAt is where a truck will be before a trip: where the trip before ends.
func standsAt(t *domain.Truck, open []*domain.Journey, before, except string) (at, free string) {
	at = t.PlaceID
	for _, j := range open {
		if j.TruckID == t.ID && j.ID != except && len(j.Stops) > 0 && (before == "" || j.StartAt < before) && j.EndAt >= free {
			at, free = j.Stops[len(j.Stops)-1].PlaceID, j.EndAt
		}
	}
	return at, free
}

// lay works a trip out from what was typed and changes nothing yet.
func (s *Service) lay(ctx context.Context, id string, in TripInput) (*plan, error) {
	p := &plan{Journey: &domain.Journey{Trip: domain.Trip{ID: kernel.NewID(), Status: domain.Ready, CreatedAt: s.now()}, Orders: map[string]*domain.Order{}}}
	if id != "" {
		j, _, err := s.journey(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := stale(in.Rev, j.Rev); err != nil {
			return nil, err
		}
		if j.Status != domain.Ready && j.Status != domain.Running {
			return nil, kernel.Invalid("Chuyến đã đóng.")
		}
		p.Journey = j
	}
	open, err := s.Store.OpenTrips(ctx)
	if err != nil {
		return nil, err
	}
	others, _, err := s.journeys(ctx, open)
	if err != nil {
		return nil, err
	}
	trucks, err := s.Store.Trucks(ctx)
	if err != nil {
		return nil, err
	}
	drivers, err := s.Store.Drivers(ctx)
	if err != nil {
		return nil, err
	}

	truck := find(trucks, in.TruckID, func(t *domain.Truck) string { return t.ID })
	if truck == nil {
		return nil, kernel.Invalid("Chọn xe.")
	}
	running := p.Status == domain.Running
	if running && truck.ID != p.TruckID {
		return nil, kernel.Invalid("Xe đang chạy, không đổi xe được.")
	}
	moved := p.TruckID != truck.ID
	p.Truck, p.TruckID = truck, truck.ID
	p.driver, p.second = find(drivers, in.DriverID, func(d *domain.Driver) string { return d.ID }), find(drivers, in.SecondID, func(d *domain.Driver) string { return d.ID })
	if in.DriverID != "" && p.driver == nil || in.SecondID != "" && p.second == nil {
		return nil, kernel.NotFound("tài xế")
	}
	if p.second != nil && p.driver == nil {
		p.driver, p.second = p.second, nil
	}
	if p.driver != nil && p.driver == p.second {
		p.second = nil
	}
	p.DriverID, p.SecondID = "", ""
	if p.driver != nil {
		p.DriverID = p.driver.ID
	}
	if p.second != nil {
		p.SecondID = p.second.ID
	}
	var f kernel.Fields
	p.DriverTxt, p.Note = f.Text(in.DriverTxt, "Tài xế thuê ngoài", 120), f.Text(in.Note, "Ghi chú", 600)
	p.Advance = f.Money(in.Advance.Or(0), "Tạm ứng")
	if p.Hire = 0; truck.Hired() {
		p.Hire = f.Money(in.Hire.Or(0), "Giá thuê xe")
	}
	if f.Err != nil {
		return nil, f.Err
	}
	if !running {
		if p.StartAt = kernel.ReadStamp(in.StartAt); p.StartAt == "" && strings.TrimSpace(in.StartAt) != "" {
			return nil, kernel.Invalid("Giờ xuất phát không đúng.")
		}
	}

	// which goods come along
	for oid, o := range p.Orders {
		if !slices.Contains(in.OrderIDs, oid) {
			if o.Status != domain.Planned {
				return nil, kernel.Invalid("Đơn %s đã lên xe, không bỏ khỏi chuyến ở đây được.", o.Number)
			}
			p.freed = append(p.freed, o)
			delete(p.Orders, oid)
		}
	}
	for _, oid := range in.OrderIDs {
		if p.Orders[oid] != nil {
			continue
		}
		o, err := s.order(ctx, oid)
		if err != nil {
			return nil, err
		}
		if o.Status != domain.Waiting {
			return nil, kernel.Refuse(kernel.KindConflict, "Đơn %s đã có xe khác nhận.", o.Number)
		}
		o.Status, o.TripID = domain.Planned, p.ID
		o.Rev++
		p.Orders[oid] = o
		p.added = append(p.added, o)
	}
	for _, o := range p.freed {
		p.Stops = slices.DeleteFunc(p.Stops, func(x domain.Stop) bool { return x.OrderID == o.ID })
		if err := o.Release(); err != nil {
			return nil, err
		}
	}
	if len(p.Orders) == 0 {
		return nil, kernel.Invalid("Chọn ít nhất một đơn hàng.")
	}
	if running {
		at := p.FromID
		if n := len(p.Stops); n > 0 {
			at = p.Stops[n-1].PlaceID
		}
		p.Stops = append(p.Stops, domain.Arrange(at, truck.Payload, p.added)...)
		p.Measure()
	} else {
		var free string
		p.FromID, free = standsAt(truck, others, p.StartAt, p.ID)
		if moved || len(p.freed)+len(p.added) > 0 {
			list := []*domain.Order{}
			for _, oid := range in.OrderIDs { // the same choice gives the same way
				if o := p.Orders[oid]; o != nil && !slices.Contains(list, o) {
					list = append(list, o)
				}
			}
			p.Stops = domain.Arrange(p.FromID, truck.Payload, list)
		}
		if p.StartAt == "" {
			p.InTime(s.pace(), max(free, kernel.Stamp(s.time())))
		}
		p.Lay(s.pace())
	}
	switch freight := p.Result(nil).Freight; {
	case truck.Hired():
		p.Pay = 0
	case in.Pay.Filled():
		if p.Pay = f.Money(in.Pay, "Lương chuyến"); f.Err != nil {
			return nil, f.Err
		}
	case id == "" || len(p.freed)+len(p.added) > 0:
		p.Pay = kernel.Round(float64(freight)*s.fleet().PayPct/100/1000) * 1000
	}
	if err := s.look(p, others); err != nil {
		return nil, err
	}
	return p, nil
}

// look refuses what may not go on the road and warns about the rest.
func (s *Service) look(p *plan, others []*domain.Journey) error {
	first, last := s.clock().Day(p.StartAt), s.clock().Day(p.EndAt)
	if err := cmp.Or(p.Truck.Roadworthy(first), p.Fits()); err != nil {
		return err
	}
	warn := func(format string, args ...any) {
		p.warnings = append(p.warnings, kernel.Invalid(format, args...).Error())
	}
	if p.Truck.Inspection != "" && p.Truck.Inspection < last {
		warn("Xe %s hết hạn đăng kiểm trong lúc đang chạy chuyến này.", p.Truck.Plate)
	}
	for _, d := range []*domain.Driver{p.driver, p.second} {
		if d != nil {
			if err := d.Licensed(first); err != nil {
				return err
			}
		}
	}
	if _, m3 := p.Heaviest(); p.Truck.Volume > 0 && m3 > p.Truck.Volume {
		warn("Hàng %s m³, thùng xe chỉ %s m³.", kernel.FormatVN(math.Round(m3*10)/10), kernel.FormatVN(p.Truck.Volume))
	}
	for _, o := range others {
		if o.ID == p.ID || o.StartAt >= p.EndAt || o.EndAt <= p.StartAt {
			continue
		}
		if o.TruckID == p.TruckID {
			warn("Xe %s trùng giờ với chuyến %s.", p.Truck.Plate, o.Number)
		}
		for _, d := range []*domain.Driver{p.driver, p.second} {
			if d != nil && (o.DriverID == d.ID || o.SecondID == d.ID) {
				warn("%s trùng giờ với chuyến %s.", d.Name, o.Number)
			}
		}
	}
	for i, x := range p.Stops {
		at := p.Stops[i].PlannedAt
		if o := p.Orders[x.OrderID]; p.Status == domain.Ready && x.Kind == domain.Drop && at > o.DeliverBy {
			warn("Đơn %s tới lúc %s, trễ hạn giao.", o.Number, s.short(at))
		}
	}
	return nil
}

// short writes a moment the way people say it: "14:30 26/12".
func (s *Service) short(stamp string) string {
	d := s.clock().Day(stamp)
	return s.clock().Hour(stamp)[:5] + " " + d[8:] + "/" + d[5:7]
}

func (s *Service) SaveTrip(ctx context.Context, id string, in TripInput) (string, error) {
	p, err := s.lay(ctx, id, in)
	if err != nil {
		return "", err
	}
	if id == "" {
		if p.Number, err = s.Store.Next(ctx, "trip"); err != nil {
			return "", err
		}
	}
	p.Rev++
	for _, o := range p.freed {
		if err := s.Store.SaveOrder(ctx, *o); err != nil {
			return "", err
		}
		if err := s.tell(ctx, p.ID, o.ID, "release", o.Number); err != nil {
			return "", err
		}
	}
	if err := s.keep(ctx, p.Journey); err != nil {
		return "", err
	}
	for _, o := range p.added {
		if err := s.tell(ctx, p.ID, o.ID, "planned", p.Number+" · "+p.Truck.Plate); err != nil {
			return "", err
		}
	}
	return p.ID, nil
}

// change is how every step on the road is stored: read, do, keep.
func (s *Service) change(ctx context.Context, id string, do func(j *domain.Journey) error) error {
	j, _, err := s.journey(ctx, id)
	if err != nil {
		return err
	}
	if err := do(j); err != nil {
		return err
	}
	return s.keep(ctx, j)
}

type OdometerInput struct {
	Odometer kernel.Num `json:"odometer"`
}
type StopInput struct {
	StopID    string     `json:"stop_id"`
	Receiver  string     `json:"receiver"`
	Collected kernel.Num `json:"collected"`
	Photos    []string   `json:"photos"`
	Sign      string     `json:"sign"`
}
type TroubleInput struct {
	OrderID string `json:"order_id"` // nothing means the next stop
	Text    string `json:"text"`     // nothing means it is over
}
type CostInput struct {
	TruckID  string          `json:"truck_id"` // for money spent between trips
	Kind     domain.CostKind `json:"kind"`
	Amount   kernel.Num      `json:"amount"`
	Litres   kernel.Num      `json:"litres"`
	ByDriver bool            `json:"by_driver"`
	At       string          `json:"at"`
	Note     string          `json:"note"`
}
type PositionInput struct {
	Lat kernel.Num `json:"lat"`
	Lng kernel.Num `json:"lng"`
}
type ReorderInput struct {
	StopIDs []string `json:"stop_ids"`
}

func (s *Service) StartTrip(ctx context.Context, id string, in OdometerInput) error {
	km, err := whole(in.Odometer, "Số km", 1e7)
	if err != nil {
		return err
	}
	return s.change(ctx, id, func(j *domain.Journey) error {
		open, err := s.Store.OpenTrips(ctx)
		if err != nil {
			return err
		}
		for _, o := range open {
			if o.ID != j.ID && o.TruckID == j.TruckID && o.Status == domain.Running {
				return kernel.Invalid("Xe %s còn đang chạy chuyến %s.", j.Truck.Plate, o.Number)
			}
		}
		if err := j.Truck.Roadworthy(s.today()); err != nil {
			return err
		}
		if err := j.Depart(s.now(), km); err != nil {
			return err
		}
		return s.tell(ctx, id, "", "start", "")
	})
}

func (s *Service) Arrive(ctx context.Context, id string, in StopInput) error {
	return s.change(ctx, id, func(j *domain.Journey) error {
		if err := j.Arrive(in.StopID, s.now()); err != nil {
			return err
		}
		x := find(j.Stops, in.StopID, func(x *domain.Stop) string { return x.ID })
		return s.tell(ctx, id, x.OrderID, "arrive", domain.PlaceOf(x.PlaceID).Name)
	})
}

var picture = regexp.MustCompile(`^data:image/(jpeg|png|webp);base64,[A-Za-z0-9+/=]+$`)

func (s *Service) FinishStop(ctx context.Context, id string, in StopInput) error {
	if len(in.Photos) > 4 {
		return kernel.Invalid("Mỗi lần giao tối đa 4 ảnh.")
	}
	return s.change(ctx, id, func(j *domain.Journey) error {
		var f kernel.Fields
		h := domain.Handing{Receiver: f.Text(in.Receiver, "Người nhận", 80), Collected: f.Money(in.Collected.Or(0), "Tiền thu hộ")}
		if f.Err != nil {
			return f.Err
		}
		if err := j.Complete(in.StopID, s.now(), h); err != nil {
			return err
		}
		x := find(j.Stops, in.StopID, func(x *domain.Stop) string { return x.ID })
		save := func(kind, data string) error {
			if len(data) > 600_000 || !picture.MatchString(data) {
				return kernel.Invalid("Ảnh không đọc được hoặc quá lớn.")
			}
			return s.Store.SaveProof(ctx, domain.Proof{ID: kernel.NewID(), OrderID: x.OrderID, Kind: kind, Data: data, At: s.now()})
		}
		for _, photo := range in.Photos {
			if err := save("photo", photo); err != nil {
				return err
			}
		}
		if in.Sign != "" {
			if err := save("sign", in.Sign); err != nil {
				return err
			}
		}
		return s.tell(ctx, id, x.OrderID, string(x.Kind), h.Receiver)
	})
}

func (s *Service) Trouble(ctx context.Context, id string, in TroubleInput) error {
	return s.change(ctx, id, func(j *domain.Journey) error {
		if j.Status != domain.Running && j.Status != domain.Ready {
			return kernel.Invalid("Chuyến đã đóng.")
		}
		o := j.Orders[in.OrderID]
		if in.OrderID == "" {
			for _, x := range j.Stops {
				if x.DoneAt == nil {
					o = j.Orders[x.OrderID]
					break
				}
			}
		}
		if o == nil || o.Status == domain.Delivered {
			return kernel.NotFound("đơn trong chuyến")
		}
		if o.Trouble = kernel.Clip(in.Text, 200); o.Trouble == "" {
			return s.tell(ctx, id, o.ID, "clear", "")
		}
		return s.tell(ctx, id, o.ID, "trouble", o.Trouble)
	})
}

func (s *Service) FinishTrip(ctx context.Context, id string, in OdometerInput) error {
	km, err := whole(in.Odometer, "Số km", 1e7)
	if err != nil {
		return err
	}
	return s.change(ctx, id, func(j *domain.Journey) error {
		if err := j.Close(s.now(), km); err != nil {
			return err
		}
		if err := s.Store.SaveTruck(ctx, *j.Truck); err != nil {
			return err
		}
		return s.tell(ctx, id, "", "end", "")
	})
}

func (s *Service) CancelTrip(ctx context.Context, id string) error {
	return s.change(ctx, id, func(j *domain.Journey) error {
		if err := j.Cancel(); err != nil {
			return err
		}
		j.Stops = nil
		return s.tell(ctx, id, "", "cancel", "")
	})
}

func (s *Service) SettleTrip(ctx context.Context, id string) error {
	return s.change(ctx, id, func(j *domain.Journey) error {
		if j.Status != domain.Done {
			return kernel.Invalid("Chuyến chưa kết thúc.")
		}
		if j.SettledAt != nil {
			return kernel.Invalid("Chuyến đã quyết toán.")
		}
		at := s.now()
		j.SettledAt = &at
		j.Rev++
		return s.tell(ctx, id, "", "settle", "")
	})
}

func (s *Service) Position(ctx context.Context, id string, in PositionInput) error {
	return s.change(ctx, id, func(j *domain.Journey) error {
		lat, okLat := in.Lat.Within(-90, 90)
		lng, okLng := in.Lng.Within(-180, 180)
		if !in.Lat.Filled() || !in.Lng.Filled() || !okLat || !okLng {
			return kernel.Invalid("Vị trí không hợp lệ.")
		}
		if j.Status != domain.Running {
			return kernel.Invalid("Chuyến không đang chạy.")
		}
		j.Lat, j.Lng, j.SeenAt = lat, lng, s.now()
		return nil
	})
}

func (s *Service) ReorderTrip(ctx context.Context, id string, in ReorderInput) error {
	return s.change(ctx, id, func(j *domain.Journey) error {
		if err := j.CanPlan(); err != nil {
			return err
		}
		if err := j.Reorder(in.StopIDs); err != nil {
			return err
		}
		if j.Status == domain.Ready {
			j.Lay(s.pace())
		} else {
			j.Measure()
		}
		if err := j.Fits(); err != nil {
			return err
		}
		j.Rev++
		return nil
	})
}

// ---------- money on the road ----------

func (s *Service) cost(in CostInput) (domain.Cost, error) {
	var f kernel.Fields
	c := domain.Cost{ID: kernel.NewID(), Kind: in.Kind, Amount: f.Money(in.Amount, "Số tiền"), At: cmp.Or(kernel.ReadStamp(in.At), s.now()), Note: f.Text(in.Note, "Ghi chú", 200), ByDriver: in.ByDriver}
	if f.Err != nil {
		return c, f.Err
	}
	if !slices.Contains(domain.CostKinds, c.Kind) {
		return c, kernel.Invalid("Chọn loại chi phí.")
	}
	if c.Amount <= 0 {
		return c, kernel.Invalid("Nhập số tiền.")
	}
	var err error
	if c.Kind == "fuel" {
		c.Litres, err = measure(in.Litres, "Số lít", 5_000)
	}
	return c, err
}

func (s *Service) AddCost(ctx context.Context, tripID string, in CostInput) error {
	j, _, err := s.journey(ctx, tripID)
	if err != nil {
		return err
	}
	if j.SettledAt != nil {
		return kernel.Invalid("Chuyến đã quyết toán, không thêm chi phí được.")
	}
	if j.Status == domain.Dropped {
		return kernel.Invalid("Chuyến đã hủy.")
	}
	c, err := s.cost(in)
	if err != nil {
		return err
	}
	c.TripID, c.TruckID, c.By = tripID, j.TruckID, s.Asker(ctx).Name
	if !s.Asker(ctx).All {
		c.ByDriver = true
	}
	return s.Store.SaveCost(ctx, c)
}

// SpendOnTruck notes money that went to a truck between trips: a repair, an inspection.
func (s *Service) SpendOnTruck(ctx context.Context, in CostInput) (string, error) {
	trucks, err := s.Store.Trucks(ctx)
	if err != nil {
		return "", err
	}
	if find(trucks, in.TruckID, func(t *domain.Truck) string { return t.ID }) == nil {
		return "", kernel.Invalid("Chọn xe.")
	}
	c, err := s.cost(in)
	if err != nil {
		return "", err
	}
	c.TruckID, c.By, c.ByDriver = in.TruckID, s.Asker(ctx).Name, false
	return c.ID, s.Store.SaveCost(ctx, c)
}

func (s *Service) RemoveCost(ctx context.Context, id string) error {
	c, err := s.Store.Cost(ctx, id)
	if err != nil {
		return err
	}
	if c == nil {
		return kernel.NotFound("chi phí")
	}
	if c.TripID == "" {
		if !s.Asker(ctx).All {
			return kernel.Refuse(kernel.KindForbidden, "Bạn không có quyền làm việc này.")
		}
	} else {
		j, _, err := s.journey(ctx, c.TripID)
		if err != nil {
			return err
		}
		if j.SettledAt != nil {
			return kernel.Invalid("Chuyến đã quyết toán, không xóa chi phí được.")
		}
	}
	return s.Store.DropCost(ctx, id)
}
