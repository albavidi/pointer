package pointer

import (
	"time"
	"unsafe"
)

// ToBool returns a pointer to the passed bool value.
func ToBool(p bool) *bool {
	return &p
}

// ToByte returns a pointer to the passed byte value.
func ToByte(p byte) *byte {
	return &p
}

// ToComplex64 returns a pointer to the passed complex64 value.
func ToComplex64(p complex64) *complex64 {
	return &p
}

// ToComplex128 returns a pointer to the passed complex128 value.
func ToComplex128(p complex128) *complex128 {
	return &p
}

// ToError returns a pointer to the passed error value.
func ToError(p error) *error {
	return &p
}

// ToFloat32 returns a pointer to the passed float32 value.
func ToFloat32(p float32) *float32 {
	return &p
}

// ToFloat64 returns a pointer to the passed float64 value.
func ToFloat64(p float64) *float64 {
	return &p
}

// ToInt returns a pointer to the passed int value.
func ToInt(p int) *int {
	return &p
}

// ToInt8 returns a pointer to the passed int8 value.
func ToInt8(p int8) *int8 {
	return &p
}

// ToInt16 returns a pointer to the passed int16 value.
func ToInt16(p int16) *int16 {
	return &p
}

// ToInt32 returns a pointer to the passed int32 value.
func ToInt32(p int32) *int32 {
	return &p
}

// ToInt64 returns a pointer to the passed int64 value.
func ToInt64(p int64) *int64 {
	return &p
}

// ToRune returns a pointer to the passed rune value.
func ToRune(p rune) *rune {
	return &p
}

// ToString returns a pointer to the passed string value.
func ToString(p string) *string {
	return &p
}

// ToDuration returns a pointer to the passed time.Duration value.
func ToDuration(p time.Duration) *time.Duration {
	return &p
}

// ToTime returns a pointer to the passed time.Time value.
func ToTime(p time.Time) *time.Time {
	return &p
}

// ToUintptr returns a pointer to the passed uintptr value.
func ToUintptr(p uintptr) *uintptr {
	return &p
}

// ToAny returns a pointer to the passed any value.
func ToAny(p any) *any {
	// testing
	return &p
}

// ToUnsafePointer returns a pointer to the passed unsafe.Pointer value.
func ToUnsafePointer(p unsafe.Pointer) *unsafe.Pointer {
	return &p
}

// ToUint returns a pointer to the passed uint value.
func ToUint(p uint) *uint {
	return &p
}

// ToUint8 returns a pointer to the passed uint8 value.
func ToUint8(p uint8) *uint8 {
	return &p
}

// ToUint16 returns a pointer to the passed uint16 value.
func ToUint16(p uint16) *uint16 {
	return &p
}

// ToUint32 returns a pointer to the passed uint32 value.
func ToUint32(p uint32) *uint32 {
	return &p
}

// ToUint64 returns a pointer to the passed uint64 value.
func ToUint64(p uint64) *uint64 {
	return &p
}
