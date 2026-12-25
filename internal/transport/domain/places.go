package domain

import (
	"container/heap"
	"math"
	"slices"
	"sync"
)

// Place is a town that goods go from and to. Its position is that of the centre; the exact address is written on the order.
type Place struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
	Hint string  `json:"hint"` // other words people search with
}

// Places from south to north. The ids stay for life: orders and prices are stored with them.
var Places = []Place{
	{"camau", "Cà Mau", 9.177, 105.150, "Năm Căn"}, {"baclieu", "Bạc Liêu", 9.294, 105.724, "Giá Rai"}, {"soctrang", "Sóc Trăng", 9.603, 105.974, ""}, {"rachgia", "Rạch Giá", 10.012, 105.081, "Kiên Giang"},
	{"hatien", "Hà Tiên", 10.383, 104.488, "Kiên Giang"}, {"cantho", "Cần Thơ", 10.034, 105.770, "Cái Răng, Ninh Kiều, Hậu Giang"}, {"travinh", "Trà Vinh", 9.935, 106.345, ""}, {"vinhlong", "Vĩnh Long", 10.254, 105.972, ""},
	{"longxuyen", "Long Xuyên", 10.386, 105.435, "An Giang, Châu Đốc"}, {"caolanh", "Cao Lãnh", 10.456, 105.633, "Đồng Tháp, Sa Đéc"}, {"mytho", "Mỹ Tho", 10.360, 106.360, "Tiền Giang, Cai Lậy"}, {"bentre", "Bến Tre", 10.241, 106.376, ""},
	{"tanan", "Tân An", 10.536, 106.413, "Long An, Bến Lức, Đức Hòa"}, {"hcm", "TP.HCM", 10.776, 106.700, "Sài Gòn, Cát Lái, Tân Bình, Bình Tân, Củ Chi"}, {"thuduc", "Thủ Đức", 10.850, 106.772, "Hồ Chí Minh, Cát Lái, Linh Trung"}, {"binhduong", "Thủ Dầu Một", 10.981, 106.652, "Bình Dương, Thuận An, Dĩ An, Bến Cát"},
	{"tayninh", "Tây Ninh", 11.310, 106.098, "Trảng Bàng, Mộc Bài"}, {"dongxoai", "Đồng Xoài", 11.535, 106.892, "Bình Phước, Chơn Thành"}, {"bienhoa", "Biên Hòa", 10.957, 106.843, "Đồng Nai, Amata, Long Thành"}, {"vungtau", "Vũng Tàu", 10.411, 107.137, "Bà Rịa, Cái Mép, Phú Mỹ"},
	{"phanthiet", "Phan Thiết", 10.933, 108.100, "Bình Thuận"}, {"baoloc", "Bảo Lộc", 11.548, 107.808, "Lâm Đồng"}, {"dalat", "Đà Lạt", 11.940, 108.458, "Lâm Đồng, Đức Trọng"}, {"gianghia", "Gia Nghĩa", 12.004, 107.690, "Đắk Nông"},
	{"buonmathuot", "Buôn Ma Thuột", 12.667, 108.038, "Đắk Lắk"}, {"phanrang", "Phan Rang", 11.565, 108.988, "Ninh Thuận"}, {"nhatrang", "Nha Trang", 12.239, 109.197, "Khánh Hòa, Cam Ranh"}, {"tuyhoa", "Tuy Hòa", 13.095, 109.320, "Phú Yên"},
	{"quynhon", "Quy Nhơn", 13.776, 109.224, "Bình Định"}, {"pleiku", "Pleiku", 13.983, 108.000, "Gia Lai"}, {"kontum", "Kon Tum", 14.350, 108.000, ""}, {"quangngai", "Quảng Ngãi", 15.121, 108.804, "Dung Quất"},
	{"tamky", "Tam Kỳ", 15.573, 108.474, "Quảng Nam, Chu Lai"}, {"danang", "Đà Nẵng", 16.054, 108.202, "Hòa Khánh, Tiên Sa, Hội An"}, {"hue", "Huế", 16.463, 107.590, "Thừa Thiên Huế"}, {"dongha", "Đông Hà", 16.816, 107.100, "Quảng Trị, Lao Bảo"},
	{"donghoi", "Đồng Hới", 17.468, 106.622, "Quảng Bình"}, {"hatinh", "Hà Tĩnh", 18.343, 105.906, "Vũng Áng"}, {"vinh", "Vinh", 18.679, 105.681, "Nghệ An"}, {"thanhhoa", "Thanh Hóa", 19.807, 105.776, "Nghi Sơn"},
	{"ninhbinh", "Ninh Bình", 20.251, 105.975, "Hà Nam, Phủ Lý"}, {"namdinh", "Nam Định", 20.434, 106.177, ""}, {"thaibinh", "Thái Bình", 20.450, 106.336, ""}, {"hanoi", "Hà Nội", 21.028, 105.834, "Thường Tín, Đông Anh, Gia Lâm"},
	{"hungyen", "Hưng Yên", 20.852, 106.016, "Phố Nối, Mỹ Hào"}, {"haiduong", "Hải Dương", 20.940, 106.333, ""}, {"haiphong", "Hải Phòng", 20.845, 106.688, "Đình Vũ, Lạch Huyện"}, {"halong", "Hạ Long", 20.951, 107.080, "Quảng Ninh, Cẩm Phả"},
	{"mongcai", "Móng Cái", 21.525, 107.966, "Quảng Ninh"}, {"bacninh", "Bắc Ninh", 21.186, 106.076, "Quế Võ, Yên Phong, Từ Sơn"}, {"bacgiang", "Bắc Giang", 21.273, 106.195, "Vân Trung, Quang Châu"}, {"langson", "Lạng Sơn", 21.853, 106.761, "Tân Thanh, Hữu Nghị"},
	{"thainguyen", "Thái Nguyên", 21.594, 105.848, "Phổ Yên"}, {"caobang", "Cao Bằng", 22.666, 106.258, ""}, {"vinhyen", "Vĩnh Yên", 21.309, 105.605, "Vĩnh Phúc"}, {"viettri", "Việt Trì", 21.323, 105.402, "Phú Thọ"},
	{"hoabinh", "Hòa Bình", 20.817, 105.338, ""}, {"tuyenquang", "Tuyên Quang", 21.823, 105.214, ""}, {"hagiang", "Hà Giang", 22.823, 104.984, ""}, {"yenbai", "Yên Bái", 21.705, 104.870, ""},
	{"laocai", "Lào Cai", 22.486, 103.971, "Sa Pa"}, {"sonla", "Sơn La", 21.328, 103.914, "Mộc Châu"}, {"dienbien", "Điện Biên", 21.386, 103.017, ""}, {"laichau", "Lai Châu", 22.396, 103.458, ""},
}

