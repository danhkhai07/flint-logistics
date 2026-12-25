package domain

import (
	"strings"
	"testing"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
)

func order(id, from, to string, kg float64) *Order {
	return &Order{ID: id, TripID: "t", Number: "VC" + id, Status: Planned, FromID: from, ToID: to, Weight: kg, Price: 1_000_000, PickupAt: "2026-01-05T00:00:00Z", DeliverBy: "2026-01-09T00:00:00Z"}
}
func journey(from string, payload float64, orders ...*Order) *Journey {
	j := &Journey{Trip: Trip{ID: "t", Status: Ready, FromID: from, DriverID: "d", StartAt: "2026-01-05T00:00:00Z"}, Orders: map[string]*Order{}, Truck: &Truck{Plate: "51C", Payload: payload, Active: true}}
	for _, o := range orders {
		j.Orders[o.ID] = o
	}
	j.Stops = Arrange(from, payload, orders)
	j.Lay(Pace{50, 30})
	return j
}
func steps(j *Journey) string {
	out := []string{}
	for _, s := range j.Stops {
		out = append(out, string(s.Kind)+s.OrderID)
	}
	return strings.Join(out, " ")
}

func TestRoads(t *testing.T) {
	for _, x := range []struct {
		from, to  string
		low, high float64
	}{{"hcm", "hanoi", 1650, 1800}, {"hcm", "danang", 900, 1000}, {"hcm", "cantho", 160, 185}, {"hanoi", "haiphong", 100, 125}, {"hcm", "hcm", InTown, InTown}} {
		km, through := Road(x.from, x.to)
		if km < x.low || km > x.high || through[0] != x.from || through[len(through)-1] != x.to {
			t.Errorf("%s-%s: %v km through %v", x.from, x.to, km, through)
		}
	}
	for _, p := range Places {
		if km, _ := Road("hcm", p.ID); km <= 0 {
			t.Errorf("no road to %s", p.Name)
		}
	}
	if lat, _ := Along([]string{"hcm", "tanan", "mytho"}, 1); lat != PlaceOf("mytho").Lat {
		t.Error("the end of the road is not its last place")
	}
}

func TestArrange(t *testing.T) {
	a, b := order("1", "hcm", "cantho", 3000), order("2", "hcm", "mytho", 2000)
	if got := steps(journey("hcm", 8000, a, b)); got != "pick1 pick2 drop2 drop1" {
		t.Error("drops on the way come first:", got)
	}
	if got := steps(journey("hcm", 4000, a, b)); got != "pick1 drop1 pick2 drop2" && got != "pick2 drop2 pick1 drop1" {
		t.Error("a full truck delivers first:", got)
	}
	j := journey("hcm", 8000, a, b)
	if kg, _ := j.Heaviest(); kg != 5000 {
		t.Error("heaviest", kg)
	}
	ids := []string{j.Stops[2].ID, j.Stops[0].ID, j.Stops[1].ID, j.Stops[3].ID}
	if err := j.Reorder(ids); err == nil {
		t.Error("goods cannot be handed over before they are fetched")
	}
	j.Truck.Payload = 4500
	if err := j.Fits(); err == nil {
		t.Error("too much weight has to be refused")
	}
}

func TestRest(t *testing.T) {
	alone, two := journey("hcm", 9000, order("1", "hcm", "danang", 5000)), journey("hcm", 9000, order("1", "hcm", "danang", 5000))
	two.SecondID = "e"
	two.Lay(Pace{50, 30})
	hours := func(j *Journey) float64 { return moment(j.EndAt).Sub(moment(j.StartAt)).Hours() }
	if a, b := hours(alone), hours(two); a-b < 6 || b < 19 || b > 24 {
		t.Errorf("alone %.1f h, two %.1f h", a, b)
	}
}

