package domain

import "flintsoftware.vn/flint-logistics/internal/kernel"

// TruckKind is the shape of a vehicle, which also picks its picture.
type TruckKind string

var TruckKinds = []TruckKind{"bike", "van", "light", "medium", "heavy", "cold", "container", "flatbed"}

// Truck is a vehicle that carries goods: the company's own, or one of a partner that is hired by the trip.
type Truck struct {
	ID         string    `json:"id"`
	Plate      string    `json:"plate"`
	Kind       TruckKind `json:"kind"`
	Model      string    `json:"model"`
	Payload    float64   `json:"payload"` // kg, as registered
	Volume     float64   `json:"volume"`  // m3
	Partner    string    `json:"partner"` // whose it is; empty for the company's own
	Phone      string    `json:"phone"`   // of the partner
	DriverID   string    `json:"driver_id"`
	Fuel       float64   `json:"fuel"` // litres for 100 km
	Odometer   int64     `json:"odometer"`
	ServiceKM  int64     `json:"service_km"` // between two services
	ServicedAt int64     `json:"serviced_at"`
	Inspection string    `json:"inspection"` // last day of the inspection (đăng kiểm)
	Insurance  string    `json:"insurance"`
	Permit     string    `json:"permit"` // last day of the transport badge (phù hiệu)
	PlaceID    string    `json:"place_id"`
	Active     bool      `json:"active"`
	Note       string    `json:"note"`
	CreatedAt  string    `json:"created_at"`
}

// Hired reports that the truck belongs to a partner.
func (t *Truck) Hired() bool { return t.Partner != "" }

// Paper is a document that runs out.
type Paper struct {
	Kind  string `json:"kind"`
	Until string `json:"until"`
	Left  int    `json:"left"` // days; below zero it has run out
}

func papers(today string, list ...[2]string) []Paper {
	out := []Paper{}
	for _, x := range list {
		if x[1] != "" {
			out = append(out, Paper{x[0], x[1], kernel.DaysBetween(today, x[1])})
		}
	}
	return out
}
func (t *Truck) Papers(today string) []Paper {
	return papers(today, [2]string{"Đăng kiểm", t.Inspection}, [2]string{"Bảo hiểm", t.Insurance}, [2]string{"Phù hiệu", t.Permit})
}

// ServiceLeft is how many km the truck may still run before its next service. ok is false when nobody keeps track.
func (t *Truck) ServiceLeft() (km int64, ok bool) {
	return t.ServicedAt + t.ServiceKM - t.Odometer, t.ServiceKM > 0
}

// Roadworthy refuses a truck that may not be on the road on a day.
func (t *Truck) Roadworthy(day string) error {
	if !t.Active {
		return kernel.Invalid("Xe %s đang ngừng chạy.", t.Plate)
	}
	if t.Inspection != "" && t.Inspection < day {
		return kernel.Invalid("Xe %s hết hạn đăng kiểm, không được chạy.", t.Plate)
	}
	return nil
}

// Driver drives the trucks of the company.
type Driver struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Licence      string `json:"licence"`
	LicenceUntil string `json:"licence_until"`
	UserID       string `json:"user_id"` // the account the driver signs in with
	Active       bool   `json:"active"`
	Note         string `json:"note"`
	CreatedAt    string `json:"created_at"`
}

func (d *Driver) Papers(today string) []Paper {
	return papers(today, [2]string{"Bằng lái", d.LicenceUntil})
}

// Licensed refuses a driver whose licence has run out.
func (d *Driver) Licensed(day string) error {
	if !d.Active {
		return kernel.Invalid("%s đã nghỉ lái.", d.Name)
	}
	if d.LicenceUntil != "" && d.LicenceUntil < day {
		return kernel.Invalid("Bằng lái của %s đã hết hạn.", d.Name)
	}
	return nil
}

// Customer sends goods and pays for it.
type Customer struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Contact   string `json:"contact"`
	Phone     string `json:"phone"`
	PlaceID   string `json:"place_id"`
	Address   string `json:"address"` // where goods are usually fetched
	TaxCode   string `json:"tax_code"`
	TermDays  int    `json:"term_days"`
	Opening   int64  `json:"opening"` // owed from before this program
	Active    bool   `json:"active"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

// PriceUnit is what a price is for.
type PriceUnit string

var PriceUnits = []PriceUnit{"trip", "ton", "m3"}

// Rate is an agreed price for a road. One without a customer is for everybody, one without a kind for every truck.
type Rate struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	FromID     string    `json:"from_id"`
	ToID       string    `json:"to_id"`
	Kind       TruckKind `json:"kind"`
	Unit       PriceUnit `json:"unit"`
	Price      int64     `json:"price"`
	Least      int64     `json:"least"` // the least a small load costs
	CreatedAt  string    `json:"created_at"`
}

// For is what the goods cost at this rate.
func (r Rate) For(weight, volume float64) int64 {
	switch r.Unit {
	case "ton":
		return max(r.Least, kernel.Round(float64(r.Price)*weight/1000))
	case "m3":
		return max(r.Least, kernel.Round(float64(r.Price)*volume))
	}
	return max(r.Least, r.Price)
}

// BestRate picks the price that fits most closely: the customer's own goes first, then one for the kind of truck. As long
// as nobody knows which truck will go, a price for all trucks is better than one for some.
func BestRate(rates []Rate, customer, from, to string, kind TruckKind) *Rate {
	var best *Rate
	score := -1
	for i, r := range rates {
		if r.FromID != from || r.ToID != to || r.CustomerID != "" && r.CustomerID != customer || r.Kind != "" && kind != "" && r.Kind != kind {
			continue
		}
		n := 0
		if r.CustomerID != "" {
			n += 2
		}
		if (r.Kind != "") == (kind != "") {
			n++
		}
		if n > score {
			best, score = &rates[i], n
		}
	}
	return best
}
