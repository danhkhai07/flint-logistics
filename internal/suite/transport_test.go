package suite

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/platform/router"
)

func openCompany(t *testing.T) *shop {
	t.Helper()
	s := &shop{T: t, Suite: openProduct(t, "logistics", memory(t), nil, nil), ids: map[string]string{}}
	s.people([][2]string{{"chu", "owner"}, {"dieu", "dispatcher"}, {"ke", "accountant"}, {"tai", "driver"}, {"khac", "driver"}})
	return s
}

func in(hours float64) string {
	return kernel.Stamp(time.Now().Add(time.Duration(hours * float64(time.Hour))))
}

// yard is a small company: a customer, two trucks, two drivers with an account each.
func (s *shop) yard() (customer, truck, small, driver string) {
	customer = s.ok("dieu", "POST", "/api/customers", M{"name": "Khách A", "term_days": 10})["id"].(string)
	driver = s.ok("dieu", "POST", "/api/drivers", M{"name": "Tài", "user_id": s.ids["tai"]})["id"].(string)
	s.ok("dieu", "POST", "/api/drivers", M{"name": "Khác", "user_id": s.ids["khac"]})
	truck = s.ok("dieu", "POST", "/api/trucks", M{"plate": "51c-1", "kind": "medium", "payload": 8000, "volume": 36, "driver_id": driver, "fuel": 20, "odometer": 1000})["id"].(string)
	small = s.ok("dieu", "POST", "/api/trucks", M{"plate": "51c-2", "kind": "light", "payload": 2000})["id"].(string)
	return
}
func (s *shop) load(customer string, kg float64, over M) string {
	s.Helper()
	return s.ok("dieu", "POST", "/api/orders", with(M{"customer_id": customer, "goods": "Gạo", "weight": kg, "from_id": "hcm", "to_id": "cantho", "pickup_at": in(1), "deliver_by": in(30), "price": 4_000_000, "papers": true}, over))["id"].(string)
}

