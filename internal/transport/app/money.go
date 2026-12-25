package app

import (
	"context"
	"slices"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

type BillInput struct {
	CustomerID string     `json:"customer_id"`
	OrderIDs   []string   `json:"order_ids"`
	TaxRate    kernel.Num `json:"tax_rate"`
	Note       string     `json:"note"`
}
type ReceiptInput struct {
	CustomerID string     `json:"customer_id"`
	BillID     string     `json:"bill_id"`
	Amount     kernel.Num `json:"amount"`
	Method     string     `json:"method"`
	Note       string     `json:"note"`
}

func (s *Service) SaveBill(ctx context.Context, in BillInput) (string, error) {
	c, err := s.Store.Customer(ctx, in.CustomerID)
	if err != nil {
		return "", err
	}
	if c == nil {
		return "", kernel.Invalid("Chọn khách hàng.")
	}
	b := domain.Bill{ID: kernel.NewID(), CustomerID: c.ID, CreatedAt: s.now(), DueDay: kernel.AddDays(s.today(), c.TermDays), Note: kernel.Clip(in.Note, 600)}
	b.TaxRate = in.TaxRate.Or(s.Config.Get().DefaultTaxRate).Float()
	if !slices.Contains(s.Config.Get().TaxRates, b.TaxRate) {
		return "", kernel.Invalid("Thuế suất không có trong danh sách.")
	}
	orders, seen := []*domain.Order{}, map[string]bool{}
	for _, id := range in.OrderIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		o, err := s.order(ctx, id)
		if err != nil {
			return "", err
		}
		orders = append(orders, o)
	}
	if err := b.Fill(orders, s.clock()); err != nil {
		return "", err
	}
	if b.Number, err = s.Store.Next(ctx, "bill"); err != nil {
		return "", err
	}
	if err := s.Store.SaveBill(ctx, b); err != nil {
		return "", err
	}
	for _, o := range orders {
		o.BillID = b.ID
		o.Rev++
		if err := s.Store.SaveOrder(ctx, *o); err != nil {
			return "", err
		}
		if err := s.tell(ctx, "", o.ID, "bill", b.Number); err != nil {
			return "", err
		}
	}
	return b.ID, nil
}

func (s *Service) bill(ctx context.Context, id string) (*domain.Bill, error) {
	b, err := s.Store.Bill(ctx, id)
	if err == nil && b == nil {
		err = kernel.NotFound("bảng kê")
	}
	return b, err
}

// CancelBill sets the orders free, to be put on another bill.
func (s *Service) CancelBill(ctx context.Context, id string) error {
	b, err := s.bill(ctx, id)
	if err != nil {
		return err
	}
	if b.CancelledAt != nil {
		return kernel.Invalid("Bảng kê đã hủy.")
	}
	receipts, err := s.Store.Receipts(ctx)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(receipts, func(r domain.Receipt) bool { return r.BillID == id }) {
		return kernel.Invalid("Bảng kê đã thu tiền. Hủy phiếu thu trước.")
	}
	orders, err := s.Store.OrdersIn(ctx, id)
	if err != nil {
		return err
	}
	for _, o := range orders {
		o.BillID = ""
		o.Rev++
		if err := s.Store.SaveOrder(ctx, o); err != nil {
			return err
		}
	}
	at := s.now()
	b.CancelledAt = &at
	return s.Store.SaveBill(ctx, *b)
}

// SaveReceipt takes in money. A bill on which the company owes the customer is settled with an amount below zero.
func (s *Service) SaveReceipt(ctx context.Context, in ReceiptInput) (string, error) {
	amount, ok := in.Amount.Within(-1e12, 1e12)
	if !ok || !in.Amount.Filled() || kernel.Round(amount) == 0 {
		return "", kernel.Invalid("Nhập số tiền.")
	}
	r := domain.Receipt{ID: kernel.NewID(), CustomerID: in.CustomerID, BillID: in.BillID, Amount: kernel.Round(amount), Method: in.Method, At: s.now(), Note: kernel.Clip(in.Note, 300)}
	if !slices.Contains(s.Config.Get().PaymentMethods, r.Method) {
		return "", kernel.Invalid("Chọn hình thức thanh toán.")
	}
	book, err := s.book(ctx)
	if err != nil {
		return "", err
	}
	if r.BillID != "" {
		b := find(book.bills, r.BillID, func(b *domain.Bill) string { return b.ID })
		if b == nil {
			return "", kernel.NotFound("bảng kê")
		}
		r.CustomerID = b.CustomerID
		left := b.Total - book.paid[b.ID]
		if left == 0 {
			return "", kernel.Invalid("Bảng kê %s đã trả đủ.", b.Number)
		}
		if left > 0 && (r.Amount < 0 || r.Amount > left) || left < 0 && (r.Amount > 0 || r.Amount < left) {
			return "", kernel.Invalid("Bảng kê %s chỉ còn %s.", b.Number, kernel.FormatVN(float64(left)))
		}
	} else {
		c, err := s.Store.Customer(ctx, r.CustomerID)
		if err != nil {
			return "", err
		}
		if c == nil {
			return "", kernel.Invalid("Chọn khách hàng.")
		}
		if left := c.Opening - book.old[c.ID]; r.Amount < 0 || r.Amount > left {
			return "", kernel.Invalid("Nợ đầu kỳ chỉ còn %s. Tiền của bảng kê thì thu ở bảng kê.", kernel.FormatVN(float64(left)))
		}
	}
	if r.Number, err = s.Store.Next(ctx, "receipt"); err != nil {
		return "", err
	}
	return r.ID, s.Store.SaveReceipt(ctx, r)
}

func (s *Service) CancelReceipt(ctx context.Context, id string) error {
	r, err := s.Store.Receipt(ctx, id)
	if err != nil {
		return err
	}
	if r == nil {
		return kernel.NotFound("phiếu thu")
	}
	if r.CancelledAt != nil {
		return kernel.Invalid("Phiếu thu đã hủy.")
	}
	at := s.now()
	r.CancelledAt = &at
	return s.Store.SaveReceipt(ctx, *r)
}

// book is what customers were billed and what they paid.
type book struct {
	bills    []domain.Bill
	receipts []domain.Receipt
	paid     map[string]int64 // for a bill
	old      map[string]int64 // of a customer, for what was owed from before
}

func (s *Service) book(ctx context.Context) (*book, error) {
	b := &book{paid: map[string]int64{}, old: map[string]int64{}}
	var err error
	if b.bills, err = s.Store.Bills(ctx); err != nil {
		return nil, err
	}
	if b.receipts, err = s.Store.Receipts(ctx); err != nil {
		return nil, err
	}
	for _, r := range b.receipts {
		if r.BillID != "" {
			b.paid[r.BillID] += r.Amount
		} else {
			b.old[r.CustomerID] += r.Amount
		}
	}
	return b, nil
}
