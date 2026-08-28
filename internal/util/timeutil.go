package util

import "time"

// AppLocation là múi giờ làm việc của công ty (Asia/Ho_Chi_Minh, UTC+7).
// Mọi quy tắc nghiệp vụ về "ngày", "tháng", "giờ vào ca" đều tính theo múi giờ
// này, kể cả khi dữ liệu được lưu ở UTC.
//
// Đây là biến gói khởi tạo một lần lúc nạp package, nên mọi nơi trong hệ thống
// dùng chung đúng một *time.Location.
//
// Đối chiếu: BA.md §2.1.
var AppLocation = loadAppLocation()

// loadAppLocation nạp múi giờ từ cơ sở dữ liệu IANA của hệ điều hành.
//
// Nếu máy chạy không có tzdata (hay gặp với container scratch/alpine tối giản),
// LoadLocation sẽ lỗi; khi đó hàm rơi về một múi giờ cố định UTC+7 để hệ thống
// vẫn chạy đúng. Việt Nam không áp dụng giờ mùa hè nên hai cách cho kết quả
// như nhau.
func loadAppLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("ICT", 7*60*60)
	}
	return loc
}

// Holidays2026 là lịch nghỉ lễ chính thức của công ty trong năm 2026.
// Đây là nguồn dữ liệu duy nhất để xác định ngày lễ.
//
// Key là chuỗi ngày dạng YYYY-MM-DD để tra cứu trực tiếp bằng kết quả của
// DayKey; value là tên dịp lễ, hiện chỉ dùng để đọc cho dễ hiểu.
//
// Ngày lễ ảnh hưởng tới ba chỗ: số ngày công chuẩn của tháng, số ngày nghỉ
// phép thực tế, và hệ số lương làm thêm giờ.
//
// Đối chiếu: BA.md §2.3 (bảng lịch nghỉ lễ).
var Holidays2026 = map[string]string{
	"2026-01-01": "Tết Dương lịch",
	"2026-02-16": "Tết Nguyên đán",
	"2026-02-17": "Tết Nguyên đán",
	"2026-02-18": "Tết Nguyên đán",
	"2026-02-19": "Tết Nguyên đán",
	"2026-02-20": "Tết Nguyên đán",
	"2026-04-26": "Giỗ tổ Hùng Vương",
	"2026-04-30": "Ngày Giải phóng miền Nam",
	"2026-05-01": "Quốc tế Lao động",
	"2026-09-01": "Nghỉ bù Quốc khánh",
	"2026-09-02": "Quốc khánh",
}

// DayKey trả về khoá ngày dạng YYYY-MM-DD theo múi giờ công ty.
//
// Bước t.In(AppLocation) là bước then chốt: nó chuyển thời điểm sang hệ quy
// chiếu giờ Việt Nam TRƯỚC khi định dạng, nên một mốc lưu ở UTC vẫn ra đúng
// ngày mà nhân viên cảm nhận. Khoá này được dùng làm khoá tra cứu bản ghi
// chấm công theo ngày và để tra lịch nghỉ lễ.
func DayKey(t time.Time) string {
	return t.In(AppLocation).Format("2006-01-02")
}

// MonthKey trả về khoá kỳ lương dạng YYYY-MM theo múi giờ công ty.
//
// Cài đặt hiện tại: gọi thẳng Format trên giá trị t. Trong Go, Format hiển thị
// thời điểm theo đúng Location đang gắn với giá trị đó — một time.Time mang
// Location UTC sẽ được định dạng theo giờ UTC, một time.Time mang AppLocation
// sẽ được định dạng theo giờ Việt Nam.
//
// Hàm này quyết định một bản ghi thuộc kỳ lương nào, nên nó chi phối cả bảng
// tổng hợp chấm công lẫn tiền OT của phiếu lương. Lưu ý rằng bản ghi chấm công
// được lưu ở UTC (xem AttendanceService.CheckIn).
//
// Đối chiếu: BA.md §2.1 — đặc biệt ví dụ về mốc 2026-08-31T23:00:00Z.
func MonthKey(t time.Time) string {
	return t.Format("2006-01")
}

// IsHoliday cho biết ngày t có phải ngày nghỉ lễ theo lịch công ty hay không.
//
// Quy đổi t về khoá ngày giờ Việt Nam rồi tra vào map Holidays2026. Cú pháp
// `_, ok := map[key]` lấy riêng cờ tồn tại mà không cần quan tâm tên dịp lễ.
func IsHoliday(t time.Time) bool {
	_, ok := Holidays2026[DayKey(t)]
	return ok
}