func TestFromOrderToMoney(t *testing.T) {
	s := openCompany(t)
	customer, truck, small, driver := s.yard()
	a, b := s.load(customer, 3000, M{"cod": 900_000}), s.load(customer, 2500, M{"to_id": "mytho"})

	s.no(400, "Quá tải", "dieu", "POST", "/api/trips", M{"truck_id": small, "driver_id": driver, "start_at": in(.5), "order_ids": L{a, b}})
	try := s.ok("dieu", "GET", "/api/plan/try?truck="+small+"&driver="+driver+"&start="+in(.5)+"&orders="+a+","+b, nil)
	if !strings.Contains(try["refusal"].(string), "Quá tải") || len(try["trucks"].(L)) != 1 {
		t.Fatal(try)
	}
	trip := s.ok("dieu", "POST", "/api/trips", M{"truck_id": truck, "driver_id": driver, "start_at": in(.5), "order_ids": L{a, b}, "advance": 1_000_000})["id"].(string)
	s.no(409, "đã có xe khác", "dieu", "POST", "/api/trips", M{"truck_id": truck, "driver_id": driver, "start_at": in(.5), "order_ids": L{a}})
	s.no(400, "Bỏ đơn khỏi chuyến", "dieu", "POST", "/api/orders/"+a+"/cancel", M{"reason": "x"})

	view := s.ok("dieu", "GET", "/api/trips/"+trip, nil)
	for _, name := range secret {
		if _, seen := view[name]; seen {
			t.Error("a dispatcher sees", name)
		}
	}
	s.same("pay is a tenth of the freight", s.ok("chu", "GET", "/api/trips/"+trip, nil)["pay"], 800_000)

	// the driver sees the trip without prices, somebody else's driver not at all
	mine := s.ok("tai", "GET", "/api/mine", nil)
	if raw := marshal(t, mine); strings.Contains(raw, "4000000") || len(mine["trips"].(L)) != 1 {
		t.Error("what a driver sees:", raw)
	}
	s.no(403, "", "tai", "GET", "/api/trips/"+trip, nil)
	s.no(403, "không phải của bạn", "khac", "POST", "/api/trips/"+trip+"/start", M{})
	s.no(403, "", "tai", "POST", "/api/trips", M{})

	s.ok("tai", "POST", "/api/trips/"+trip+"/start", M{"odometer": 1010})
	stops := func() L { return s.ok("dieu", "GET", "/api/trips/"+trip, nil)["stops"].(L) }
	for i := range 4 {
		x := stops()[i].(M)
		s.ok("tai", "POST", "/api/trips/"+trip+"/arrive", M{"stop_id": x["id"]})
		body := M{"stop_id": x["id"]}
		if x["kind"] == "drop" {
			s.no(400, "người nhận", "tai", "POST", "/api/trips/"+trip+"/stop", body)
			body["receiver"] = "Chị Hoa"
			if x["order_id"] == a {
				body["collected"] = 900_000
			}
		}
		if i == 1 {
			s.no(400, "chưa giao", "tai", "POST", "/api/trips/"+trip+"/finish", M{})
		}
		s.ok("tai", "POST", "/api/trips/"+trip+"/stop", body)
	}
	s.ok("tai", "POST", "/api/trips/"+trip+"/costs", M{"kind": "fuel", "amount": 700_000, "litres": 36})
	s.ok("tai", "POST", "/api/trips/"+trip+"/finish", M{"odometer": 1200})
	done := s.ok("ke", "GET", "/api/trips/"+trip, nil)
	s.same("to hand in", done["balance"].(M)["due"], 1_000_000+900_000-700_000)
	s.same("profit", done["result"].(M)["profit"], 8_000_000-700_000-800_000)
	s.no(403, "", "dieu", "POST", "/api/trips/"+trip+"/settle", M{})
	s.ok("ke", "POST", "/api/trips/"+trip+"/settle", M{})
	s.no(400, "đã quyết toán", "tai", "POST", "/api/trips/"+trip+"/costs", M{"kind": "toll", "amount": 1})
	truckNow := s.list("dieu", "/api/trucks")[0].(M)
	s.same("the clock", truckNow["odometer"], 1200)
	s.same("it stands where the last goods went", truckNow["place_id"], "cantho")

	// papers, bill, money
	s.same("papers", len(s.list("ke", "/api/papers")), 2)
	s.ok("ke", "POST", "/api/papers", M{"order_ids": L{a, b}})
	bill := s.ok("ke", "POST", "/api/bills", M{"customer_id": customer, "order_ids": L{a, b, a}, "tax_rate": 8})["id"].(string)
	d := s.ok("ke", "GET", "/api/bills/"+bill, nil)
	s.same("total less what was collected", d["total"], 8_000_000+640_000-900_000)
	s.no(400, "bảng kê khác", "ke", "POST", "/api/bills", M{"customer_id": customer, "order_ids": L{a}})
	s.no(400, "vào bảng kê", "dieu", "PUT", "/api/orders/"+a, M{})
	s.no(400, "chỉ còn", "ke", "POST", "/api/receipts", M{"bill_id": bill, "amount": 9_000_000, "method": "Tiền mặt"})
	receipt := s.ok("ke", "POST", "/api/receipts", M{"bill_id": bill, "amount": 7_740_000, "method": "Tiền mặt"})["id"].(string)
	s.same("nothing owed", s.list("ke", "/api/customers")[0].(M)["debt"], 0)
	s.no(400, "phiếu thu trước", "ke", "POST", "/api/bills/"+bill+"/cancel", M{})
	s.ok("ke", "POST", "/api/receipts/"+receipt+"/cancel", M{})
	s.ok("ke", "POST", "/api/bills/"+bill+"/cancel", M{})
	s.same("free again", len(s.ok("ke", "GET", "/api/billing", nil)["unbilled"].(L)), 2)
	r := s.ok("chu", "GET", "/api/report", nil)
	s.same("report", r["total"].(M)["profit"], 6_500_000)
	s.same("real thirst", r["trucks"].(L)[0].(M)["used"], 18.9)
}

