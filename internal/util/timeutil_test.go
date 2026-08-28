package util

import (
	"testing"
	"time"
)

// Test mẫu cho tầng UTIL.
//
// Các hàm ở đây là hàm thuần: cùng đầu vào luôn cho cùng đầu ra, không đụng
// tới repository hay time.Now(). Cách test hiệu quả nhất là bảng case
// (table-driven) với các mốc biên: đầu tháng, cuối tháng, ranh giới cuối tuần,
// ngày lễ, và mốc đổi ngày giữa UTC với giờ Việt Nam.
//
// BA.md §2.1 (múi giờ), §2.3 (lịch làm việc).

// func TestDayKey(t *testing.T) {
// 	tests := []struct {
// 		name  string
// 		input time.Time
// 		want  string
// 	}{
// 		{
// 			name:  "thời điểm sẵn ở giờ Việt Nam",
// 			input: time.Date(2026, time.March, 2, 8, 30, 0, 0, AppLocation),
// 			want:  "2026-03-02",
// 		},
// 		{
// 			name:  "thời điểm UTC được quy đổi sang giờ Việt Nam",
// 			input: time.Date(2026, time.March, 2, 1, 30, 0, 0, time.UTC), // 08:30 giờ VN
// 			want:  "2026-03-02",
// 		},
// 		{
// 			name:  "mốc UTC cuối tháng đã sang ngày mới ở Việt Nam",
// 			input: time.Date(2026, time.August, 31, 23, 0, 0, 0, time.UTC), // 06:00 ngày 01/09 giờ VN
// 			want:  "2026-09-01",
// 		},
// 		{
// 			name:  "nửa đêm giờ Việt Nam vẫn thuộc ngày đó",
// 			input: time.Date(2026, time.March, 2, 0, 0, 0, 0, AppLocation),
// 			want:  "2026-03-02",
// 		},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			if got := DayKey(tc.input); got != tc.want {
// 				t.Errorf("DayKey(%s) = %q; muốn %q", tc.input.Format(time.RFC3339), got, tc.want)
// 			}
// 		})
// 	}
// }

// func TestIsWeekend(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		day  time.Time
// 		want bool
// 	}{
// 		{name: "Thứ Hai", day: time.Date(2026, time.March, 2, 12, 0, 0, 0, AppLocation), want: false},
// 		{name: "Thứ Sáu", day: time.Date(2026, time.March, 6, 12, 0, 0, 0, AppLocation), want: false},
// 		{name: "Thứ Bảy", day: time.Date(2026, time.March, 7, 12, 0, 0, 0, AppLocation), want: true},
// 		{name: "Chủ Nhật", day: time.Date(2026, time.March, 8, 12, 0, 0, 0, AppLocation), want: true},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			if got := IsWeekend(tc.day); got != tc.want {
// 				t.Errorf("IsWeekend(%s) = %v; muốn %v", tc.day.Format(time.DateOnly), got, tc.want)
// 			}
// 		})
// 	}
// }

// func TestIsHoliday(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		day  time.Time
// 		want bool
// 	}{
// 		{name: "Tết Dương lịch", day: time.Date(2026, time.January, 1, 9, 0, 0, 0, AppLocation), want: true},
// 		{name: "ngày đầu kỳ nghỉ Tết Nguyên đán", day: time.Date(2026, time.February, 16, 9, 0, 0, 0, AppLocation), want: true},
// 		{name: "ngày cuối kỳ nghỉ Tết Nguyên đán", day: time.Date(2026, time.February, 20, 9, 0, 0, 0, AppLocation), want: true},
// 		{name: "ngày liền sau kỳ nghỉ Tết không còn là lễ", day: time.Date(2026, time.February, 21, 9, 0, 0, 0, AppLocation), want: false},
// 		{name: "Quốc khánh", day: time.Date(2026, time.September, 2, 9, 0, 0, 0, AppLocation), want: true},
// 		{name: "ngày làm việc bình thường", day: time.Date(2026, time.March, 2, 9, 0, 0, 0, AppLocation), want: false},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			if got := IsHoliday(tc.day); got != tc.want {
// 				t.Errorf("IsHoliday(%s) = %v; muốn %v", tc.day.Format(time.DateOnly), got, tc.want)
// 			}
// 		})
// 	}
// }

