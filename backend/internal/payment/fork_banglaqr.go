package payment

// [fork] Bangla QR (NPSB / EMVCo merchant-presented QR) payload editing.
//
// A Bangla QR payload is a flat run of TLV fields ("TTLLvalue": 2-digit tag, 2-digit
// length, value) sealed by tag 63, a CRC-16/CCITT-FALSE over everything before the
// CRC value. The checkout stamps the admin's static QR with the order's
// amount (tag 54) and a reference (tag 62, sub-tag 01 "bill number"), flips the
// point-of-initiation flag (tag 01) to dynamic, and re-seals the CRC.
//
// Ported from the MIT-licensed deshiQR engine (https://github.com/hello2himel/deshiQR),
// limited to the edits the checkout needs.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// TypeBanglaQR is the provider key and payment type of the Bangla QR provider.
const TypeBanglaQR PaymentType = "banglaqr"

// BanglaQRCurrency is the only currency a Bangla QR can carry (ISO 4217 050 = BDT).
const BanglaQRCurrency = "BDT"

const (
	banglaQRCurrencyNumeric = "050"
	banglaQRMaxReferenceLen = 25
)

type qrField struct {
	tag   string
	value string
}

func parseQRFields(s string) ([]qrField, error) {
	var out []qrField
	for i := 0; i < len(s); {
		if i+4 > len(s) {
			return nil, fmt.Errorf("truncated field header at offset %d", i)
		}
		tag := s[i : i+2]
		n, err := strconv.Atoi(s[i+2 : i+4])
		if err != nil || !isDigits(tag) {
			return nil, fmt.Errorf("bad field header %q at offset %d", s[i:i+4], i)
		}
		if i+4+n > len(s) {
			return nil, fmt.Errorf("field %s overruns the payload", tag)
		}
		out = append(out, qrField{tag: tag, value: s[i+4 : i+4+n]})
		i += 4 + n
	}
	return out, nil
}

func encodeQRFields(fields []qrField) string {
	var b strings.Builder
	for _, f := range fields {
		b.WriteString(f.tag)
		b.WriteString(fmt.Sprintf("%02d", len(f.value)))
		b.WriteString(f.value)
	}
	return b.String()
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

// crc16CCITTFalse is CRC-16/CCITT-FALSE (poly 0x1021, init 0xFFFF), as EMVCo requires.
func crc16CCITTFalse(s string) string {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}

// parseBanglaQR parses and checks a payload: well-formed TLV, ends with a correct
// CRC (tag 63), no duplicate top-level tags, and carries BDT if it names a currency.
// It returns the fields without the CRC.
func parseBanglaQR(payload string) ([]qrField, error) {
	payload = strings.TrimSpace(payload)
	if len(payload) < 8 || payload[len(payload)-8:len(payload)-4] != "6304" {
		return nil, fmt.Errorf("bangla qr: payload must end with a CRC field (6304xxxx)")
	}
	body, crc := payload[:len(payload)-4], payload[len(payload)-4:]
	if !strings.EqualFold(crc16CCITTFalse(body), crc) {
		return nil, fmt.Errorf("bangla qr: checksum mismatch (payload damaged or edited by hand)")
	}
	fields, err := parseQRFields(payload[:len(payload)-8])
	if err != nil {
		return nil, fmt.Errorf("bangla qr: %w", err)
	}
	if len(fields) == 0 || fields[0].tag != "00" {
		return nil, fmt.Errorf("bangla qr: payload must start with the format indicator (tag 00)")
	}
	seen := map[string]bool{}
	for _, f := range fields {
		if seen[f.tag] {
			return nil, fmt.Errorf("bangla qr: duplicate tag %s", f.tag)
		}
		seen[f.tag] = true
		if f.tag == "53" && f.value != banglaQRCurrencyNumeric {
			return nil, fmt.Errorf("bangla qr: currency (tag 53) is %s, expected %s (BDT)", f.value, banglaQRCurrencyNumeric)
		}
	}
	return fields, nil
}

// ValidateBanglaQRPayload checks that payload is a usable static QR.
func ValidateBanglaQRPayload(payload string) error {
	_, err := parseBanglaQR(payload)
	return err
}

// setQRField replaces tag's value, or inserts it before the first larger tag.
func setQRField(fields []qrField, tag, value string) []qrField {
	for i := range fields {
		if fields[i].tag == tag {
			fields[i].value = value
			return fields
		}
	}
	for i := range fields {
		if fields[i].tag > tag {
			return append(fields[:i], append([]qrField{{tag, value}}, fields[i:]...)...)
		}
	}
	return append(fields, qrField{tag, value})
}

// BanglaQRWithAmount returns payload stamped with amount (BDT, 2 decimals) and
// reference (bill number, tag 62/01), marked dynamic and re-sealed.
func BanglaQRWithAmount(payload, amount, reference string) (string, error) {
	fields, err := parseBanglaQR(payload)
	if err != nil {
		return "", err
	}
	amt, err := decimal.NewFromString(strings.TrimSpace(amount))
	if err != nil || !amt.IsPositive() {
		return "", fmt.Errorf("bangla qr: invalid amount %q", amount)
	}
	amountStr := amt.StringFixed(2)
	if len(amountStr) > 13 {
		return "", fmt.Errorf("bangla qr: amount %s too large", amountStr)
	}
	if len(reference) > banglaQRMaxReferenceLen {
		reference = reference[:banglaQRMaxReferenceLen]
	}

	fields = setQRField(fields, "01", "12") // dynamic: amount is fixed by the QR
	fields = setQRField(fields, "53", banglaQRCurrencyNumeric)
	fields = setQRField(fields, "54", amountStr)
	if reference != "" {
		var sub []qrField
		for _, f := range fields {
			if f.tag == "62" {
				if sub, err = parseQRFields(f.value); err != nil {
					return "", fmt.Errorf("bangla qr: additional data (tag 62): %w", err)
				}
			}
		}
		sub = setQRField(sub, "01", reference)
		addl := encodeQRFields(sub)
		if len(addl) > 99 {
			return "", fmt.Errorf("bangla qr: additional data (tag 62) too long")
		}
		fields = setQRField(fields, "62", addl)
	}

	body := encodeQRFields(fields) + "6304"
	return body + crc16CCITTFalse(body), nil
}
