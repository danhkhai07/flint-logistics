package app

import (
	"cmp"
	"context"
	"math"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

type OrderInput struct {
	CustomerID  string     `json:"customer_id"`
	Goods       string     `json:"goods"`
	Packages    string     `json:"packages"`
	Weight      kernel.Num `json:"weight"`
	Volume      kernel.Num `json:"volume"`
	FromID      string     `json:"from_id"`
	FromAddress string     `json:"from_address"`
	FromContact string     `json:"from_contact"`
	FromPhone   string     `json:"from_phone"`
	ToID        string     `json:"to_id"`
	ToAddress   string     `json:"to_address"`
	ToContact   string     `json:"to_contact"`
	ToPhone     string     `json:"to_phone"`
	PickupAt    string     `json:"pickup_at"`
	DeliverBy   string     `json:"deliver_by"`
	Price       kernel.Num `json:"price"` // nothing takes the agreed price
	Extra       kernel.Num `json:"extra"`
	ExtraNote   string     `json:"extra_note"`
	COD         kernel.Num `json:"cod"`
	Papers      bool       `json:"papers"`
	Note        string     `json:"note"`
	Rev         kernel.Num `json:"rev"`
}
type ReasonInput struct {
	Reason string `json:"reason"`
}

func measure(n kernel.Num, label string, most float64) (float64, error) {
	v, ok := n.Or(0).Within(0, most)
	if !ok {
		return 0, kernel.Invalid("%s không hợp lệ.", label)
	}
	return math.Round(v*100) / 100, nil
}

func (s *Service) order(ctx context.Context, id string) (*domain.Order, error) {
	o, err := s.Store.Order(ctx, id)
	if err == nil && o == nil {
		err = kernel.NotFound("đơn hàng")
	}
	return o, err
}

func (s *Service) SaveOrder(ctx context.Context, id string, in OrderInput) (string, error) {
	o := &domain.Order{ID: kernel.NewID(), Code: domain.NewCode(), Status: domain.Waiting, CreatedAt: s.now()}
	if id != "" {
		var err error
		if o, err = s.order(ctx, id); err != nil {
			return "", err
		}
		if err := cmp.Or(stale(in.Rev, o.Rev), o.CanEdit()); err != nil {
			return "", err
		}
	}
	was := *o
	customer, err := s.Store.Customer(ctx, in.CustomerID)
	if err != nil {
		return "", err
	}
	if customer == nil {
		return "", kernel.Invalid("Chọn khách hàng.")
	}
	var f kernel.Fields
	o.CustomerID, o.FromID, o.ToID, o.Papers = customer.ID, in.FromID, in.ToID, in.Papers
	o.Goods, o.Packages, o.Note = f.Required(in.Goods, "Hàng hóa", 200), f.Text(in.Packages, "Số kiện", 80), f.Text(in.Note, "Ghi chú", 1000)
	o.FromAddress, o.FromContact, o.FromPhone = f.Text(in.FromAddress, "Địa chỉ lấy hàng", 300), f.Text(in.FromContact, "Người giao hàng", 80), f.Text(in.FromPhone, "Số điện thoại nơi lấy", 40)
	o.ToAddress, o.ToContact, o.ToPhone = f.Text(in.ToAddress, "Địa chỉ giao hàng", 300), f.Text(in.ToContact, "Người nhận", 80), f.Text(in.ToPhone, "Số điện thoại nơi nhận", 40)
	o.Extra, o.ExtraNote, o.COD = f.Money(in.Extra.Or(0), "Phụ phí"), f.Text(in.ExtraNote, "Nội dung phụ phí", 200), f.Money(in.COD.Or(0), "Tiền thu hộ")
	if f.Err != nil {
		return "", f.Err
	}
	if err := cmp.Or(place(o.FromID, "nơi lấy hàng"), place(o.ToID, "nơi giao hàng")); err != nil {
		return "", err
	}
	if o.Weight, err = measure(in.Weight, "Khối lượng", 500_000); err != nil {
		return "", err
	}
	if o.Volume, err = measure(in.Volume, "Thể tích", 2_000); err != nil {
		return "", err
	}
	if o.Weight <= 0 {
		return "", kernel.Invalid("Nhập khối lượng hàng, để xếp xe không quá tải.")
	}
	if o.PickupAt = kernel.ReadStamp(in.PickupAt); o.PickupAt == "" {
		return "", kernel.Invalid("Chọn ngày giờ lấy hàng.")
	}
	if o.DeliverBy = kernel.ReadStamp(in.DeliverBy); o.DeliverBy == "" {
		return "", kernel.Invalid("Chọn hạn giao hàng.")
	}
	if o.DeliverBy <= o.PickupAt {
		return "", kernel.Invalid("Hạn giao phải sau giờ lấy hàng.")
	}
	if in.Price.Filled() {
		if o.Price = f.Money(in.Price, "Giá cước"); f.Err != nil {
			return "", f.Err
		}
	} else {
		price, err := s.Price(ctx, o.CustomerID, o.FromID, o.ToID, "", o.Weight, o.Volume)
		if err != nil {
			return "", err
		}
		o.Price = price.Price
	}
	if o.Status == domain.Delivered && o.COD < o.Collected {
		return "", kernel.Invalid("Tài xế đã thu hộ %s, không sửa thấp hơn được.", kernel.FormatVN(float64(o.Collected)))
	}
	if id == "" {
		if o.Number, err = s.Store.Next(ctx, "order"); err != nil {
			return "", err
		}
	} else {
		o.Rev++
	}
	if (o.Status == domain.Moving || o.Status == domain.Delivered) && !o.Same(&was) {
		return "", kernel.Invalid("Hàng đã lên xe, không đổi được khối lượng và nơi lấy, nơi giao.")
	}
	if err := s.Store.SaveOrder(ctx, *o); err != nil {
		return "", err
	}
	if id == "" {
		return o.ID, s.tell(ctx, "", o.ID, "made", "")
	}
	if o.Status == domain.Planned && (!o.Same(&was) || o.PickupAt != was.PickupAt) { // the trip was planned with other goods or places
		return o.ID, s.replan(ctx, o.TripID)
	}
	return o.ID, nil
}

// replan lays a trip out again after one of its orders has changed.
func (s *Service) replan(ctx context.Context, tripID string) error {
	j, _, err := s.journey(ctx, tripID)
	if err != nil {
		return err
	}
	for i := range j.Stops {
		x := &j.Stops[i]
		end := j.Orders[x.OrderID].From()
		if x.Kind == domain.Drop {
			end = j.Orders[x.OrderID].To()
		}
		x.PlaceID, x.Address = end.PlaceID, end.Address
	}
	if err := j.Fits(); err != nil {
		return err
	}
	if j.Status == domain.Ready {
		j.Lay(s.pace())
	} else {
		j.Measure()
	}
	j.Rev++
	return s.keep(ctx, j)
}

func (s *Service) CancelOrder(ctx context.Context, id string, in ReasonInput) error {
	o, err := s.order(ctx, id)
	if err != nil {
		return err
	}
	reason := kernel.Clip(in.Reason, 300)
	if reason == "" {
		return kernel.Invalid("Nhập lý do hủy.")
	}
	if err := o.Cancel(reason); err != nil {
		return err
	}
	if err := s.Store.SaveOrder(ctx, *o); err != nil {
		return err
	}
	return s.tell(ctx, "", id, "cancel", reason)
}

// ReleaseOrder takes an order off its trip.
func (s *Service) ReleaseOrder(ctx context.Context, id string) error {
	o, err := s.order(ctx, id)
	if err != nil {
		return err
	}
	if o.TripID == "" {
		return kernel.Invalid("Đơn không nằm trên chuyến nào.")
	}
	j, _, err := s.journey(ctx, o.TripID)
	if err != nil {
		return err
	}
	if err := j.Leave(id); err != nil {
		return err
	}
	if len(j.Stops) == 0 && j.Status == domain.Ready {
		if err := j.Cancel(); err != nil {
			return err
		}
	} else if j.Status == domain.Ready {
		j.Lay(s.pace())
	}
	if err := s.keep(ctx, j); err != nil {
		return err
	}
	return s.tell(ctx, j.ID, id, "release", o.Number)
}

// PriceView is what the price list says about a road.
type PriceView struct {
	Price int64        `json:"price"`
	Rate  *domain.Rate `json:"rate"` // nil when nothing was agreed
	KM    float64      `json:"km"`
	Hours float64      `json:"hours"` // at the wheel
}

func (s *Service) Price(ctx context.Context, customer, from, to string, kind domain.TruckKind, weight, volume float64) (PriceView, error) {
	var out PriceView
	if domain.PlaceOf(from) == nil || domain.PlaceOf(to) == nil {
		return out, nil
	}
	out.KM, _ = domain.Road(from, to)
	out.Hours = out.KM / s.fleet().Speed
	rates, err := s.Store.Rates(ctx)
	if err != nil {
		return out, err
	}
	if out.Rate = domain.BestRate(rates, customer, from, to, kind); out.Rate != nil {
		out.Price = out.Rate.For(weight, volume)
	}
	return out, nil
}

type PapersInput struct {
	OrderIDs []string `json:"order_ids"`
	Undo     bool     `json:"undo"`
}

// TakePapers notes that signed papers have come back.
func (s *Service) TakePapers(ctx context.Context, in PapersInput) error {
	if len(in.OrderIDs) == 0 {
		return kernel.Invalid("Chọn ít nhất một đơn.")
	}
	at := s.now()
	for _, id := range in.OrderIDs {
		o, err := s.order(ctx, id)
		if err != nil {
			return err
		}
		switch {
		case o.Status != domain.Delivered:
			return kernel.Invalid("Đơn %s chưa giao xong.", o.Number)
		case in.Undo:
			if o.BillID != "" {
				return kernel.Invalid("Đơn %s đã vào bảng kê.", o.Number)
			}
			o.PapersAt = nil
		case o.PapersAt != nil:
			continue
		default:
			o.PapersAt = &at
		}
		o.Rev++
		if err := s.Store.SaveOrder(ctx, *o); err != nil {
			return err
		}
		if err := s.tell(ctx, o.TripID, o.ID, map[bool]string{false: "papers", true: "papers_undo"}[in.Undo], o.Number); err != nil {
			return err
		}
	}
	return nil
}
