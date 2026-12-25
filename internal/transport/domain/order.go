// Package domain holds the rules of carrying goods: orders, trips, trucks, and what they bring in and cost.
package domain

import (
	"crypto/rand"

	"flintsoftware.vn/flint-logistics/internal/kernel"
)

type OrderStatus string

const (
	Waiting   OrderStatus = "waiting"   // no truck yet
	Planned   OrderStatus = "planned"   // has a truck, not picked up
	Moving    OrderStatus = "moving"    // on the truck
	Delivered OrderStatus = "delivered" // handed over
	Cancelled OrderStatus = "cancelled"
)

var OrderStatuses = []OrderStatus{Waiting, Planned, Moving, Delivered, Cancelled}

// End is one end of the way of goods: who hands them over or takes them.
type End struct {
	PlaceID string `json:"place_id"`
	Address string `json:"address"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
}

// Order is goods that a customer wants carried from one place to another (đơn vận chuyển).
type Order struct {
	ID          string      `json:"id"`
	Number      string      `json:"number"`
	Code        string      `json:"code"` // the secret in the link customers follow their goods with
	Status      OrderStatus `json:"status"`
	CustomerID  string      `json:"customer_id"`
	Goods       string      `json:"goods"`
	Packages    string      `json:"packages"` // "12 pallet"
	Weight      float64     `json:"weight"`   // kg
	Volume      float64     `json:"volume"`   // m3
	FromID      string      `json:"from_id"`
	FromAddress string      `json:"from_address"`
	FromContact string      `json:"from_contact"`
	FromPhone   string      `json:"from_phone"`
	ToID        string      `json:"to_id"`
	ToAddress   string      `json:"to_address"`
	ToContact   string      `json:"to_contact"`
	ToPhone     string      `json:"to_phone"`
	PickupAt    string      `json:"pickup_at"`
	DeliverBy   string      `json:"deliver_by"`
	Price       int64       `json:"price"`
	Extra       int64       `json:"extra"` // loading, waiting, a second address
	ExtraNote   string      `json:"extra_note"`
	COD         int64       `json:"cod"`    // collected for the sender on delivery
	Papers      bool        `json:"papers"` // signed papers have to come back
	TripID      string      `json:"trip_id"`
	LoadedAt    *string     `json:"loaded_at"`
	DeliveredAt *string     `json:"delivered_at"`
	Receiver    string      `json:"receiver"`
	Collected   int64       `json:"collected"` // of the COD
	PapersAt    *string     `json:"papers_at"`
	BillID      string      `json:"bill_id"`
	Trouble     string      `json:"trouble"` // what stands in the way right now
	Reason      string      `json:"reason"`  // of a cancellation
	Note        string      `json:"note"`
	CreatedAt   string      `json:"created_at"`
	Rev         int64       `json:"rev"`
}

func (o *Order) From() End { return End{o.FromID, o.FromAddress, o.FromContact, o.FromPhone} }
func (o *Order) To() End   { return End{o.ToID, o.ToAddress, o.ToContact, o.ToPhone} }

// Worth is what the customer pays, before tax.
func (o *Order) Worth() int64 { return o.Price + o.Extra }

// CanEdit tells how much of an order may still change. What is on a truck keeps its goods and places.
func (o *Order) CanEdit() error {
	switch {
	case o.Status == Cancelled:
		return kernel.Invalid("Đơn đã hủy.")
	case o.BillID != "":
		return kernel.Invalid("Đơn đã vào bảng kê, hủy bảng kê trước khi sửa.")
	}
	return nil
}

// Same reports that nothing a trip was planned with has changed.
func (o *Order) Same(was *Order) bool {
	return o.Weight == was.Weight && o.Volume == was.Volume && o.From() == was.From() && o.To() == was.To()
}

func (o *Order) Cancel(reason string) error {
	switch o.Status {
	case Cancelled:
		return kernel.Invalid("Đơn đã hủy.")
	case Moving, Delivered:
		return kernel.Invalid("Hàng đã lên xe, không hủy được đơn.")
	case Planned:
		return kernel.Invalid("Bỏ đơn khỏi chuyến trước khi hủy.")
	}
	o.Status, o.Reason = Cancelled, reason
	o.Rev++
	return nil
}

// Load puts the goods on the truck.
func (o *Order) Load(at string) error {
	if o.Status != Planned {
		return kernel.Invalid("Đơn %s không còn chờ lấy hàng.", o.Number)
	}
	o.Status, o.LoadedAt, o.Trouble = Moving, &at, ""
	o.Rev++
	return nil
}

// HandOver ends the way of the goods.
func (o *Order) HandOver(at, receiver string, collected int64) error {
	if o.Status != Moving {
		return kernel.Invalid("Đơn %s chưa lấy hàng, chưa giao được.", o.Number)
	}
	if receiver == "" {
		return kernel.Invalid("Nhập tên người nhận.")
	}
	if collected > o.COD {
		return kernel.Invalid("Thu hộ nhiều hơn số tiền của đơn (%s).", kernel.FormatVN(float64(o.COD)))
	}
	o.Status, o.DeliveredAt, o.Receiver, o.Collected, o.Trouble = Delivered, &at, receiver, collected, ""
	o.Rev++
	return nil
}

// Release takes the order off its trip; it waits for another truck.
func (o *Order) Release() error {
	if o.Status != Planned && o.Status != Moving {
		return kernel.Invalid("Đơn không nằm trên chuyến nào.")
	}
	o.Status, o.TripID, o.LoadedAt, o.Trouble = Waiting, "", nil, ""
	o.Rev++
	return nil
}

// WantsPapers reports that signed papers are still on their way back.
func (o *Order) WantsPapers() bool { return o.Papers && o.Status == Delivered && o.PapersAt == nil }

// NewCode makes the secret of a link: ten letters and digits that cannot be mixed up when read out.
func NewCode() string {
	const letters = "23456789abcdefghjkmnpqrstuvwxyz"
	var b [10]byte
	rand.Read(b[:])
	for i, x := range b {
		b[i] = letters[int(x)%len(letters)]
	}
	return string(b[:])
}
