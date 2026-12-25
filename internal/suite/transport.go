package suite

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"flintsoftware.vn/flint-logistics/internal/access"
	"flintsoftware.vn/flint-logistics/internal/platform/config"
	"flintsoftware.vn/flint-logistics/internal/platform/database"
	"flintsoftware.vn/flint-logistics/internal/platform/settings"
	"flintsoftware.vn/flint-logistics/internal/transport"
	"flintsoftware.vn/flint-logistics/internal/transport/app"
	"flintsoftware.vn/flint-logistics/internal/transport/domain"
)

func (s *Suite) addTransport(ctx context.Context, file []byte) error {
	if err := s.migrate(ctx, part{transport.Name, transport.Migrations}); err != nil {
		return err
	}
	s.Transport = transport.New(s.DB, s.Config, s.numbers, accounts{s}, func(ctx context.Context) app.Viewer {
		p := access.Asker(ctx)
		if p == nil {
			return app.Viewer{Name: s.actor, All: true, Money: true}
		}
		return app.Viewer{ID: p.ID, Name: p.Name, All: access.May(p, "dispatch|money|orders"), Money: access.May(p, "money")}
	})
	if err := s.addAccess(ctx, file, &access.Policy{Place: "công ty", Permissions: permissions, Rules: slices.Concat(rules, accountRules), Secret: secret, Roles: roles, Targets: targets,
		Detail: func(_ context.Context, a *access.Action) (string, error) { return s.describe(a), nil }}, transportSettings); err != nil {
		return err
	}
	s.tables = append(slices.Clone(transport.Tables), s.tables...)
	transport.Routes(s.Router, s.Transport)
	s.public = s.openToCustomers()
	return nil
}

// accounts tells the transport module who can sign in.
type accounts struct{ *Suite }

func (s accounts) Accounts(ctx context.Context) ([]app.Account, error) {
	return database.All[app.Account](ctx, s.DB, "SELECT id,name,active FROM users ORDER BY active DESC, created_at")
}

// ---------- who may do what ----------

var permissions = []config.Option{{ID: "orders", Label: "Đơn hàng, khách hàng, bảng giá"}, {ID: "dispatch", Label: "Xếp xe, theo dõi chuyến"}, {ID: "drive", Label: "Lái xe: chuyến của mình"},
	{ID: "money", Label: "Chứng từ, bảng kê, thu tiền, quyết toán"}, {ID: "fleet", Label: "Xe, tài xế"}, {ID: "cost", Label: "Xem lãi lỗ, lương chuyến, giá thuê xe"}, {ID: "reports", Label: "Báo cáo"},
	{ID: "settings", Label: "Cấu hình, nhật ký, sao lưu"}, {ID: "users", Label: "Quản lý tài khoản"}}

var roles = []config.Role{{ID: access.Owner, Label: "Chủ xe", Can: allBut(permissions), MaxDiscount: 100},
	{ID: "manager", Label: "Quản lý", Can: allBut(permissions, "drive", "users")},
	{ID: "dispatcher", Label: "Điều xe", Can: []string{"orders", "dispatch", "fleet"}},
	{ID: "accountant", Label: "Kế toán", Can: []string{"orders", "money", "cost", "reports"}},
	{ID: "driver", Label: "Tài xế", Can: []string{"drive"}}}

// secret are the figures that only people with "cost" see.
var secret = []string{"pay", "hire", "result", "profit", "guess", "driver_pay"}

const (
	seers  = "orders|dispatch|money|fleet"
	onRoad = "dispatch|drive"
)

