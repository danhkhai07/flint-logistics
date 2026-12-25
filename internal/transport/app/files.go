package app

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

// ---------- what is typed ----------

type CustomerInput struct {
	Name     string     `json:"name"`
	Contact  string     `json:"contact"`
	Phone    string     `json:"phone"`
	PlaceID  string     `json:"place_id"`
	Address  string     `json:"address"`
	TaxCode  string     `json:"tax_code"`
	TermDays kernel.Num `json:"term_days"`
	Opening  kernel.Num `json:"opening"`
	Active   bool       `json:"active"`
	Note     string     `json:"note"`
}
type RateInput struct {
	CustomerID string           `json:"customer_id"`
	FromID     string           `json:"from_id"`
	ToID       string           `json:"to_id"`
	Kind       domain.TruckKind `json:"kind"`
	Unit       domain.PriceUnit `json:"unit"`
	Price      kernel.Num       `json:"price"`
	Least      kernel.Num       `json:"least"`
}
type DriverInput struct {
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Licence      string `json:"licence"`
	LicenceUntil string `json:"licence_until"`
	UserID       string `json:"user_id"`
	Active       bool   `json:"active"`
	Note         string `json:"note"`
}
type TruckInput struct {
	Plate      string           `json:"plate"`
	Kind       domain.TruckKind `json:"kind"`
	Model      string           `json:"model"`
	Payload    kernel.Num       `json:"payload"`
	Volume     kernel.Num       `json:"volume"`
	Partner    string           `json:"partner"`
	Phone      string           `json:"phone"`
	DriverID   string           `json:"driver_id"`
	Fuel       kernel.Num       `json:"fuel"`
	Odometer   kernel.Num       `json:"odometer"`
	ServiceKM  kernel.Num       `json:"service_km"`
	ServicedAt kernel.Num       `json:"serviced_at"`
	Inspection string           `json:"inspection"`
	Insurance  string           `json:"insurance"`
	Permit     string           `json:"permit"`
	PlaceID    string           `json:"place_id"`
	Active     bool             `json:"active"`
	Note       string           `json:"note"`
}

func place(id, what string) error {
	if domain.PlaceOf(id) == nil {
		return kernel.Invalid("Chọn %s.", what)
	}
	return nil
}
func whole(n kernel.Num, label string, most float64) (int64, error) {
	v, ok := n.Or(0).Within(0, most)
	if !ok {
		return 0, kernel.Invalid("%s không hợp lệ.", label)
	}
	return int64(math.Round(v)), nil
}

func (s *Service) SaveCustomer(ctx context.Context, id string, in CustomerInput) (string, error) {
	c := domain.Customer{ID: kernel.NewID(), CreatedAt: s.now()}
	if id != "" {
		was, err := s.Store.Customer(ctx, id)
		if err != nil {
			return "", err
		}
		if was == nil {
			return "", kernel.NotFound("khách hàng")
		}
		c = *was
	}
	var f kernel.Fields
	c.Name, c.Contact, c.Phone = f.Required(in.Name, "Tên khách hàng", 160), f.Text(in.Contact, "Người liên hệ", 80), f.Text(in.Phone, "Số điện thoại", 40)
	c.Address, c.TaxCode, c.Note = f.Text(in.Address, "Địa chỉ", 300), f.Text(in.TaxCode, "Mã số thuế", 40), f.Text(in.Note, "Ghi chú", 600)
	c.PlaceID, c.Active = in.PlaceID, in.Active || id == ""
	if f.Err != nil {
		return "", f.Err
	}
	if c.PlaceID != "" {
		if err := place(c.PlaceID, "tỉnh thành"); err != nil {
			return "", err
		}
	}
	days, err := whole(in.TermDays, "Hạn thanh toán", 365)
	if err != nil {
		return "", err
	}
	c.TermDays = int(days)
	if c.Opening, err = whole(in.Opening, "Nợ đầu kỳ", 1e12); err != nil {
		return "", err
	}
	if c.Code == "" {
		if c.Code, err = s.Store.Next(ctx, "customer"); err != nil {
			return "", err
		}
	}
	return c.ID, s.Store.SaveCustomer(ctx, c)
}