// roads are the main roads between neighbouring towns, with their length in km.
var roads = []struct {
	a, b string
	km   float64
}{
	{"camau", "baclieu", 67}, {"baclieu", "soctrang", 50}, {"soctrang", "cantho", 62}, {"camau", "rachgia", 120}, {"rachgia", "hatien", 92}, {"rachgia", "longxuyen", 66}, {"hatien", "longxuyen", 130}, {"rachgia", "cantho", 105},
	{"cantho", "vinhlong", 38}, {"cantho", "longxuyen", 62}, {"longxuyen", "caolanh", 42}, {"caolanh", "mytho", 88}, {"caolanh", "vinhlong", 52}, {"vinhlong", "travinh", 62}, {"vinhlong", "mytho", 66}, {"mytho", "bentre", 16}, {"bentre", "travinh", 58}, {"soctrang", "travinh", 72},
	{"mytho", "tanan", 25}, {"tanan", "hcm", 47}, {"tanan", "tayninh", 98}, {"hcm", "thuduc", 14}, {"hcm", "binhduong", 30}, {"hcm", "tayninh", 99}, {"thuduc", "binhduong", 24}, {"thuduc", "bienhoa", 17}, {"binhduong", "bienhoa", 27},
	{"binhduong", "tayninh", 78}, {"binhduong", "dongxoai", 78}, {"bienhoa", "vungtau", 88}, {"thuduc", "vungtau", 84}, {"bienhoa", "phanthiet", 160}, {"bienhoa", "baoloc", 158}, {"vungtau", "phanthiet", 150}, {"baoloc", "dalat", 110},
	{"dongxoai", "gianghia", 118}, {"gianghia", "buonmathuot", 122}, {"gianghia", "baoloc", 108}, {"phanthiet", "dalat", 158}, {"phanthiet", "phanrang", 146}, {"phanrang", "dalat", 108}, {"phanrang", "nhatrang", 105}, {"nhatrang", "dalat", 136},
	{"nhatrang", "buonmathuot", 188}, {"nhatrang", "tuyhoa", 122}, {"tuyhoa", "buonmathuot", 178}, {"tuyhoa", "quynhon", 98}, {"quynhon", "pleiku", 162}, {"buonmathuot", "pleiku", 182}, {"pleiku", "kontum", 47}, {"quynhon", "quangngai", 174},
	{"kontum", "quangngai", 198}, {"kontum", "danang", 290}, {"quangngai", "tamky", 70}, {"tamky", "danang", 68}, {"danang", "hue", 100}, {"hue", "dongha", 72}, {"dongha", "donghoi", 98}, {"donghoi", "hatinh", 148},
	{"hatinh", "vinh", 50}, {"vinh", "thanhhoa", 139}, {"thanhhoa", "ninhbinh", 60}, {"thanhhoa", "hoabinh", 142}, {"ninhbinh", "hanoi", 93}, {"ninhbinh", "namdinh", 29}, {"namdinh", "thaibinh", 20}, {"thaibinh", "haiphong", 70},
	{"thaibinh", "hungyen", 58}, {"hungyen", "hanoi", 36}, {"hungyen", "haiduong", 36}, {"hanoi", "haiduong", 58}, {"haiduong", "haiphong", 46}, {"hanoi", "haiphong", 118}, {"haiphong", "halong", 48}, {"halong", "mongcai", 172},
	{"haiduong", "halong", 90}, {"hanoi", "bacninh", 31}, {"bacninh", "bacgiang", 21}, {"bacninh", "haiduong", 52}, {"bacgiang", "langson", 100}, {"langson", "mongcai", 182}, {"langson", "caobang", 122}, {"bacninh", "halong", 122},
	{"hanoi", "thainguyen", 74}, {"thainguyen", "caobang", 202}, {"thainguyen", "tuyenquang", 82}, {"thainguyen", "bacgiang", 62}, {"hanoi", "vinhyen", 52}, {"vinhyen", "viettri", 24}, {"viettri", "tuyenquang", 80}, {"tuyenquang", "hagiang", 154},
	{"viettri", "yenbai", 92}, {"yenbai", "laocai", 162}, {"laocai", "laichau", 104}, {"hanoi", "hoabinh", 74}, {"hoabinh", "sonla", 232}, {"sonla", "dienbien", 154}, {"dienbien", "laichau", 198}, {"yenbai", "tuyenquang", 58},
}

