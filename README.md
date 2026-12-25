# Flint Logistics

Module vận tải cho nhà xe và công ty giao hàng: **nhận đơn, xếp xe, theo dõi xe trên bản đồ, chi phí từng chuyến, biên bản ký nhận, bảng kê và thu tiền**. Tài xế làm việc trên điện thoại, khách tự xem hàng đang ở đâu qua một link.

Backend **Go**, giao diện **TypeScript** (React), chia theo nghiệp vụ (**Domain-Driven Design**), cài được như ứng dụng (**PWA**).

Demo: https://flint-logistics.pages.dev

## Chạy

Cần Go 1.26 và Node 22 để build. Máy chủ của khách chỉ cần một file `bin/flint`, giao diện nằm sẵn bên trong.

```bash
make            # build giao diện và máy chủ, ra bin/flint
./bin/flint     # http://127.0.0.1:5240, cấu hình configs/logistics
make test       # test Go, kiểm tra kiểu TypeScript
make demo       # bản demo tĩnh cho Cloudflare Pages, ra web/dist-demo
deploy/release.sh   # gói cài đặt cho máy chủ của khách, ra release/
```

Cài lên máy chủ của khách, đăng nhập lần đầu, HTTPS, sao lưu, nâng cấp: xem [docs/HUONG-DAN-CAI-DAT.md](docs/HUONG-DAN-CAI-DAT.md).

| Biến môi trường | Ý nghĩa |
| --- | --- |
| `HOST`, `PORT` | Địa chỉ và cổng (mặc định 127.0.0.1, 5240) |
| `FLINT_CONFIG` | File cấu hình của khách (mặc định `configs/logistics/config.json`) |
| `FLINT_DB` | File SQLite (mặc định `flint.sqlite`) |
| `FLINT_TRUST_PROXY=1` | Khi chạy sau Caddy, Nginx hoặc Cloudflare Tunnel |
| `FLINT_BASE` | Đặt trang ở một đường dẫn con, ví dụ `/van-tai` |
| `FLINT_COOKIE` | Tên cookie đăng nhập. Đặt khác nhau khi nhiều bản chạy chung một địa chỉ |
| `FLINT_BACKUPS`, `FLINT_BACKUP_KEEP` | Thư mục sao lưu và số bản giữ lại (mặc định 14). `off` để tắt |
| `FLINT_BACKUP_HOOK` | Chương trình nhận đường dẫn của mỗi bản sao lưu mới, để chép sang máy khác |
| `FLINT_BACKUP_DAILY=0` | Không tự sao lưu mỗi ngày, khi đã có lịch bên ngoài |
| `FLINT_DEMO=0` | Tắt dữ liệu mẫu |
| `FLINT_FRAME_ANCESTORS` | Các trang được nhúng ứng dụng trong iframe |

Lần đầu mở trang, nhập mã thiết lập mà máy chủ in ra để tạo tài khoản chủ. `flint help` liệt kê các lệnh sao lưu, khôi phục, đặt lại mật khẩu.

`GET /healthz` cho biết máy chủ và dữ liệu có sẵn sàng không.

## Khách mới

```bash
./bin/flint new configs/<khách> --name "Tên công ty" --color "#0f766e"
FLINT_CONFIG=configs/<khách>/config.json ./bin/flint
```

Lệnh này tạo thư mục khách mới từ `configs/logistics` và bỏ dữ liệu của bản mẫu. Sửa tiếp trong `config.json` (cách gọi, đơn vị, tiền tố số phiếu), đặt logo và biểu tượng ứng dụng (`icon-192.png`, `icon-512.png`, `icon-maskable-512.png`) trong `configs/<khách>/public/`. Cấu hình sai thì chương trình báo lỗi ngay lúc mở.

## Một đơn hàng đi qua phần mềm như thế nào

Menu chính đi đúng theo con đường này, mỗi trạm ghi số việc đang chờ.

1. **Đơn hàng.** Chọn khách là có sẵn các tuyến hay đi; giá lấy từ bảng giá cước.
2. **Xếp xe.** Chọn đơn, phần mềm xếp những xe chở được lên trước: đủ tải, đủ khối, gần chỗ lấy, tới kịp giờ. Ghép nhiều đơn vào một chuyến được. Thùng xe trên màn hình đầy lên theo tải thật.
3. **Trên đường.** Bản đồ cho thấy xe đang ở đâu, đơn nào sẽ trễ, xe nào gặp sự cố.
4. **Chứng từ.** Biên bản đã ký còn nằm ở tài xế nào, bao nhiêu ngày.
5. **Thu tiền.** Gom đơn đủ chứng từ vào bảng kê, in ra, thu tiền, theo dõi nợ quá hạn.

Ngoài ra có xe (đăng kiểm, bảo hiểm, bảo dưỡng, dầu trên 100 km), tài xế và quyết toán tạm ứng, xe thuê ngoài, khách hàng, bảng giá, báo cáo lãi theo xe, khách và tuyến.

## Vai trò

Chủ xe, quản lý, điều xe, kế toán, tài xế. Điều xe không thấy lãi và chi phí. Tài xế chỉ thấy chuyến của mình, không thấy giá cước. Sửa quyền và thêm vai trò ở trang Tài khoản. Máy chủ kiểm tra mọi yêu cầu.