func (s *Service) SaveRate(ctx context.Context, id string, in RateInput) (string, error) {
	r := domain.Rate{ID: cmp.Or(id, kernel.NewID()), CustomerID: in.CustomerID, FromID: in.FromID, ToID: in.ToID, Kind: in.Kind, Unit: in.Unit, CreatedAt: s.now()}
	rates, err := s.Store.Rates(ctx)
	if err != nil {
		return "", err
	}
	if id != "" {
		was := find(rates, id, func(r *domain.Rate) string { return r.ID })
		if was == nil {
			return "", kernel.NotFound("giá cước")
		}
		r.CreatedAt = was.CreatedAt
	}
	if err := cmp.Or(place(r.FromID, "nơi lấy hàng"), place(r.ToID, "nơi giao hàng")); err != nil {
		return "", err
	}
	if !slices.Contains(domain.PriceUnits, r.Unit) || r.Kind != "" && !slices.Contains(domain.TruckKinds, r.Kind) {
		return "", kernel.Invalid("Chọn cách tính giá.")
	}
	if r.CustomerID != "" {
		if c, err := s.Store.Customer(ctx, r.CustomerID); err != nil || c == nil {
			return "", cmp.Or(err, kernel.NotFound("khách hàng"))
		}
	}
	var f kernel.Fields
	if r.Price, r.Least = f.Money(in.Price, "Đơn giá"), f.Money(in.Least.Or(0), "Giá tối thiểu"); f.Err != nil {
		return "", f.Err
	}
	if r.Price <= 0 {
		return "", kernel.Invalid("Nhập đơn giá.")
	}
	if slices.ContainsFunc(rates, func(o domain.Rate) bool {
		return o.ID != r.ID && o.CustomerID == r.CustomerID && o.FromID == r.FromID && o.ToID == r.ToID && o.Kind == r.Kind
	}) {
		return "", kernel.Invalid("Tuyến này đã có giá cho loại xe đó. Sửa dòng đang có.")
	}
	return r.ID, s.Store.SaveRate(ctx, r)
}
func (s *Service) RemoveRate(ctx context.Context, id string) error { return s.Store.DropRate(ctx, id) }

func day(value, label string) (string, error) {
	if value == "" {
		return "", nil
	}
	if d := kernel.DayOr(value); d != "" {
		return d, nil
	}
	return "", kernel.Invalid("%s không hợp lệ.", label)
}

func (s *Service) SaveDriver(ctx context.Context, id string, in DriverInput) (string, error) {
	list, err := s.Store.Drivers(ctx)
	if err != nil {
		return "", err
	}
	d := domain.Driver{ID: kernel.NewID(), CreatedAt: s.now()}
	if id != "" {
		was := find(list, id, func(d *domain.Driver) string { return d.ID })
		if was == nil {
			return "", kernel.NotFound("tài xế")
		}
		d = *was
	}
	var f kernel.Fields
	d.Name, d.Phone, d.Licence, d.Note = f.Required(in.Name, "Tên tài xế", 80), f.Text(in.Phone, "Số điện thoại", 40), f.Text(in.Licence, "Hạng bằng lái", 20), f.Text(in.Note, "Ghi chú", 600)
	if f.Err != nil {
		return "", f.Err
	}
	if d.LicenceUntil, err = day(in.LicenceUntil, "Hạn bằng lái"); err != nil {
		return "", err
	}
	d.UserID, d.Active = in.UserID, in.Active || id == ""
	if d.UserID != "" {
		if taken := find(list, d.UserID, func(d *domain.Driver) string { return d.UserID }); taken != nil && taken.ID != d.ID {
			return "", kernel.Invalid("Tài khoản này đã gắn với %s.", taken.Name)
		}
		people, err := s.People.Accounts(ctx)
		if err != nil {
			return "", err
		}
		if find(people, d.UserID, func(a *Account) string { return a.ID }) == nil {
			return "", kernel.NotFound("tài khoản")
		}
	}
	if d.Code == "" {
		if d.Code, err = s.Store.Next(ctx, "driver"); err != nil {
			return "", err
		}
	}
	return d.ID, s.Store.SaveDriver(ctx, d)
}

