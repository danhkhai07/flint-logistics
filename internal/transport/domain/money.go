package domain

import "flintsoftware.vn/flint-logistics/internal/kernel"

// Bill is what a customer is asked to pay for a number of orders (bảng kê đối soát). Money that was collected for the
// customer on delivery and handed in is taken off.
type Bill struct {
	ID          string  `json:"id"`
	Number      string  `json:"number"`
	CustomerID  string  `json:"customer_id"`
	FromDay     string  `json:"from_day"`
	ToDay       string  `json:"to_day"`
	Orders      int     `json:"orders"`
	Freight     int64   `json:"freight"`
	TaxRate     float64 `json:"tax_rate"`
	Tax         int64   `json:"tax"`
	COD         int64   `json:"cod"`
	Total       int64   `json:"total"` // below zero the company owes the customer
	DueDay      string  `json:"due_day"`
	Note        string  `json:"note"`
	CreatedAt   string  `json:"created_at"`
	CancelledAt *string `json:"cancelled_at"`
}

// Fill adds the orders up.
func (b *Bill) Fill(orders []*Order, clock kernel.Clock) error {
	if len(orders) == 0 {
		return kernel.Invalid("Chọn ít nhất một đơn.")
	}
	b.Orders = len(orders)
	for _, o := range orders {
		switch {
		case o.CustomerID != b.CustomerID:
			return kernel.Invalid("Đơn %s của khách khác.", o.Number)
		case o.Status != Delivered:
			return kernel.Invalid("Đơn %s chưa giao xong.", o.Number)
		case o.BillID != "":
			return kernel.Invalid("Đơn %s đã nằm trong bảng kê khác.", o.Number)
		}
		b.Freight += o.Worth()
		b.COD += o.Collected
		day := clock.Day(*o.DeliveredAt)
		if b.FromDay == "" || day < b.FromDay {
			b.FromDay = day
		}
		b.ToDay = max(b.ToDay, day)
	}
	b.Tax = kernel.Round(float64(b.Freight) * b.TaxRate / 100)
	b.Total = b.Freight + b.Tax - b.COD
	return nil
}

// Receipt is money from a customer. An amount below zero went back to the customer.
type Receipt struct {
	ID          string  `json:"id"`
	Number      string  `json:"number"`
	CustomerID  string  `json:"customer_id"`
	BillID      string  `json:"bill_id"` // empty for what was owed from before
	Amount      int64   `json:"amount"`
	Method      string  `json:"method"`
	At          string  `json:"at"`
	Note        string  `json:"note"`
	CancelledAt *string `json:"cancelled_at"`
}

// Event is one line in the story of a trip or an order.
type Event struct {
	ID      string `json:"id"`
	TripID  string `json:"trip_id"`
	OrderID string `json:"order_id"`
	At      string `json:"at"`
	Kind    string `json:"kind"` // made, planned, start, arrive, pick, drop, trouble, clear, cost, end, settle, papers, bill, cancel
	Text    string `json:"text"`
	By      string `json:"by"`
}

// Proof is a picture that shows the goods were handed over, or the signature for it.
type Proof struct {
	ID      string `json:"id"`
	OrderID string `json:"order_id"`
	Kind    string `json:"kind"` // photo or sign
	Data    string `json:"data"`
	At      string `json:"at"`
}
