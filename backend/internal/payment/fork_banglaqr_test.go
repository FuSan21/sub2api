package payment

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// [fork] Pinned to deshiQR's published synthetic fixtures (docs/demo-payloads.md):
// a wrong amount or checksum here means payers pay the wrong amount or can't scan.
func TestBanglaQRWithAmountMatchesDeshiQR(t *testing.T) {
	const tokens = "80660014bd.org.bb.npsb0144ZGVzaGlxciBkdW1teSB0b2tlbiBBIG5vdCByZWFsISE=81660014bd.org.bb.npsb0144ZGVzaGlxciBkdW1teSB0b2tlbiBCIG5vdCByZWFsISE="
	const static = "00020101021126470014bd.org.bb.npsb010202020420020311010000000005204601653030505802BD5910DEMO STORE6005Dhaka62060602FT" + tokens + "6304295D"

	got, err := BanglaQRWithAmount(static, "500", "")
	require.NoError(t, err)
	require.Equal(t, "00020101021226470014bd.org.bb.npsb010202020420020311010000000005204601653030505406500.005802BD5910DEMO STORE6005Dhaka62060602FT"+tokens+"63049781", got)

	got, err = BanglaQRWithAmount(static, "500.00", "BILL123")
	require.NoError(t, err)
	require.Equal(t, "00020101021226470014bd.org.bb.npsb010202020420020311010000000005204601653030505406500.005802BD5910DEMO STORE6005Dhaka62170107BILL1230602FT"+tokens+"6304DB6A", got)

	// Re-stamping an already dynamic QR replaces the amount and reference.
	again, err := BanglaQRWithAmount(got, "500", "BILL123")
	require.NoError(t, err)
	require.Equal(t, got, again)

	require.Error(t, ValidateBanglaQRPayload(static[:len(static)-1]+"E"), "bad checksum is rejected")
	require.Error(t, ValidateBanglaQRPayload("hello"), "non-QR text is rejected")
	_, err = BanglaQRWithAmount(static, "0", "")
	require.Error(t, err, "zero amount is rejected")
}