## Cấu hình

`config.json` là giá trị ban đầu. Những mục sửa trên trang Cấu hình được lưu trong dữ liệu và thắng file. Các khóa chính trong `fleet`:

| Khóa | Ý nghĩa |
| --- | --- |
| `base` | Bãi xe |
| `speed`, `stopMinutes` | Tốc độ trung bình và thời gian bốc dỡ, để tính giờ tới |
| `fuelPrice`, `tollKm`, `payPct` | Giá dầu, cầu đường mỗi km, lương chuyến theo phần trăm cước, để ước tính lãi trước khi chạy |
| `paperDays`, `warnDays`, `lateMinutes` | Khi nào nhắc biên bản, nhắc giấy tờ xe, và coi là trễ |
| `track` | Cho khách theo dõi đơn qua link |

## Quy tắc nghiệp vụ

- Xe **quá tải** hoặc **hết hạn đăng kiểm** thì không xếp được chuyến, bằng lái hết hạn cũng vậy. Quá khối thì được cảnh báo.
- **Giờ tới** tính cả giờ nghỉ của tài xế: chuyến dài có lái phụ thì chạy được lâu hơn.
- **Lập bảng kê** chỉ với đơn đã giao và đã có biên bản về, nếu đơn cần biên bản.
- **Quyết toán tài xế** là tạm ứng cộng tiền thu hộ, trừ phần tài xế đã chi.
- **Đường đi** giữa các tỉnh nằm sẵn trong phần mềm, là số km gần đúng. Vị trí xe là ước tính theo giờ chạy, và là vị trí thật khi tài xế bật "Gửi vị trí" trên điện thoại.

Chưa có: nối thiết bị GPS trên xe, hóa đơn điện tử, chỉ đường theo từng con phố (nút Chỉ đường mở Google Maps).

## Cấu trúc

```
internal/kernel/            thứ mọi nghiệp vụ dùng chung: lỗi, số, chữ, mã
internal/platform/          hạ tầng: dữ liệu, đánh số, sự kiện, đường dẫn API, máy chủ web, cấu hình
internal/access/            Tài khoản, phân quyền, nhật ký
internal/transport/         Đơn hàng, chuyến, xe, tài xế, chứng từ, bảng kê, thu tiền, báo cáo
internal/suite/             ghép các nghiệp vụ thành một ứng dụng; máy chủ, demo và test đều bắt đầu từ đây
cmd/flint, cmd/demo         máy chủ; và cùng chương trình đó chạy trong trình duyệt
web/src/domains/<tên>/      trang và api.ts của từng nghiệp vụ, trùng tên với bên Go
web/src/products/           menu, giao diện và các trang của sản phẩm
configs/<khách>/            cấu hình, dữ liệu mẫu, logo
```

Mỗi nghiệp vụ gồm `domain/` (quy tắc thuần Go, không biết tới database hay web), `app/` (việc người dùng làm được), `sqlite/` (lưu và đọc) và `module.go` (đường dẫn API, kiểu cho TypeScript).

Quy ước:

1. **Quy tắc nằm trong `domain`.** Giờ tới, tải trọng và lãi của một chuyến được tính ở đó, nên trang nào cũng ra cùng một số.
2. **Nghiệp vụ chỉ ghi bảng của mình.** Cần hỏi nghiệp vụ khác thì qua một interface trong `ports.go`. Báo cáo được đọc chéo bảng, không được ghi.
3. **Một yêu cầu là một transaction**, kể cả khi đi qua nhiều nghiệp vụ: hoặc xong hết, hoặc không có gì thay đổi.
4. **Kiểu dữ liệu viết một lần ở Go.** `make types` sinh `types.gen.ts`; đổi tên trường ở Go mà quên giao diện thì không build được.
5. **Đổi cấu trúc bảng** là thêm một bước vào cuối `Migrations`, không sửa bước cũ.
6. **Lỗi cho người dùng** dùng `kernel.Invalid(...)`; lỗi khác được ghi log và người dùng chỉ thấy câu chung.

## Demo không cần máy chủ

Demo nằm trên hosting tĩnh, nơi máy chủ Go không chạy được. `cmd/demo` biên dịch chính chương trình Go này sang WebAssembly, chạy trong trình duyệt trên SQLite; mỗi người xem có dữ liệu riêng trên máy họ. Nhờ vậy demo luôn đúng như bản bàn giao, không phải viết nghiệp vụ hai lần, và không mở thêm cổng nào ra internet. Tải lần đầu khoảng 2 MB sau khi nén.

## Chừa chỗ cho dự án lớn hơn

- Dữ liệu đứng sau interface `Store` và `Reports`: thêm bản PostgreSQL cạnh `sqlite/` là chạy được nhiều máy chủ, quy tắc nghiệp vụ không đổi. Đăng nhập, đánh số và phần báo cáo cũng cần bản PostgreSQL. Hiện chưa làm.
- Trợ lý AI có thể gọi đúng các hàm trong `app/` như người dùng, nên chịu cùng quy tắc. Hiện chưa làm.

## Giấy phép

Bảo lưu mọi quyền, xem [LICENSE](LICENSE).