func TestReplan(t *testing.T) {
	s := openCompany(t)
	customer, truck, small, driver := s.yard()
	a, b := s.load(customer, 1000, nil), s.load(customer, 800, nil)
	body := M{"truck_id": truck, "driver_id": driver, "start_at": in(2), "order_ids": L{a, b}}
	trip := s.ok("dieu", "POST", "/api/trips", body)["id"].(string)
	status := func(id string) any { return s.ok("dieu", "GET", "/api/orders/"+id, nil)["status"] }

	s.ok("dieu", "PUT", "/api/trips/"+trip, with(body, M{"truck_id": small, "order_ids": L{a}}))
	s.same("taken off", status(b), "waiting")
	order := M{"customer_id": customer, "goods": "Gạo", "weight": 2100, "from_id": "hcm", "to_id": "cantho", "pickup_at": in(1), "deliver_by": in(30), "price": 1}
	s.no(400, "Quá tải", "dieu", "PUT", "/api/orders/"+a, order)
	s.ok("dieu", "PUT", "/api/orders/"+a, with(order, M{"weight": 1900, "to_id": "danang"}))
	stops := s.ok("dieu", "GET", "/api/trips/"+trip, nil)["stops"].(L)
	s.same("the trip follows the order", stops[1].(M)["place_id"], "danang")
	s.no(409, "", "dieu", "PUT", "/api/orders/"+a, with(order, M{"rev": 1}))
	s.ok("dieu", "POST", "/api/orders/"+a+"/release", M{})
	s.same("waits again", status(a), "waiting")
	s.same("nothing left to carry", s.ok("dieu", "GET", "/api/trips/"+trip, nil)["status"], "cancelled")

	s.ok("dieu", "PUT", "/api/trucks/"+small, M{"plate": "51c-2", "kind": "light", "payload": 2000, "inspection": "2020-01-01", "active": true})
	s.no(400, "đăng kiểm", "dieu", "POST", "/api/trips", M{"truck_id": small, "driver_id": driver, "start_at": in(1), "order_ids": L{b}})
}

func TestCustomersFollowTheirGoods(t *testing.T) {
	s := openCompany(t)
	customer, _, _, _ := s.yard()
	id := s.load(customer, 1000, nil)
	code := s.ok("dieu", "GET", "/api/orders/"+id, nil)["code"].(string)
	ask := func(path string) (int, string) {
		res, ok := s.Public(context.Background(), &router.Request{Method: "GET", Path: path, Address: "1.2.3.4"})
		if !ok {
			return 0, ""
		}
		return res.Status, marshal(t, res.Body)
	}
	if status, body := ask("/api/track/" + code); status != 200 || !strings.Contains(body, "VC00001") || strings.Contains(body, "4000000") || strings.Contains(body, "Khách A") {
		t.Error(status, body)
	}
	if status, _ := ask("/api/track/khongcoma"); status != 404 {
		t.Error("a made up code gives", status)
	}
	if status, _ := ask("/api/orders"); status != 0 {
		t.Error("orders are not public")
	}
	last := 0
	for range 100 {
		last, _ = ask("/api/track/khongcoma")
	}
	if last != 429 {
		t.Error("codes can be guessed without end")
	}
}

