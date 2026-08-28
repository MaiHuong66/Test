package util

import "testing"

// BA.md §2.2 — Mọi số tiền là int64, đơn vị VND.
// Khi một phép tính cho ra số lẻ, kết quả phải được LÀM TRÒN NỬA LÊN (half-up)
// về VND gần nhất: 1.5 -> 2, 2.4 -> 2, -1.5 -> -2.
// func TestRoundVND(t *testing.T) {
// 	tests := []struct {
// 		name  string
// 		input float64
// 		want  int64
// 	}{
// 		{name: "số nguyên giữ nguyên", input: 100, want: 100},
// 		{name: "số 0", input: 0, want: 0},
// 		{name: "phần lẻ nhỏ hơn nửa thì làm tròn xuống", input: 2.4, want: 2},
// 		{name: "phần lẻ đúng nửa thì làm tròn lên", input: 1.5, want: 2},
// 		{name: "phần lẻ lớn hơn nửa thì làm tròn lên", input: 2.6, want: 3},
// 		{name: "sát dưới mốc nửa", input: 2.499999, want: 2},
// 		{name: "sát trên mốc nửa", input: 2.500001, want: 3},
// 		{name: "số âm phần lẻ nhỏ hơn nửa", input: -2.4, want: -2},
// 		{name: "số âm đúng nửa thì làm tròn ra xa 0", input: -1.5, want: -2},
// 		{name: "số âm phần lẻ lớn hơn nửa", input: -2.6, want: -3},
// 		{name: "đơn giá giờ công 20tr / (22 ngày x 8 giờ)", input: 20_000_000.0 / 176.0, want: 113_636},
// 		{name: "khấu trừ 20tr / 22 ngày x 2 ngày", input: 20_000_000.0 / 22.0 * 2, want: 1_818_182},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			got := RoundVND(tc.input)
// 			if got != tc.want {
// 				t.Errorf("RoundVND(%v) = %d; muốn %d", tc.input, got, tc.want)
// 			}
// 		})
// 	}
// }

// // Percent dùng chung quy tắc làm tròn của RoundVND, nên phải làm tròn nửa lên.
// func TestPercent(t *testing.T) {
// 	tests := []struct {
// 		name   string
// 		amount int64
// 		pct    float64
// 		want   int64
// 	}{
// 		{name: "BHXH 8% của 20.000.000", amount: 20_000_000, pct: 8.0, want: 1_600_000},
// 		{name: "BHYT 1,5% của 20.000.000", amount: 20_000_000, pct: 1.5, want: 300_000},
// 		{name: "BHTN 1% của 60.000.000", amount: 60_000_000, pct: 1.0, want: 600_000},
// 		{name: "1,5% của 7.777.777 ra số lẻ .655 phải lên", amount: 7_777_777, pct: 1.5, want: 116_667},
// 		{name: "8% của 12.345.678 ra số lẻ .24 phải xuống", amount: 12_345_678, pct: 8.0, want: 987_654},
// 		{name: "lương thử việc 85% của 20.000.000", amount: 20_000_000, pct: 85.0, want: 17_000_000},
// 		{name: "85% của 10.000.001 ra đúng nửa phải lên", amount: 10_000_001, pct: 85.0, want: 8_500_001},
// 		{name: "0% luôn bằng 0", amount: 20_000_000, pct: 0, want: 0},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			got := Percent(tc.amount, tc.pct)
// 			if got != tc.want {
// 				t.Errorf("Percent(%d, %v) = %d; muốn %d", tc.amount, tc.pct, got, tc.want)
// 			}
// 		})
// 	}
// }
func TestMinInt64(t *testing.T) {
	test := []struct {
		name string
		a int64
		b int64
		want int64
	}{
		{name: "a bằng b", a: 6, b: 6, want: 6},
		{name: "a lớn hơn b", a: 88, b: 66, want: 66},
		{name: "a bé hơn b", a: 22, b: 68, want: 22},
		{name: "a và b là số âm", a: -33, b: -3, want: -33},
		{name: "a âm và b dương", a: -6, b: 6, want: -6},
		{name: "a dương và b âm", a: 86, b: -666, want: -666},
		{name: "a siêu nhỏ và b = 0", a: -999999999999999, b: 0, want: -999999999999999},
		{name: "a siêu lớn và b = 0", a: 9999999999999999, b: 0, want: 0},
	}
	for _, tc := range test {
		t.Run(tc.name, func(t *testing.T) {
			got := MinInt64(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Min(%d, %d) = %d; muốn %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
func TestMaxInt64(t *testing.T) {
	tests := []struct {
		name string
		a int64
		b int64
		want int64
	}{
		{name: "a bằng b", a: 9, b: 9, want: 9},
		{name: "a lớn hơn b", a: 666, b: 96, want: 666},
		{name: "a bé hơn b", a: 125, b: 5689, want: 5689},
		{name: "a và b là số âm", a: -777, b: -66, want: -66},
		{name: "a âm và b dương", a: -567, b: 1, want: 1},
		{name: "a siêu nhỏ và b bằng 0", a: -9999999999999, b: 0, want: 0},
		{name: "a siêu lơn và b bằng 0", a: 99999999999999, b: 0, want: 99999999999999},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MaxInt64(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Max(%d, %d = %d), muốn %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
func TestPercent(t *testing.T) {
	tests := []struct {
		name string
		amount int64
		pct float64
		want int64
	}{
		{name: "0% của 6000000", amount: 6000000, pct: 0.0, want: 0},
		{name: "100% của 6000000", amount: 6000000, pct: 100.0, want: 6000000},
		{name: "55% của 6000000", amount: 6000000, pct: 55.0, want: 3300000},
		{name: "6% của 6666666 làm tròn lên", amount: 6666666, pct: 6.0, want: 400000},
		{name: "8 % của 6666666 làm tròn xuống", amount: 6666666, pct: 8.8, want: 533333},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Percent(tc.amount, tc.pct)
			if got != tc.want {
				t.Errorf("thực tế %v phần trăm của %d = %d, mong muốn %d", tc.pct, tc.amount, got, tc.want)
			}
		})
	}
}
func TestRoundVND(t *testing.T) {
	tests := []struct {
		name string
		input float64
		want int64
	}{
		{name: "số nguyên", input: 66, want: 66},
		{name: "số 0", input: 0, want: 0},
		{name: "làm tròn lên .66", input: 6.66, want: 7},
		{name: "làm tròn xuống .33", input: 6.33, want: 6},
		{name: "làm tròn lên .5", input: 6.5, want: 7},
		{name: "làm tròn lên số âm .66", input: -6.66, want: -7},
		{name: "làm tròn xuống số âm, .33", input: -6.33, want: -6},
		{name: "làm tròn lên số âm .5", input: -6.5, want: -7},
		{name: "làm tròn dương .4444449", input: 6.4444449, want: 6},
		{name: "làm tròn âm .4444449", input: -6.4444449, want: -6},
		{name: "làm tròn dương .5000001", input: 6.5000001, want: 7},
		{name: "làm tròn âm .5000001", input: -6.5000001, want: -7},
	}
	for _, tc := range tests {
		t.Run(tc.name,func(t *testing.T) {
			got := RoundVND(tc.input)
			if got != tc.want {
				t.Errorf("RoundVND(%f) = %d, mong muốn %d", tc.input, got, tc.want)
			}
		})
	}
}