// hills are roads a loaded truck rather goes around: passes, ferries, narrow bends. They count as longer when the way is
// chosen, not when it is measured.
var hills = [][2]string{
	{"dongxoai", "gianghia"}, {"gianghia", "buonmathuot"}, {"gianghia", "baoloc"}, {"phanthiet", "dalat"}, {"phanrang", "dalat"}, {"nhatrang", "dalat"},
	{"nhatrang", "buonmathuot"}, {"tuyhoa", "buonmathuot"}, {"quynhon", "pleiku"}, {"kontum", "quangngai"}, {"kontum", "danang"}, {"buonmathuot", "pleiku"},
	{"pleiku", "kontum"}, {"baoloc", "dalat"}, {"thanhhoa", "hoabinh"}, {"langson", "mongcai"}, {"langson", "caobang"}, {"thainguyen", "caobang"},
	{"tuyenquang", "hagiang"}, {"laocai", "laichau"}, {"hoabinh", "sonla"}, {"sonla", "dienbien"}, {"dienbien", "laichau"}, {"bentre", "travinh"},
	{"soctrang", "travinh"},
}

const hillFactor = 1.35

// InTown is the distance that is reckoned when goods stay in the same town.
const InTown = 18.0

type edge struct {
	to       int
	km, cost float64
}