func TestDemo(t *testing.T) {
	seed, err := os.ReadFile("../../configs/logistics/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	s := openProduct(t, "logistics", memory(t), nil, seed)
	t.Log("loaded in", time.Since(start))
	get := func(role, path string) M {
		t.Helper()
		p, err := s.Access.DemoPerson(context.Background(), role)
		if err != nil {
			t.Fatal(err)
		}
		at := time.Now()
		path, query, _ := strings.Cut(path, "?")
		q := &router.Request{Method: "GET", Path: path}
		q.Query, _ = parse(query)
		r := s.Answer(context.Background(), q, p)
		if r.Status != 200 {
			t.Fatalf("%s: %d %v", path, r.Status, r.Body)
		}
		raw := marshal(t, r.Body)
		t.Log(path, len(raw), "bytes", time.Since(at))
		return unmarshal(t, raw)
	}
	live := get("owner", "/api/live")
	counts := live["counts"].(M)
	if counts["running"].(float64) != 7 || counts["ready"].(float64) != 3 || counts["waiting"].(float64) < 8 {
		t.Error(counts)
	}
	for _, x := range live["alerts"].(L) {
		t.Log(x.(M)["kind"], x.(M)["title"], "|", x.(M)["text"])
	}
	for _, x := range live["trips"].(L) {
		v := x.(M)
		t.Log(v["number"], v["plate"], v["status"], v["along"], v["fill"], v["eta"], v["late"], v["trouble"])
	}
	for role, want := range map[string]bool{"accountant": true, "dispatcher": false} { // reminders to collect go to who collects
		if raw := marshal(t, get(role, "/api/live")); strings.Contains(raw, `"kind":"overdue"`) != want || !want && strings.Contains(raw, `"kind":"settle"`) {
			t.Error(role, "is told about debts:", !want)
		}
	}
	if len(get("driver", "/api/mine")["trips"].(L)) == 0 {
		t.Error("the driver of the demo has nothing to do")
	}
	for _, path := range []string{"/api/dispatch", "/api/orders", "/api/billing", "/api/papers", "/api/trucks", "/api/drivers", "/api/customers", "/api/rates", "/api/trips"} {
		get("owner", path)
	}
	r := get("owner", "/api/report")
	t.Log(r["total"], r["before"], r["by_kind"])
	for _, x := range r["trucks"].(L) {
		v := x.(M)
		t.Log(v["label"], v["trips"], v["km"], v["fill"], v["freight"], v["profit"], v["fuel"], v["used"])
	}
	for _, c := range get("owner", "/api/customers")["rows"].(L) {
		v := c.(M)
		t.Log(v["name"], v["debt"], v["overdue"], v["unbilled"], v["ready"], v["papers"])
	}
}

// The sample data is made around the moment a visitor opens it, so it has to work at every hour of every day.
func TestDemoAtAnyHour(t *testing.T) {
	seed, err := os.ReadFile("../../configs/logistics/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		at := time.Date(2027, time.Month(i+1), 1+i*5%28, i*2+1, 7*i%60, 0, 0, time.UTC)
		t.Run(at.Format("02-01 15:04"), func(t *testing.T) {
			t.Parallel()
			s := openProduct(t, "logistics", memory(t), nil, nil)
			s.seed, s.Transport.Now = seed, func() time.Time { return at }
			if err := s.LoadDemo(context.Background()); err != nil {
				t.Fatal(err)
			}
			v, err := s.Transport.Live(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			late := 0
			for _, x := range v.Trips {
				if x.Late > 0 {
					late++
				}
			}
			if v.Counts.Running != 7 || v.Counts.Ready != 3 || late > 4 {
				t.Errorf("%+v, %d late", v.Counts, late)
			}
		})
	}
}

// Without a time of departure the truck leaves so that it reaches the goods when they are ready.
func TestLeavesInTime(t *testing.T) {
	s := openCompany(t)
	customer, truck, _, driver := s.yard()
	far := s.load(customer, 3000, M{"from_id": "cantho", "to_id": "hcm", "pickup_at": in(20), "deliver_by": in(40)})
	near := func(got any, want string, by time.Duration) {
		t.Helper()
		a, _ := time.Parse(time.RFC3339, got.(string))
		b, _ := time.Parse(time.RFC3339, want)
		if a.Sub(b).Abs() > by {
			t.Errorf("got %v, want about %v", got, want)
		}
	}
	trip := s.ok("dieu", "POST", "/api/trips", M{"truck_id": truck, "driver_id": driver, "start_at": "", "order_ids": L{far}})["id"].(string)
	v := s.ok("dieu", "GET", "/api/trips/"+trip, nil)
	near(v["start_at"], in(16.3), time.Hour)
	soon := s.load(customer, 3000, M{"pickup_at": in(-1)})
	try := s.ok("dieu", "GET", "/api/plan/try?truck="+truck+"&driver="+driver+"&start=&orders="+soon, nil)
	end, _ := try["trip"].(M)["start_at"].(string)
	if end < in(0) {
		t.Error("leaves in the past", end)
	}
	s.no(400, "không đúng", "dieu", "POST", "/api/trips", M{"truck_id": truck, "driver_id": driver, "start_at": "mai", "order_ids": L{soon}})
}
