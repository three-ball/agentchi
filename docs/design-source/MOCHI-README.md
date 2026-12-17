# Agentchi · Mochi
Mở mochi_demo.html bằng trình duyệt để thử 3–5 phiên, hai nền, hai hướng toast và các nút mẫu. Dữ liệu giả lập, không kết nối SSH. mochi_ui.png là bảng duyệt. preview.gif chạy tuần tự các trạng thái chính.
## Pet
Dải PNG đọc từ trái sang phải, 32×32 px mỗi frame, neo giữa đáy (16,32). Dùng nearest neighbor 2×, 3× hoặc 4×. Vẽ bóng và badge riêng. pet_bulb.png chứa lớp màu đèn cùng vị trí với pet_atlas.png. File JSON theo cấu trúc array của Aseprite được tạo bằng mã. Ưu tiên need > error > working > done > sleep.
Chạy done một lần rồi idle_happy, error một lần rồi error_hold. Wake dẫn sang trạng thái mới, poke trở lại trạng thái trước. Các tag khác lặp. Hover nhìn phải, drag đung đưa đáy thay cho chân rời.
- sleep · 4 frame × 400 ms
- working · 6 frame × 150 ms
- need · 6 frame × 120 ms
- done · 8 frame × 100 ms
- idle_happy · 4 frame × 500 ms
- error · 6 frame × 80 ms
- error_hold · 2 frame × 600 ms
- wake · 4 frame × 100 ms
- drag · 2 frame × 150 ms
- poke · 3 frame × 100 ms
- hover · 2 frame × 300 ms

## Nguồn
pixelbit.aseprite có 7 layer, gồm accessory trống. Chỉ xuất 47 frame đầu cho runtime. Theo chỉ số bắt đầu từ 0, 47 và 48 là need_ask và nod, các frame 49–61 để trống trong tag extra, mỗi trạng thái có tag riêng kết thúc bằng _extra. Xem source/tags.json. Bản phác riêng ở export/sketches.
ui.aseprite dùng mỗi frame cho một mẫu trên canvas 264×64. Cắt góc trên trái theo export/ui/dimensions.json. Tag spinner gom bốn frame xoay. Hai file nguồn được tạo bằng mã và kiểm tra bằng cách giải nén, ghép lại từng layer rồi so với PNG.
## UI
- Badge trắng trên nền trong suốt, dùng CSS mask với màu sleep #8A93A6, working #5B9DFF, need #FFA94D, done #43D18B, error #FF7A7A. badge_working.png là dải 56×14 gồm bốn ô 14×14, mỗi ô 100 ms. Có thêm bốn PNG rời đánh số 0–3.
- Panel 24×24 gồm viền 3 px và bóng 4 px. CSS dùng border: 7px solid transparent và border-image: url(panel_9slice.png) 7 fill stretch. Lát cắt 7 px giữ cả phần góc bóng. Dòng 52 px, kéo ngang row_normal hoặc row_hover. session_preview.png minh hoạ dòng đầu đang hover.
- Toast 264×64 đã có badge. Hậu tố left/right là phía đuôi nhọn. Chữ bắt đầu ở x=51 cho left hoặc 39 cho right, baseline y=24 và 43. Pet ở bên trái dùng left.
- Nút Allow, Deny và chip quick là mẫu cho v1.1/v2. Đặt chữ bằng code, màu trắng khi nghỉ hoặc nhấn, màu #1A1A22 khi hover. Khi nhấn dịch chữ 4 px xuống và sang phải.
- Mochi Grid là font pixel riêng, TTF và WOFF2 theo OFL 1.1. Dùng tiếng Việt chuẩn Unicode NFC, cỡ khuyến nghị 14 px, line-height 20 px. Font không bao phủ mọi hệ chữ, dùng fallback cho tên dự án quốc tế. Nếu hiển thị chuỗi tổ hợp, gọi normalize("NFC") trước.
- Icon app có sáu cỡ. Bản 48 dùng lưới 24 nhân đôi, các cỡ lớn khác dùng lưới 32 nhân nguyên. Tray 22 và 24 có đủ 5 trạng thái. notify_64 dùng vẻ mặt cần chú ý.
## Giấy phép
Đồ hoạ CC0 1.0 theo LICENSE.txt. Font theo export/fonts/OFL.txt.
