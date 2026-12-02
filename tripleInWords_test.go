package rusnum

import (
	"math"
	"testing"
)

func TestOnesInWords(t *testing.T) {
	type args struct {
		n      int64
		gender GrammaticalGender
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "MinInt64",
			args: args{n: math.MinInt64},
			want: "восемьсот восемь",
		},
		{name: "0",
			args: args{n: 0},
			want: "ноль",
		},
		{name: "1",
			args: args{n: 1},
			want: "одно",
		},
		{name: "101",
			args: args{n: 101, gender: Feminine},
			want: "сто одна",
		},
		{name: "1001",
			args: args{n: 1001, gender: Masculine},
			want: "один",
		},
		{name: "10000",
			args: args{n: 10000},
			want: "ноль",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OnesInWords(tt.args.n, tt.args.gender); got != tt.want {
				t.Errorf("OnesInWords() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHigherTriplesMinInt64(t *testing.T) {
	tests := []struct {
		format func(int64) string
		want   string
	}{
		{ThousandsInWords, "семьсот семьдесят пять тысяч"},
		{MillionsInWords, "восемьсот пятьдесят четыре миллиона"},
		{MilliardsInWords, "тридцать шесть миллиардов"},
		{TrillionsInWords, "триста семьдесят два триллиона"},
		{QuadrillionsInWords, "двести двадцать три квадриллиона"},
		{QuintillionsInWords, "девять квинтиллионов"},
	}
	for _, tt := range tests {
		if got := tt.format(math.MinInt64); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestThousandsInWords(t *testing.T) {
	type args struct {
		n int64
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "1",
			args: args{n: 1},
			want: "",
		},
		{name: "101",
			args: args{n: 101},
			want: "",
		},
		{name: "1001",
			args: args{n: 1001},
			want: "одна тысяча",
		},
		{name: "12345",
			args: args{n: 12345},
			want: "двенадцать тысяч",
		},
		{name: "123456789",
			args: args{n: 123456789},
			want: "четыреста пятьдесят шесть тысяч",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ThousandsInWords(tt.args.n); got != tt.want {
				t.Errorf("ThousandsInWords() = %v, want %v", got, tt.want)
			}
		})
	}
}
