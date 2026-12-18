# Agentchi v0.7 · Mochi / Honey / Jelly
Gói cập nhật bổ sung 27 PNG. Chép gộp thư mục themes vào dự án, giữ 11 dải animation cũ của mỗi theme. File nguồn pixelbit.aseprite chứa cả các frame cũ, bản phác và extra ở nguyên vị trí. Năm tag mới được nối từ frame 62 (đếm từ 0). Mỗi PNG bắt đầu từ frame 0 riêng của dải, không dùng chỉ số tuyệt đối của file nguồn để cắt PNG.
## Thời gian
- hungry lặp 4 × 500 ms. Hiện bubble_food khi rảnh 45 phút trong giờ làm.
- eat chạy một lần 6 × 100 ms rồi chuyển sang idle_happy. Bỏ bong bóng khi bắt đầu ăn.
- doze lặp 4 × 400 ms cùng bubble_zzz khi agent chạy trên 10 phút.
- glasses_drop chạy 6 × 100 ms khi test pass, giữ frame 5. glasses_off chạy 4 × 100 ms khi test fail, xóa lớp phủ khi hết.
## Đặt kính
tags.json là mảng tương thích cấu trúc tag nguồn cũ. frameCount và durationMs là số frame và thời lượng từng frame. repeat bằng 0 là lặp. Dùng glassesOffsets của **tag pet đang phát**, cả khi giữ kính và khi kính đang rơi. Mỗi cặp [dx,dy] tính theo pixel gốc, dương sang phải và xuống dưới. Cập nhật sau mỗi lần đổi frame pet, độc lập với đồng hồ chạy kính. Giữ neo (16,32), cắt lớp phủ trong vùng 32×32, dùng nearest neighbor.
```js
const tag = tags.find(t => t.name === petState)
const [dx, dy] = tag.glassesOffsets[petFrame]
ctx.imageSmoothingEnabled = false
ctx.save()
ctx.beginPath()
ctx.rect(0, 0, 32 * scale, 32 * scale)
ctx.clip()
ctx.drawImage(glassesStrip, glassesFrame * 32, 0, 32, 32,
              dx * scale, dy * scale, 32 * scale, 32 * scale)
ctx.restore()
```
## UI
Bong bóng 18×17 ở 1× phía trên bên phải, tách khỏi pet. Toast 264×64 để trống phần chữ. Đuôi trái dùng x=51, đuôi phải x=39. Baseline y=24 và y=43. Trong ui_v07.aseprite, cắt hai bubble từ (0,0) trên canvas 264×64. Màu đen #000000 có sẵn trong panel Mochi được ghi thêm vào palette.hex của theme để đồng bộ nền và kính. Honey và Jelly dùng màu tối nhất của panel.
## Kiểm tra
File preview.gif mô phỏng ba theme ở 3×. Cột ăn lặp lại chuỗi eat → idle_happy để duyệt. Cột kính minh họa pass → giữ → fail trên working. Bản xem thử không kết nối agent.