// func TestDaysInMonth(t *testing.T) {
// 	tests := []struct {
// 		name  string
// 		year  int
// 		month time.Month
// 		want  int
// 	}{
// 		{name: "tháng 1 có 31 ngày", year: 2026, month: time.January, want: 31},
// 		{name: "tháng 2 năm thường có 28 ngày", year: 2026, month: time.February, want: 28},
// 		{name: "tháng 2 năm nhuận có 29 ngày", year: 2024, month: time.February, want: 29},
// 		{name: "tháng 4 có 30 ngày", year: 2026, month: time.April, want: 30},
// 		{name: "tháng 12 có 31 ngày", year: 2026, month: time.December, want: 31},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			if got := DaysInMonth(tc.year, tc.month); got != tc.want {
// 				t.Errorf("DaysInMonth(%d, %s) = %d; muốn %d", tc.year, tc.month, got, tc.want)
// 			}
// 		})
// 	}
// }

// func TestStartOfDay(t *testing.T) {
// 	got := StartOfDay(time.Date(2026, time.March, 2, 17, 45, 30, 0, AppLocation))
// 	want := time.Date(2026, time.March, 2, 0, 0, 0, 0, AppLocation)
// 	if !got.Equal(want) {
// 		t.Errorf("StartOfDay = %s; muốn %s", got.Format(time.RFC3339), want.Format(time.RFC3339))
// 	}
// }

// func TestParsePeriod(t *testing.T) {
// 	t.Run("kỳ hợp lệ trả về mốc đầu tháng theo giờ Việt Nam", func(t *testing.T) {
// 		got, err := ParsePeriod("2026-03")
// 		if err != nil {
// 			t.Fatalf("ParsePeriod trả lỗi ngoài mong đợi: %v", err)
// 		}
// 		want := time.Date(2026, time.March, 1, 0, 0, 0, 0, AppLocation)
// 		if !got.Equal(want) {
// 			t.Errorf("ParsePeriod = %s; muốn %s", got.Format(time.RFC3339), want.Format(time.RFC3339))
// 		}
// 	})