var rules = []access.Rule{
	{Route: "GET /api/places", Can: access.Anyone},
	{Route: "GET /api/live", Can: seers},
	{Route: "GET /api/orders /api/orders/{id} /api/price /api/customers /api/rates", Can: "orders|dispatch|money"},
	{Route: "GET /api/dispatch /api/plan/try", Can: "dispatch"},
	{Route: "GET /api/trips /api/trips/{id}", Can: "orders|dispatch|money"},
	{Route: "GET /api/papers", Can: "dispatch|money"},
	{Route: "GET /api/billing /api/bills/{id}", Can: "money"},
	{Route: "GET /api/trucks", Can: "fleet|dispatch"},
	{Route: "GET /api/drivers", Can: "fleet|dispatch|money"},
	{Route: "GET /api/report", Can: "reports"},
	{Route: "GET /api/mine", Can: "drive"},

	{Route: "POST /api/orders", Can: "orders", Label: "Nhận đơn hàng", Event: "order.created"},
	{Route: "PUT /api/orders/{id}", Can: "orders", Label: "Sửa đơn hàng", Event: "order.changed"},
	{Route: "POST /api/orders/{id}/cancel", Can: "orders", Label: "Hủy đơn hàng", Event: "order.changed"},
	{Route: "POST /api/orders/{id}/release", Can: "dispatch", Label: "Bỏ đơn khỏi chuyến", Event: "trip.changed"},
	{Route: "POST /api/trips", Can: "dispatch", Label: "Xếp chuyến", Event: "trip.created"},
	{Route: "PUT /api/trips/{id}", Can: "dispatch", Label: "Sửa chuyến", Event: "trip.changed"},
	{Route: "POST /api/trips/{id}/reorder", Can: "dispatch", Label: "Đổi lộ trình", Event: "trip.changed"},
	{Route: "POST /api/trips/{id}/cancel", Can: "dispatch", Label: "Hủy chuyến", Event: "trip.changed"},
	{Route: "POST /api/trips/{id}/start", Can: onRoad, Label: "Xuất phát", Event: "trip.started"},
	{Route: "POST /api/trips/{id}/arrive", Can: onRoad, Event: "trip.changed"},
	{Route: "POST /api/trips/{id}/position", Can: onRoad, Event: "trip.moved"},
	{Route: "POST /api/trips/{id}/stop", Can: onRoad, Label: "Xong một điểm", Event: "trip.changed"},
	{Route: "POST /api/trips/{id}/finish", Can: onRoad, Label: "Kết thúc chuyến", Event: "trip.finished"},
	{Route: "POST /api/trips/{id}/costs", Can: onRoad + "|money", Label: "Ghi chi phí chuyến", Event: "trip.changed"},
	{Route: "POST /api/trips/{id}/trouble", Event: "trip.trouble", Choose: func(a *access.Action) (can, label string) {
		var in app.TroubleInput
		if a.Decode(&in); strings.TrimSpace(in.Text) == "" {
			return onRoad, "Sự cố đã xong"
		}
		return onRoad, "Báo sự cố"
	}},
	{Route: "POST /api/trips/{id}/settle", Can: "money", Label: "Quyết toán chuyến", Event: "trip.settled"},
	{Route: "POST /api/costs", Can: "fleet", Label: "Ghi chi phí xe", Event: "truck.changed"},
	{Route: "DELETE /api/costs/{id}", Can: "dispatch|drive|money|fleet", Label: "Xóa chi phí", Event: "trip.changed"},
	{Route: "POST /api/papers", Event: "papers.changed", Choose: func(a *access.Action) (can, label string) {
		var in app.PapersInput
		if a.Decode(&in); in.Undo {
			return "dispatch|money", "Bỏ xác nhận chứng từ về"
		}
		return "dispatch|money", "Chứng từ đã về"
	}},
	{Route: "POST /api/trucks", Can: "fleet", Label: "Thêm xe", Event: "truck.changed"},
	{Route: "PUT /api/trucks/{id}", Can: "fleet", Label: "Sửa hồ sơ xe", Event: "truck.changed"},
	{Route: "POST /api/drivers", Can: "fleet", Label: "Thêm tài xế", Event: "driver.changed"},
	{Route: "PUT /api/drivers/{id}", Can: "fleet", Label: "Sửa hồ sơ tài xế", Event: "driver.changed"},
	{Route: "POST /api/customers", Can: "orders", Label: "Thêm khách hàng", Event: "customer.changed"},
	{Route: "PUT /api/customers/{id}", Can: "orders", Label: "Sửa khách hàng", Event: "customer.changed"},
	{Route: "POST /api/rates", Can: "orders", Label: "Thêm giá cước", Event: "rate.changed"},
	{Route: "PUT /api/rates/{id}", Can: "orders", Label: "Sửa giá cước", Event: "rate.changed"},
	{Route: "DELETE /api/rates/{id}", Can: "orders", Label: "Xóa giá cước", Event: "rate.changed"},
	{Route: "POST /api/bills", Can: "money", Label: "Lập bảng kê", Event: "bill.created"},
	{Route: "POST /api/bills/{id}/cancel", Can: "money", Label: "Hủy bảng kê", Event: "bill.changed"},
	{Route: "POST /api/receipts", Can: "money", Label: "Thu tiền", Event: "receipt.created"},
	{Route: "POST /api/receipts/{id}/cancel", Can: "money", Label: "Hủy phiếu thu", Event: "receipt.changed"},
}

const costOf = "(SELECT plate FROM lg_trucks t WHERE t.id=truck_id)"

var targets = []access.Target{{Prefix: "orders", Table: "lg_orders", Column: "number"}, {Prefix: "trips", Table: "lg_trips", Column: "number"}, {Prefix: "trucks", Table: "lg_trucks", Column: "plate"},
	{Prefix: "drivers", Table: "lg_drivers", Column: "name"}, {Prefix: "customers", Table: "lg_customers", Column: "name"}, {Prefix: "bills", Table: "lg_bills", Column: "number"},
	{Prefix: "receipts", Table: "lg_receipts", Column: "number"}, {Prefix: "costs", Table: "lg_costs", Column: costOf}, {Prefix: "users", Table: "users", Column: "name"}}

// ---------- settings ----------

func readBase(raw json.RawMessage) (any, bool) {
	var id string
	ok := json.Unmarshal(raw, &id) == nil && domain.PlaceOf(id) != nil
	return id, ok
}

var transportSettings = []settings.Definition{{Key: "fleet", Name: "Cách chạy xe", Check: settings.Shape(map[string]settings.Check{
	"base":  readBase,
	"speed": settings.Number(5, 120), "stopMinutes": settings.Number(0, 600), "fuelPrice": settings.Number(0, 1_000_000), "tollKm": settings.Number(0, 100_000), "payPct": settings.Number(0, 100),
	"paperDays": settings.Number(0, 90), "warnDays": settings.Number(0, 365), "lateMinutes": settings.Number(0, 1440), "track": settings.Flag, "goods": settings.Words(0), "troubles": settings.Words(1),
})}}