var placeAt = map[string]int{}
var network = func() [][]edge {
	for i, p := range Places {
		placeAt[p.ID] = i
	}
	out := make([][]edge, len(Places))
	for _, r := range roads {
		a, b := placeAt[r.a], placeAt[r.b]
		cost := r.km
		if slices.Contains(hills, [2]string{r.a, r.b}) {
			cost *= hillFactor
		}
		out[a], out[b] = append(out[a], edge{b, r.km, cost}), append(out[b], edge{a, r.km, cost})
	}
	return out
}()

// PlaceOf finds a place, or nil.
func PlaceOf(id string) *Place {
	if i, ok := placeAt[id]; ok {
		return &Places[i]
	}
	return nil
}

type reached struct {
	at   int
	cost float64
}
type frontier []reached

func (f frontier) Len() int           { return len(f) }
func (f frontier) Less(i, j int) bool { return f[i].cost < f[j].cost }
func (f frontier) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }
func (f *frontier) Push(x any)        { *f = append(*f, x.(reached)) }
func (f *frontier) Pop() any          { old := *f; x := old[len(old)-1]; *f = old[:len(old)-1]; return x }

type way struct {
	km      float64
	through []string
}

// ways keeps what was worked out. There are only so many pairs of places.
var ways sync.Map

// Road is the shortest way between two places: its length, and the places it passes, both ends included. Nobody may
// change the list.
func Road(from, to string) (km float64, through []string) {
	key := [2]string{from, to}
	if w, ok := ways.Load(key); ok {
		return w.(way).km, w.(way).through
	}
	if km, through = road(from, to); through != nil { // only of places that exist
		ways.Store(key, way{km, through})
	}
	return km, through
}

func road(from, to string) (km float64, through []string) {
	a, okA := placeAt[from]
	b, okB := placeAt[to]
	if !okA || !okB {
		return 0, nil
	}
	if a == b {
		return InTown, []string{from}
	}
	best, before := make([]float64, len(Places)), make([]int, len(Places))
	for i := range best {
		best[i], before[i] = math.Inf(1), -1
	}
	best[a] = 0
	open := &frontier{{a, 0}}
	for open.Len() > 0 {
		x := heap.Pop(open).(reached)
		if x.at == b {
			break
		}
		if x.cost > best[x.at] {
			continue
		}
		for _, e := range network[x.at] {
			if cost := x.cost + e.cost; cost < best[e.to] {
				best[e.to], before[e.to] = cost, x.at
				heap.Push(open, reached{e.to, cost})
			}
		}
	}
	for at := b; at >= 0; at = before[at] {
		through = append(through, Places[at].ID)
	}
	slices.Reverse(through)
	return LengthOf(through), through
}

// Roads are the pairs of places that lie next to each other.
func Roads() [][]string {
	out := [][]string{}
	for a, next := range network {
		for _, e := range next {
			if a < e.to {
				out = append(out, []string{Places[a].ID, Places[e.to].ID})
			}
		}
	}
	return out
}

// LengthOf adds up the roads between places that lie next to each other.
func LengthOf(through []string) (km float64) {
	for i := range len(through) - 1 {
		km += between(through[i], through[i+1])
	}
	return km
}
func between(from, to string) float64 {
	for _, e := range network[placeAt[from]] {
		if e.to == placeAt[to] {
			return e.km
		}
	}
	return 0
}

// Along is the point that lies a share of the way down a road: 0 is the start, 1 the end.
func Along(through []string, share float64) (lat, lng float64) {
	if len(through) == 0 {
		return 0, 0
	}
	first := PlaceOf(through[0])
	if len(through) == 1 {
		return first.Lat, first.Lng
	}
	total := LengthOf(through)
	left := total * min(1, max(0, share))
	for i := range len(through) - 1 {
		km := between(through[i], through[i+1])
		if left <= km && km > 0 {
			a, b := PlaceOf(through[i]), PlaceOf(through[i+1])
			return a.Lat + (b.Lat-a.Lat)*left/km, a.Lng + (b.Lng-a.Lng)*left/km
		}
		left -= km
	}
	last := PlaceOf(through[len(through)-1])
	return last.Lat, last.Lng
}
