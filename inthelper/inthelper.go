// Package inthelper provides integer conversions that fail instead of
// silently overflowing (gosec G115).
package inthelper

import (
	"fmt"
	"math"
)

// Integer is the set of built-in integer types and types derived from them.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// inRange reports whether v lies within [lo, hi]. Negative values are compared
// as int64 and non-negative values as uint64, so no comparison overflows.
func inRange[T Integer](v T, lo int64, hi uint64) bool {
	if v < 0 {
		return int64(v) >= lo
	}
	return uint64(v) <= hi
}

func rangeError[T Integer](v T, typeName string) error {
	if v < 0 {
		return fmt.Errorf("value %d is out of the range of %s", int64(v), typeName)
	}
	return fmt.Errorf("value %d is out of the range of %s", uint64(v), typeName)
}

// ToInt32 converts v to int32, returning an error if v is out of range.
func ToInt32[T Integer](v T) (int32, error) {
	if !inRange(v, math.MinInt32, math.MaxInt32) {
		return 0, rangeError(v, "int32")
	}
	return int32(v), nil
}

// ToInt64 converts v to int64, returning an error if v is out of range.
func ToInt64[T Integer](v T) (int64, error) {
	if !inRange(v, math.MinInt64, math.MaxInt64) {
		return 0, rangeError(v, "int64")
	}
	return int64(v), nil
}

// ToUint8 converts v to uint8, returning an error if v is out of range.
func ToUint8[T Integer](v T) (uint8, error) {
	if !inRange(v, 0, math.MaxUint8) {
		return 0, rangeError(v, "uint8")
	}
	return uint8(v), nil
}

// ToUint32 converts v to uint32, returning an error if v is out of range.
func ToUint32[T Integer](v T) (uint32, error) {
	if !inRange(v, 0, math.MaxUint32) {
		return 0, rangeError(v, "uint32")
	}
	return uint32(v), nil
}

// ToUint converts v to uint, returning an error if v is out of range.
func ToUint[T Integer](v T) (uint, error) {
	if !inRange(v, 0, math.MaxUint) {
		return 0, rangeError(v, "uint")
	}
	return uint(v), nil
}