// 	for _, invalid := range []string{"2026-3", "03-2026", "2026", "2026-03-01", "khong-phai-ky"} {
// 		t.Run("kỳ sai định dạng: "+invalid, func(t *testing.T) {
// 			if _, err := ParsePeriod(invalid); err == nil {
// 				t.Errorf("ParsePeriod(%q) không báo lỗi; muốn có lỗi", invalid)
// 			}
// 		})
// 	}
// }
/////////////////////////////////////////////////////////////////////////////////////////////////////
func TestLoadAppLocation(t *testing.T) {

}
func TestAge(t *testing.T) {
	tests := []struct {
		name string
		dob time.Time
		at time.Time
		want int
	}{
		{name: "đúng ngày sinh nhật", dob: time.Date(2004, time.June, 6, 13, 0, 0, 0, AppLocation), at: time.Date(2026, time.June, 6, 9, 50, 0, 0, AppLocation), want: 22},
		{name: "ngày sinh và ngày tính trùng nhau", dob: time.Date(2026, time.August, 27, 10, 0, 0, 0, AppLocation), at: time.Date(2026, time.August, 27, 10, 0, 0, 0, AppLocation), want: 0},
		{name: "đã qua sinh nhật", dob: time.Date(2004, time.June, 6, 13, 0, 0, 0, AppLocation), at: time.Date(2026, time.August, 27, 10, 0, 0, 0, AppLocation), want: 22},
		{name: "chưa đến sinh nhật", dob: time.Date(2004, time.June, 6, 13, 0, 0, 0, AppLocation), at: time.Date(2026, time.May, 5, 13, 0, 0, 0, AppLocation), want: 21},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Age(tc.dob, tc.at)
			if got != tc.want {
			t.Errorf("Tuổi thực tế trả về %d, tuổi mong muốn %d", got, tc.want)
			}
		})
	}
}
func TestStartOfDay(t *testing.T) {
	tests := []struct {
		name string
		input time.Time
		want time.Time
	}{
		{name: "đúng 00:00", input: time.Date(2026, time.August, 27, 0, 0, 0, 0, AppLocation), want: time.Date(2026, time.August, 27, 0, 0, 0, 0, AppLocation)},
		{name: "giờ AM", input: time.Date(2026, time.August, 27, 9, 30, 0, 0, AppLocation), want: time.Date(2026, time.August, 27, 0, 0, 0, 0, AppLocation)},
		{name: "giờ PM", input: time.Date(2026, time.August, 27, 15, 45, 0, 0, AppLocation), want: time.Date(2026, time.August, 27, 0, 0, 0, 0, AppLocation)},
		{name: "cuối ngày 23:59", input: time.Date(2026, time.August, 27, 23, 59, 0, 0, AppLocation), want: time.Date(2026, time.August, 27, 0, 0, 0, 0, AppLocation)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := StartOfDay(tc.input)
			if got != tc.want {
				t.Errorf("Kết quả thực tế %v, mong muốn %v", got, tc.want)
			}
		})
	}
}
func TestMonthsWorked (t *testing.T) {
	tests := []struct {
		name string
		joinedAt time.Time
		at time.Time
		want int
	}{
		{name: "chưa được 1 tháng", joinedAt: time.Date(2026, time.August, 12, 9, 0, 0, 0, AppLocation), at: time.Date(2026, time.September, 6, 9, 0, 0, 0, AppLocation), want: 0},
		{name: "tròn 1 tháng", joinedAt: time.Date(2026, time.August, 12, 9, 0, 0, 0, AppLocation), at: time.Date(2026, time.September, 12, 9, 0, 0, 0, AppLocation), want: 0},
		{name: "năm nhuận", joinedAt: time.Date(2024, time.January, 31, 8, 30, 0, 0, AppLocation), at: time.Date(2024, time.February, 29, 8, 0, 0, 0, AppLocation), want: 1},
		{name: "năm thường", joinedAt: time.Date(2026, time.January, 31, 9, 0, 0, 0, AppLocation), at: time.Date(2026, time.February, 28, 7, 0, 0, 0, AppLocation), want: 1},
		{name: "hơn 1 tháng", joinedAt: time.Date(2026, time.August, 20, 9, 0, 0, 0, AppLocation), at: time.Date(2026, time.September, 25, 8, 0, 0, 0, AppLocation), want: 1},
		{name: "có tháng 30 ngày", joinedAt: time.Date(2026, time.May, 31, 10, 0, 0, 0, AppLocation), at: time.Date(2026, time.September, 30, 11, 30, 0, 0, AppLocation), want: 4},
		{name: "có tháng 31 ngày", joinedAt: time.Date(2026, time.April, 30, 13, 0, 0, 0, AppLocation), at: time.Date(2026, time.July, 31, 8, 30, 0, 0, AppLocation), want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MonthsWorked(tc.joinedAt, tc.at) 
			if got != tc.want {
				t.Errorf("thực tế %v, mong muốn %v", got, tc.want)
			}
		})
	}
}
func TestDaysInMonth(t *testing.T) {
	tests := []struct {
		name string
		year int
		month time.Month
		want int
	}{
		{name: "năm nhuận", year: 2020, month: time.February, want: 29},
		{name: "năm không nhuân", year: 2026, month: time.February, want: 28},
		{name: "tháng 31 ngày", year: 2026, month: time.January, want: 31},
		{name: "tháng 30 ngày", year: 2026, month: time.June, want: 30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DaysInMonth(tc.year, tc.month)
			if got != tc.want {
				t.Errorf("thực tế %d, mong muốn %d", got, tc.want)
			}
		})
	}
}
func TestWorkingDaysInMonth(t *testing.T) {
	tests := []struct {
		name string
		year int
		month time.Month
		want int
	}{
		{name: "tháng 30 ngày có 8 ngày cuối tuần", year: 2026, month: time.June, want: 22},
		{name: "tháng 31 ngày có 8 ngày cuối tuần", year: 2026, month: time.December, want: 23},
		{name: "tháng 30 ngày có 9 ngày cuối tuần", year: 2026, month: time.November, want: 21},
		{name: "tháng 31 ngày có 9 ngày cuối tuần", year: 2026, month: time.August, want: 22},
		{name: "tháng 30 ngày có 10 ngày cuối tuần", year: 2025, month: time.November, want: 20},
		{name: "tháng 31 ngày có 10 ngày cuối tuần", year: 2025, month: time.August, want: 21},
		{name: "tháng 1", year: 2026, month: time.January, want: 21},
		{name: "tháng 2 năm không nhuận", year: 2026, month: time.February, want: 15},
		{name: "tháng 2 năm nhuận", year: 2024, month: time.February, want: 16},
		{name: "tháng 4 có 2 ngày lễ", year: 2026, month: time.April, want: 21},
		{name: "tháng 5 quốc tế lao động", year: 2026, month: time.May, want: 20},
		{name: "tháng 9 lễ quốc khánh", year: 2026, month: time.September, want: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := WorkingDaysInMonth(tc.year, tc.month)
			if got != tc.want {
				t.Errorf("thực tế %d, mong muốn %d", got, tc.want)
			}
		})
	}
}
func TestParsePeriod(t *testing.T) {
	tests := []struct {
		name string
		input string
		want time.Time
		err bool
	}{
		{name: "1/2026 hợp lệ", input: "2026-01", want: time.Date(2026, time.January, 1, 0, 0, 0, 0, AppLocation), err: false},
		{name: "Tháng không hợp lệ", input: "2025-13", want: time.Time{}, err: true},
		{name: "sai định dạng 2026-3", input: "2026-3", want: time.Time{}, err: true},
		{name: "sai định dạng 2026-03-01", input: "2026-03-01", want: time.Time{}, err: true},
		{name: "thiếu tháng", input: "2026", want: time.Time{}, err: true},
		{name: "thiếu năm", input: "6", want: time.Time{}, err: true},
		{name: "sai định dạng abc", input: "abc", want: time.Time{}, err: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParsePeriod(tc.input)
			if tc.err {
				if err == nil {
					t.Errorf("%v phải có lỗi", tc.input)
				}
				return
			}
			if err != nil {
				t.Errorf("%v không có lỗi %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("thực tế %v, mong muốn %v", got, tc.want)
			}
		})
	}
}
func TestIsWeekend(t *testing.T) {
	tests := []struct {
		name string
		input time.Time
		want bool
	}{
		{name: "Thứ 2", input: time.Date(2026, time.August, 24, 0, 0, 0, 0, AppLocation), want: false},
		{name: "Thứ 5", input: time.Date(2026, time.August, 27, 0, 0, 0, 0, AppLocation), want: false},
		{name: "Thứ 6", input: time.Date(2026, time.August, 28, 0, 0, 0, 0, AppLocation), want: false},
		{name: "Thứ 7", input: time.Date(2026, time.August, 29, 0, 0, 0, 0, AppLocation), want: true},
		{name: "Chủ nhật", input: time.Date(2026, time.August, 30, 0, 0, 0, 0, AppLocation), want: true},
		{name: "Cuối ngày thứ 6", input: time.Date(2026, time.August, 28, 23, 59, 0, 0, AppLocation), want: false},
		{name: "Đầu ngày thứ 2", input: time.Date(2026, time.August, 24, 0, 1, 0, 0, AppLocation), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsWeekend(tc.input) 
			if got != tc.want {
				t.Errorf("Ngày %v = %v, mong muốn %v", tc.input, got, tc.want)
			}
		})
	}
}
func TestIsHoliday(t *testing.T) {
	tests := []struct {
		name string
		day time.Time
		want bool
	}{
		{name: "tết dương lịch", day: time.Date(2026, time.January, 1, 10, 0, 0, 0, AppLocation), want: true},
		{name: "trước tết dương 1 ngày", day: time.Date(2025, time.December, 31, 10, 0, 0, 0, AppLocation), want: false},
		{name: "sau tết dương 1 ngày", day: time.Date(2026, time.January, 2, 10, 0, 0, 0, AppLocation), want: false},
		{name: "ngày đầu tiên tết nguyên đán", day: time.Date(2026, time.February, 16, 10, 0, 0, 0, AppLocation), want: true},
		{name: "ngày giữa tết nguyên đán", day: time.Date(2026, time.February, 18, 10, 0, 0, 0, AppLocation), want: true},
		{name: "ngày cuối tết nguyên đán", day: time.Date(2026, time.February, 20, 10, 0, 0, 0, AppLocation), want: true},
		{name: "sau ngày lê tết nguyên đán 1 ngày", day: time.Date(2026, time.February, 21, 10, 0, 0, 0, AppLocation), want: false},
		{name: "giỗ tổ hùng vương", day: time.Date(2026, time.April, 26, 10, 0, 0, 0, AppLocation), want: true},
		{name: "trước ngày giỗ tổ 1 ngày", day: time.Date(2026, time.April, 25, 10, 0, 0, 0, AppLocation), want: false},
		{name: "sau ngày giỗ tổ 1 ngày", day: time.Date(2026, time.April, 27, 10, 0, 0, 0, AppLocation), want: false},
		{name: "giải phóng miền nam", day: time.Date(2026, time.April, 30, 10, 0, 0, 0, AppLocation), want: true},
		{name: "trước ngày giải phóng miền nam 1 ngày", day: time.Date(2026, time.April, 29, 10, 0, 0, 0, AppLocation), want: false},
		{name: "quốc tế lao động", day: time.Date(2026, time.May, 1, 10, 0, 0, 0, AppLocation), want: true},
		{name: "sau ngày quốc tế lao động 1 ngày", day: time.Date(2026, time.May, 2, 10, 0, 0, 0, AppLocation), want: false},
		{name: "nghỉ bù quốc khánh", day: time.Date(2026, time.September, 1, 10, 0, 0, 0, AppLocation), want: true},
		{name: "quốc khánh", day: time.Date(2026, time.September, 2, 10, 0, 0, 0, AppLocation), want: true},
		{name: "sau ngày quốc khánh 1 ngày", day: time.Date(2026, time.September, 3, 10, 0, 0, 0, AppLocation), want: false},
		{name: "trước ngày quốc khánh 2 ngày", day: time.Date(2026, time.August, 31, 10, 0, 0, 0, AppLocation), want: false},
	}
	for _, tc:= range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsHoliday(tc.day)
			if got != tc.want {
				t.Errorf("Ngày %v = %v, mong muốn %v", tc.day, got, tc.want)
			}
		})
	}
}
func TestMonthKey(t *testing.T) {
	tests := []struct {
		name string
		input time.Time
		want string
	}{
		{name: "Đầu tháng 8 theo giờ VN", input: time.Date(2026, time.August, 1, 10, 0, 0, 0, AppLocation), want: "2026-08"},
		{name: "giữa tháng 8 giờ UTC sang giờ VN", input: time.Date(2026, time.August, 15, 10, 0, 0, 0, time.UTC), want: "2026-08"},
		{name: "cuối tháng 8 giờ UTC đã sáng tháng mới theo giờ VN", input: time.Date(2026, time.August, 31, 23, 0, 0, 0, time.UTC), want: "2026-09"},
		{name: "Nửa đêm theo giờ VN", input: time.Date(2026, time.August, 3, 0, 0, 0, 0, AppLocation), want: "2026-08"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MonthKey(tc.input)
			if got != tc.want {
				t.Errorf("Thực tế %s, mong muốn %s", got, tc.want)
			}
		})
	}
}
func TestDayKey(t *testing.T) {
	tests := []struct {
		name string
		input time.Time
		want string
	}{
		{name: "Đầu tháng 8 theo giờ VN", input: time.Date(2026, time.August, 1, 10, 0, 0, 0, AppLocation), want: "2026-08-01"},
		{name: "giữa tháng 8 giờ UTC sang giờ VN", input: time.Date(2026, time.August, 15, 10, 0, 0, 0, time.UTC), want: "2026-08-15"},
		{name: "cuối tháng 8 giờ UTC đã sáng tháng mới theo giờ VN", input: time.Date(2026, time.August, 31, 23, 0, 0, 0, time.UTC), want: "2026-09-01"},
		{name: "Nửa đêm theo giờ VN", input: time.Date(2026, time.August, 3, 0, 0, 0, 0, AppLocation), want: "2026-08-03"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DayKey(tc.input)
			if got != tc.want {
				t.Errorf("Thực tế %s, mong muốn %s", got, tc.want)
			}
		})
	}
}