func (s *Service) SaveTruck(ctx context.Context, id string, in TruckInput) (string, error) {
	list, err := s.Store.Trucks(ctx)
	if err != nil {
		return "", err
	}
	t := domain.Truck{ID: kernel.NewID(), CreatedAt: s.now(), PlaceID: s.fleet().Base}
	if id != "" {
		was := find(list, id, func(t *domain.Truck) string { return t.ID })
		if was == nil {
			return "", kernel.NotFound("xe")
		}
		t = *was
	}
	var f kernel.Fields
	t.Plate, t.Model, t.Partner = strings.ToUpper(f.Required(in.Plate, "Biển số", 20)), f.Text(in.Model, "Hiệu xe", 80), f.Text(in.Partner, "Chủ xe thuê ngoài", 120)
	t.Phone, t.Note = f.Text(in.Phone, "Số điện thoại", 40), f.Text(in.Note, "Ghi chú", 600)
	if f.Err != nil {
		return "", f.Err
	}
	if !slices.Contains(domain.TruckKinds, in.Kind) {
		return "", kernel.Invalid("Chọn loại xe.")
	}
	t.Kind, t.Active, t.DriverID = in.Kind, in.Active || id == "", in.DriverID
	if other := find(list, t.Plate, func(t *domain.Truck) string { return t.Plate }); other != nil && other.ID != t.ID {
		return "", kernel.Invalid("Đã có xe %s.", t.Plate)
	}
	for _, n := range []struct {
		to    *int64
		from  kernel.Num
		label string
	}{{&t.Odometer, in.Odometer, "Số km"}, {&t.ServiceKM, in.ServiceKM, "Số km giữa hai lần bảo dưỡng"}, {&t.ServicedAt, in.ServicedAt, "Số km lần bảo dưỡng trước"}} {
		if *n.to, err = whole(n.from, n.label, 1e7); err != nil {
			return "", err
		}
	}
	for _, n := range []struct {
		to    *float64
		from  kernel.Num
		label string
		most  float64
	}{{&t.Payload, in.Payload, "Tải trọng", 200_000}, {&t.Volume, in.Volume, "Thể tích thùng", 500}, {&t.Fuel, in.Fuel, "Định mức dầu", 200}} {
		v, ok := n.from.Or(0).Within(0, n.most)
		if !ok {
			return "", kernel.Invalid("%s không hợp lệ.", n.label)
		}
		*n.to = v
	}
	if t.Payload <= 0 {
		return "", kernel.Invalid("Nhập tải trọng, để phần mềm báo khi xếp quá tải.")
	}
	for _, d := range []struct {
		to          *string
		from, label string
	}{{&t.Inspection, in.Inspection, "Hạn đăng kiểm"}, {&t.Insurance, in.Insurance, "Hạn bảo hiểm"}, {&t.Permit, in.Permit, "Hạn phù hiệu"}} {
		if *d.to, err = day(d.from, d.label); err != nil {
			return "", err
		}
	}
	if in.PlaceID != "" {
		if err := place(in.PlaceID, "nơi xe đang đậu"); err != nil {
			return "", err
		}
		t.PlaceID = in.PlaceID
	}
	if t.DriverID != "" {
		drivers, err := s.Store.Drivers(ctx)
		if err != nil {
			return "", err
		}
		if find(drivers, t.DriverID, func(d *domain.Driver) string { return d.ID }) == nil {
			return "", kernel.NotFound("tài xế")
		}
	}
	return t.ID, s.Store.SaveTruck(ctx, t)
}