// IsWeekend cho biết ngày t có rơi vào Thứ Bảy hoặc Chủ Nhật hay không.
//
// Phải đổi sang AppLocation trước khi hỏi Weekday(), vì cùng một thời điểm có
// thể là Thứ Sáu ở UTC nhưng đã là Thứ Bảy ở Việt Nam.
//
// Đối chiếu: BA.md §2.3 — định nghĩa ngày làm việc và ngày cuối tuần.
func IsWeekend(t time.Time) bool {
	wd := t.In(AppLocation).Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// ParsePeriod phân tích chuỗi kỳ lương dạng YYYY-MM thành mốc đầu tháng
// theo múi giờ công ty.
//
// Dùng ParseInLocation thay vì Parse để kết quả gắn sẵn AppLocation; nếu dùng
// Parse thì mốc trả về sẽ mang UTC và lệch 7 tiếng so với đầu tháng thực tế.
//
// Layout "2006-01" chỉ khớp đúng chuỗi bốn chữ số năm, dấu gạch, hai chữ số
// tháng — nên "2026-3" hay "2026-03-01" đều bị coi là sai định dạng. Đây cũng
// là cơ chế xác thực period của tầng service.
func ParsePeriod(period string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01", period, AppLocation)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

// WorkingDaysInMonth trả về số ngày công chuẩn của tháng: các ngày từ
// Thứ Hai đến Thứ Sáu và không phải ngày nghỉ lễ.
//
// Cách chạy: lấy ngày 1 của tháng làm mốc, lặp cộng từng ngày một, dừng ngay
// khi d.Month() không còn là tháng đang xét — nhờ vậy không cần biết tháng có
// 28, 30 hay 31 ngày. Trong vòng lặp, mỗi lệnh `continue` là một điều kiện
// loại trừ; ngày nào không bị loại trừ thì được đếm.
//
// Kết quả của hàm này là mẫu số khi quy lương tháng về đơn giá một ngày công
// và một giờ công, nên nó ảnh hưởng trực tiếp tới khấu trừ nghỉ không lương và
// tiền làm thêm giờ.
//
// Đối chiếu: BA.md §2.3 — định nghĩa ngày làm việc, kèm ví dụ tháng 03/2026.
func WorkingDaysInMonth(year int, month time.Month) int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, AppLocation)
	count := 0
	for d := first; d.Month() == month; d = d.AddDate(0, 0, 1) {
		// Điều kiện loại trừ thứ nhất: cuối tuần.
		if d.Weekday() == time.Sunday {
			continue
		}
		// Điều kiện loại trừ thứ hai: ngày nghỉ lễ.
		if IsHoliday(d) {
			continue
		}
		count++
	}
	return count
}

// DaysInMonth trả về tổng số ngày lịch của tháng.
//
// Thủ thuật: lấy ngày 1 của tháng sau rồi lùi lại một giờ, khi đó con trỏ rơi
// vào 23:00 của ngày cuối cùng tháng này, và .Day() cho ra đúng số ngày.
// Cách này tự động đúng với tháng 2 năm nhuận mà không cần viết luật nhuận.
//
// Khác với WorkingDaysInMonth ở trên: hàm này đếm MỌI ngày lịch, kể cả cuối
// tuần và ngày lễ.
func DaysInMonth(year int, month time.Month) int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, AppLocation)
	return first.AddDate(0, 1, 0).Add(-time.Hour).Day()
}

// Age trả về số tuổi tròn của một người sinh ngày dob tính đến thời điểm at.
//
// Cài đặt hiện tại: quy cả hai mốc về giờ Việt Nam rồi lấy hiệu hai trường
// Year(). Phép trừ này chỉ nhìn vào thành phần năm của mỗi mốc, không xét
// tháng và ngày.
//
// Hàm được gọi khi tạo hồ sơ để chặn nhân viên chưa đủ tuổi lao động.
//
// Đối chiếu: BA.md §2.4 — kèm ví dụ người sinh 01/12/2008 xét tại 26/08/2026.
func Age(dob, at time.Time) int {
	dob = dob.In(AppLocation)
	at = at.In(AppLocation)
	return at.Year() - dob.Year()
}

// MonthsWorked trả về số tháng làm việc tròn tính từ joinedAt đến at.
// Ví dụ: vào làm 2026-01-15, tính đến 2026-03-14 là 1 tháng tròn;
// tính đến 2026-03-15 là 2 tháng tròn.
//
// Cách chạy: đặt con trỏ tại ngày vào làm rồi liên tục cộng thêm một tháng
// bằng AddDate(0, 1, 0), mỗi lần con trỏ vẫn chưa vượt qua mốc at thì tăng
// biến đếm.
//
// Điều cần nắm về AddDate: hàm này cộng vào từng thành phần năm/tháng/ngày rồi
// CHUẨN HOÁ kết quả. Cộng một tháng vào ngày 31/01 cho ra "ngày 31 của tháng
// 2", một ngày không tồn tại, và Go quy nó về đầu tháng 3. Con trỏ sau đó tiếp
// tục đi từ vị trí mới này chứ không quay lại ngày 31.
//
// Kết quả của hàm được dùng cho hai việc: tính quỹ phép năm đầu tiên của người
// vào làm giữa năm, và tính số năm thâm niên để cộng phép.
//
// Đối chiếu: BA.md §2.4 — kèm ví dụ vào làm 31/01/2026.
func MonthsWorked(joinedAt, at time.Time) int {
	joinedAt = joinedAt.In(AppLocation)
	at = at.In(AppLocation)
	// Chưa tới ngày vào làm thì chưa có tháng nào được tính.
	if at.Before(joinedAt) {
		return 0
	}
	months := 0
	cursor := joinedAt
	for {
		cursor = cursor.AddDate(0, 1, 0)
		if cursor.After(at) {
			break
		}
		months++
	}
	return months
}

// StartOfDay trả về 00:00:00 của ngày chứa t theo múi giờ công ty.
//
// Dựng lại một time.Time mới từ ba thành phần năm/tháng/ngày của t (đã quy về
// giờ Việt Nam) và bỏ hết phần giờ, phút, giây, nano.
//
// Dùng để chuẩn hoá trước khi so sánh hai mốc "theo ngày": nhờ vậy 10/03 08:00
// và 10/03 17:00 trở thành cùng một giá trị và so sánh bằng Before/After/Equal
// cho kết quả đúng ý nghĩa ngày.
func StartOfDay(t time.Time) time.Time {
	lt := t.In(AppLocation)
	return time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, AppLocation)
}
