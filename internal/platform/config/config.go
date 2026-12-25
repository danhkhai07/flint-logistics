// Package config reads the one file that makes a copy of Flint belong to a client.
package config

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync/atomic"

	"flintsoftware.vn/flint-logistics/internal/kernel"
)

type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
type Brand struct {
	Name    string `json:"name"`
	Tagline string `json:"tagline"`
	Accent  string `json:"accent"`
	Logo    string `json:"logo"`
}
type Currency struct {
	Code     string `json:"code"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
}
type Config struct {
	Modules          []string          `json:"modules"`
	Brand            Brand             `json:"brand"`
	Currency         Currency          `json:"currency"`
	QuantityDecimals kernel.Precision  `json:"quantityDecimals"`
	UTCOffsetMinutes int               `json:"utcOffsetMinutes"`
	Numbering        map[string]string `json:"numbering"`
	PaymentMethods   []string          `json:"paymentMethods"` // the first one is cash
	TaxRates         []float64         `json:"taxRates"`
	DefaultTaxRate   float64           `json:"defaultTaxRate"`
	TransferMethod   string            `json:"transferMethod"` // the way of paying that shows a QR code
	Transfer         Transfer          `json:"transfer"`
	Demo             Demo              `json:"demo"`
	Roles            []Role            `json:"roles"` // the owner comes first and may do everything
	Company          Company           `json:"company"`
	Fleet            Fleet             `json:"fleet"`
}

// Fleet is how the trucks are run: what a trip is planned and reckoned with.
type Fleet struct {
	Base        string   `json:"base"`        // the place where trucks stand between trips
	Speed       float64  `json:"speed"`       // km in an hour, on the average, stops for traffic included
	StopMinutes float64  `json:"stopMinutes"` // loading or unloading at one place
	FuelPrice   float64  `json:"fuelPrice"`   // for a litre
	TollKM      float64  `json:"tollKm"`      // road tolls for a kilometre, a rough guess for the plan
	PayPct      float64  `json:"payPct"`      // of the freight, for the driver
	PaperDays   float64  `json:"paperDays"`   // signed papers should be back within so many days
	WarnDays    float64  `json:"warnDays"`    // papers of a truck or a driver that run out are told so long ahead
	LateMinutes float64  `json:"lateMinutes"` // this much behind is not yet late
	Track       bool     `json:"track"`       // customers follow their goods through a link
	Goods       []string `json:"goods"`       // kinds of goods to choose from
	Troubles    []string `json:"troubles"`    // what can go wrong on the road, for the driver to pick
}
type Company struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	TaxCode string `json:"taxCode"`
	Bank    string `json:"bank"`
}
type Transfer struct {
	Bin     string `json:"bin"`
	Account string `json:"account"`
	Name    string `json:"name"`
}

// Role is a set of permissions. MaxDiscount is not used by this module; accounts of all Flint modules have it.
type Role struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Can         []string `json:"can"`
	MaxDiscount float64  `json:"maxDiscount"`
}

// Demo says how the sample company is made. The seed is a file next to the configuration.
type Demo struct {
	Enabled bool        `json:"enabled"`
	Seed    string      `json:"seed,omitempty"`
	Local   bool        `json:"local,omitempty"` // set by the browser demo: the data stays on the visitor's device
	Users   [][3]string `json:"users,omitempty"` // username, name and role
}

func (c *Config) Clock() kernel.Clock { return kernel.Clock{OffsetMinutes: c.UTCOffsetMinutes} }

// Has reports whether a module is switched on.
func (c *Config) Has(module string) bool { return slices.Contains(c.Modules, module) }

// Live is the configuration in use. Some of it can be changed on screen while the program runs, so ask for it
// each time instead of keeping it.
type Live struct{ now atomic.Pointer[Config] }

func NewLive(c *Config) *Live { l := &Live{}; l.Set(c); return l }
func (l *Live) Get() *Config  { return l.now.Load() }
func (l *Live) Set(c *Config) { l.now.Store(c) }

// Modules that can be switched on in "modules".
var known = []string{"logistics"}

// Parse reads the file and fills in what a client did not set. A value that cannot work stops the start-up.
func Parse(raw []byte) (*Config, error) {
	c := &Config{
		Modules: []string{"logistics"}, Brand: Brand{Name: "Flint", Accent: "#0b7a75", Logo: "/flint.svg"}, Currency: Currency{"VND", "₫", 0}, QuantityDecimals: 2, UTCOffsetMinutes: 420,
		Numbering:      map[string]string{"order": "VC", "trip": "CX", "bill": "BK", "receipt": "PT", "customer": "KH", "driver": "TX"},
		PaymentMethods: []string{"Tiền mặt", "Chuyển khoản"}, TaxRates: []float64{0, 8, 10}, DefaultTaxRate: 8, TransferMethod: "Chuyển khoản",
		Fleet: Fleet{Base: "hcm", Speed: 48, StopMinutes: 45, FuelPrice: 19_500, TollKM: 1_800, PayPct: 10, PaperDays: 3, WarnDays: 20, LateMinutes: 30, Track: true,
			Goods: []string{"Hàng thùng", "Pallet", "Bao", "Container", "Máy móc", "Hàng lạnh", "Vật liệu xây dựng"}, Troubles: []string{"Kẹt xe", "Xe hỏng", "Khách không nhận", "Hàng hư hỏng", "Sai địa chỉ", "Thiếu giấy tờ"}},
	}
	if err := json.Unmarshal(raw, c); err != nil {
		return nil, fmt.Errorf("configuration: %w", err)
	}
	for _, m := range c.Modules {
		if !slices.Contains(known, m) {
			return nil, fmt.Errorf("configuration: unknown module %q, choose from %v", m, known)
		}
	}
	if len(c.Modules) == 0 {
		return nil, fmt.Errorf("configuration: modules needs at least one entry")
	}
	if c.QuantityDecimals < 0 || c.QuantityDecimals > 4 {
		return nil, fmt.Errorf("configuration: quantityDecimals must be 0 to 4")
	}
	if len(c.PaymentMethods) == 0 || len(c.TaxRates) == 0 {
		return nil, fmt.Errorf("configuration: paymentMethods and taxRates need at least one entry")
	}
	if !(c.Fleet.Speed >= 5) || c.Fleet.StopMinutes < 0 {
		return nil, fmt.Errorf("configuration: fleet needs a speed of 5 km/h or more")
	}
	for _, list := range []*[]string{&c.Fleet.Goods, &c.Fleet.Troubles} { // the web app gets an empty list, never null
		if *list == nil {
			*list = []string{}
		}
	}
	return c, nil
}
