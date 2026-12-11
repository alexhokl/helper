package inthelper

import (
	"math"
	"testing"
)

func TestToInt32(t *testing.T) {
	tests := []struct {
		name    string
		got     func() (int32, error)
		want    int32
		wantErr bool
	}{
		{"zero", func() (int32, error) { return ToInt32(0) }, 0, false},
		{"max int32 from int", func() (int32, error) { return ToInt32(math.MaxInt32) }, math.MaxInt32, false},
		{"min int32 from int", func() (int32, error) { return ToInt32(math.MinInt32) }, math.MinInt32, false},
		{"above max from int", func() (int32, error) { return ToInt32(math.MaxInt32 + 1) }, 0, true},
		{"below min from int", func() (int32, error) { return ToInt32(math.MinInt32 - 1) }, 0, true},
		{"uint in range", func() (int32, error) { return ToInt32(uint(42)) }, 42, false},
		{"uint above max", func() (int32, error) { return ToInt32(uint(math.MaxInt32 + 1)) }, 0, true},
		{"max uint64", func() (int32, error) { return ToInt32(uint64(math.MaxUint64)) }, 0, true},
		{"negative int64", func() (int32, error) { return ToInt32(int64(-5)) }, -5, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.got()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestToInt64(t *testing.T) {
	if got, err := ToInt64(uint64(math.MaxInt64)); err != nil || got != math.MaxInt64 {
		t.Errorf("ToInt64(MaxInt64) = %d, %v", got, err)
	}
	if _, err := ToInt64(uint64(math.MaxInt64) + 1); err == nil {
		t.Error("ToInt64(MaxInt64+1) returned no error")
	}
	if got, err := ToInt64(int32(-7)); err != nil || got != -7 {
		t.Errorf("ToInt64(-7) = %d, %v", got, err)
	}
}

func TestToUint8(t *testing.T) {
	if got, err := ToUint8(uint32(255)); err != nil || got != 255 {
		t.Errorf("ToUint8(255) = %d, %v", got, err)
	}
	if _, err := ToUint8(256); err == nil {
		t.Error("ToUint8(256) returned no error")
	}
	if _, err := ToUint8(-1); err == nil {
		t.Error("ToUint8(-1) returned no error")
	}
}

func TestToUint32(t *testing.T) {
	tests := []struct {
		name    string
		in      int64
		want    uint32
		wantErr bool
	}{
		{"zero", 0, 0, false},
		{"year", 2026, 2026, false},
		{"max", math.MaxUint32, math.MaxUint32, false},
		{"above max", math.MaxUint32 + 1, 0, true},
		{"negative", -1, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToUint32(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestToUint(t *testing.T) {
	if got, err := ToUint(int32(9)); err != nil || got != 9 {
		t.Errorf("ToUint(9) = %d, %v", got, err)
	}
	if _, err := ToUint(int32(-9)); err == nil {
		t.Error("ToUint(-9) returned no error")
	}
	if got, err := ToUint(uint64(math.MaxUint64)); err != nil || got != math.MaxUint {
		t.Errorf("ToUint(MaxUint64) = %d, %v", got, err)
	}
}

func TestErrorMessage(t *testing.T) {
	_, err := ToUint32(-3)
	if err == nil || err.Error() != "value -3 is out of the range of uint32" {
		t.Errorf("unexpected error: %v", err)
	}
}