func TestOnTheRoad(t *testing.T) {
	j := journey("hcm", 9000, order("1", "hcm", "cantho", 5000))
	j.Orders["1"].COD = 500
	pick, drop := j.Stops[0].ID, j.Stops[1].ID
	if err := j.Complete(pick, "2026-01-05T01:00:00Z", Handing{}); err == nil {
		t.Error("nothing is loaded before the trip has started")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(j.Depart("2026-01-05T00:10:00Z", 1000))
	if err := j.Complete(drop, "2026-01-05T01:00:00Z", Handing{Receiver: "A"}); err == nil {
		t.Error("goods that are not on the truck cannot be handed over")
	}
	must(j.Complete(pick, "2026-01-05T01:00:00Z", Handing{}))
	at, share := j.Where(Pace{50, 30}, time.Date(2026, 1, 5, 2, 45, 0, 0, time.UTC))
	if at != 1 || share < .4 || share > .6 {
		t.Errorf("half way: %d %.2f", at, share)
	}
	if _, share := j.Where(Pace{50, 30}, time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)); share >= 1 {
		t.Error("nobody has said that it has arrived")
	}
	if got := j.Expect(Pace{50, 30}, time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC))[1]; got < "2026-01-06" {
		t.Error("what has not happened lies ahead:", got)
	}
	if err := j.Close("2026-01-05T09:00:00Z", 0); err == nil {
		t.Error("a trip with goods on it is not over")
	}
	if err := j.Complete(drop, "2026-01-05T08:00:00Z", Handing{Receiver: "A", Collected: 501}); err == nil {
		t.Error("more was collected than asked for")
	}
	must(j.Complete(drop, "2026-01-05T08:00:00Z", Handing{Receiver: "A", Collected: 500}))
	if err := j.Close("2026-01-05T09:00:00Z", 900); err == nil {
		t.Error("the clock of a truck does not run back")
	}
	must(j.Close("2026-01-05T09:00:00Z", 1180))
	j.Advance, j.Pay = 1000, 100
	costs := []Cost{{Amount: 700, ByDriver: true}, {Amount: 200}}
	if b := j.Balance(costs); b.Due != 800 {
		t.Error("balance", b)
	}
	if r := j.Result(costs); r.Profit != 1_000_000-900-100 {
		t.Error("result", r)
	}
}

func TestRates(t *testing.T) {
	rates := []Rate{{ID: "all", FromID: "a", ToID: "b", Unit: "trip", Price: 10}, {ID: "heavy", FromID: "a", ToID: "b", Kind: "heavy", Unit: "trip", Price: 20}, {ID: "own", CustomerID: "c", FromID: "a", ToID: "b", Unit: "ton", Price: 100, Least: 250}}
	for _, x := range [][3]string{{"c", "heavy", "own"}, {"d", "heavy", "heavy"}, {"d", "van", "all"}, {"d", "", "all"}} {
		if got := BestRate(rates, x[0], "a", "b", TruckKind(x[1])); got == nil || got.ID != x[2] {
			t.Errorf("%v: %v", x, got)
		}
	}
	if BestRate(rates, "c", "b", "a", "") != nil {
		t.Error("the way back has a price of its own")
	}
	if rates[2].For(2000, 0) != 250 || rates[2].For(3000, 0) != 300 {
		t.Error("the least a load costs")
	}
}

func TestBill(t *testing.T) {
	day := "2026-01-31T18:30:00Z" // already February in Vietnam
	done := func(id string, collected int64) *Order {
		o := order(id, "hcm", "cantho", 1)
		o.Status, o.CustomerID, o.DeliveredAt, o.Collected = Delivered, "c", &day, collected
		return o
	}
	b := Bill{CustomerID: "c", TaxRate: 8}
	if err := b.Fill([]*Order{done("1", 300_000), done("2", 0)}, kernel.Clock{OffsetMinutes: 420}); err != nil {
		t.Fatal(err)
	}
	if b.Freight != 2_000_000 || b.Tax != 160_000 || b.COD != 300_000 || b.Total != 1_860_000 || b.FromDay != "2026-02-01" {
		t.Errorf("%+v", b)
	}
	twice := done("3", 0)
	twice.BillID = "other"
	if err := (&Bill{CustomerID: "c"}).Fill([]*Order{twice}, kernel.Clock{}); err == nil {
		t.Error("an order is billed once")
	}
}
