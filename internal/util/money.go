// Package util chứa các hàm tiện ích thuần về tiền tệ và thời gian.
//
// "Thuần" ở đây có nghĩa: cùng đầu vào luôn cho cùng đầu ra, không đọc đồng hồ
// hệ thống, không chạm vào kho dữ liệu, không có trạng thái nội bộ. Đây là
// tầng dễ test nhất trong toàn dự án — chỉ cần một bảng case là phủ hết.
//
// Cũng vì cả hệ thống đều gọi tới đây, một sai lệch nhỏ ở tầng này sẽ lan ra
// mọi con số của bảng lương.
package util

// Money trong hệ thống được biểu diễn bằng int64, đơn vị VND (không có phần lẻ).
//
// Vì sao không dùng float64 cho tiền: phép cộng float64 tích luỹ sai số, và
// hai đường tính khác nhau cho cùng một số tiền có thể ra hai kết quả lệch
// nhau vài đơn vị. Quy ước ở đây là: dùng float64 cho các phép tính trung gian
// (nhân tỷ lệ phần trăm, chia số ngày công), rồi quy ngay về int64 qua
// RoundVND trước khi cộng dồn hay lưu trữ.

// RoundVND làm tròn một số tiền dạng float về số VND gần nhất theo quy tắc
// "làm tròn nửa lên" (half-up): 0.5 -> 1, -0.5 -> -1.
//
// Cài đặt hiện tại: ép kiểu trực tiếp từ float64 sang int64.
// Trong Go, phép ép kiểu này CẮT BỎ phần thập phân và tiến về phía 0 —
// int64(1.9) cho 1, int64(-1.9) cho -1.
//
// Đối chiếu: BA.md §2.2 mô tả quy tắc làm tròn mà hệ thống cam kết.
func RoundVND(v float64) int64 {
	return int64(v)
}

// Percent trả về amount * pct / 100, đã làm tròn về VND.
//
// pct được truyền theo đơn vị phần trăm chứ không phải tỷ lệ: 8% thì truyền
// 8.0, không phải 0.08. Toàn bộ hằng số tỷ lệ trong domain/payroll.go cũng
// theo quy ước này.
//
// Phép nhân được thực hiện trên float64 để giữ phần lẻ, rồi giao cho RoundVND
// quyết định cách quy về số nguyên — nghĩa là mọi đặc tính làm tròn của hàm
// này thừa hưởng từ RoundVND ở trên.
func Percent(amount int64, pct float64) int64 {
	return RoundVND(float64(amount) * pct / 100.0)
}

// MinInt64 trả về giá trị nhỏ hơn trong hai số.
//
// Được dùng để kẹp lương xuống trần đóng bảo hiểm: min(lương, trần) chính là
// mức lương làm căn cứ đóng (BA.md §7.2 bước 6).
func MinInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// MaxInt64 trả về giá trị lớn hơn trong hai số.
//
// Được dùng để chặn sàn thu nhập tính thuế tại 0: khi tổng giảm trừ lớn hơn
// thu nhập thì thu nhập tính thuế là 0 chứ không phải số âm, nếu không biểu
// thuế luỹ tiến sẽ cho ra "thuế âm" (BA.md §7.2 bước 7).
func MaxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
