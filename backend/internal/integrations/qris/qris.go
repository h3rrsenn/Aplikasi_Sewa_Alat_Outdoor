// Package qris builds dynamic QRIS payloads (EMVCo merchant-presented QR, Bank Indonesia standard).
//
// A shop normally owns a *static* QRIS (no amount) issued by its payment provider or bank.
// Dynamic turns that string into a *dynamic* QRIS for one exact amount: the point-of-initiation
// tag (01) goes from "11" to "12", the amount tag (54) is inserted, and the CRC16 (63) is recomputed.
// Any e-wallet or m-banking app can then scan the result and the amount is pre-filled.
//
// This package only produces the payload. It does not talk to a payment provider, so it cannot
// know whether the customer actually paid; see syncs.ConfirmPayment for how payment is confirmed.
package qris

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MaxAmount is the largest amount that fits the 13-character amount field.
const MaxAmount int64 = 9_999_999_999_999

type field struct{ tag, value string }

func tlv(tag, value string) string { return fmt.Sprintf("%s%02d%s", tag, len(value), value) }

// crc16 is CRC-16/CCITT-FALSE (poly 0x1021, init 0xFFFF), as required by EMVCo tag 63.
func crc16(s string) uint16 {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for b := 0; b < 8; b++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

// parse splits a payload into its top-level TLV fields.
func parse(s string) ([]field, error) {
	if !isASCII(s) {
		return nil, errors.New("qris: payload must be printable ASCII")
	}
	var out []field
	for i := 0; i < len(s); {
		if i+4 > len(s) {
			return nil, errors.New("qris: truncated field header")
		}
		lenStr := s[i+2 : i+4]
		if !isDigits(lenStr) {
			return nil, errors.New("qris: invalid field length")
		}
		n, _ := strconv.Atoi(lenStr)
		if i+4+n > len(s) {
			return nil, errors.New("qris: field overruns payload")
		}
		out = append(out, field{tag: s[i : i+2], value: s[i+4 : i+4+n]})
		i += 4 + n
	}
	return out, nil
}

// Valid reports whether payload is well-formed and its CRC16 matches.
func Valid(payload string) bool {
	if len(payload) < 8 || payload[len(payload)-8:len(payload)-4] != "6304" {
		return false
	}
	if _, err := parse(payload); err != nil {
		return false
	}
	want := fmt.Sprintf("%04X", crc16(payload[:len(payload)-4]))
	return strings.EqualFold(payload[len(payload)-4:], want)
}

// render produces a dynamic payload for amount from the given fields.
func render(fields []field, amount int64) (string, error) {
	if amount <= 0 || amount > MaxAmount {
		return "", errors.New("qris: amount must be between 1 and 9999999999999")
	}
	var b strings.Builder
	inserted := false
	amountField := tlv("54", strconv.FormatInt(amount, 10))
	for _, f := range fields {
		if f.tag == "54" || f.tag == "63" {
			continue // replaced / recomputed
		}
		if len(f.value) > 99 {
			return "", errors.New("qris: field value too long")
		}
		if !inserted && f.tag > "54" { // tags are kept in ascending order
			b.WriteString(amountField)
			inserted = true
		}
		v := f.value
		if f.tag == "01" {
			v = "12" // dynamic QR
		}
		b.WriteString(tlv(f.tag, v))
	}
	if !inserted {
		b.WriteString(amountField)
	}
	b.WriteString("6304")
	body := b.String()
	return fmt.Sprintf("%s%04X", body, crc16(body)), nil
}

// Dynamic converts the shop's static QRIS string into a dynamic one for amount (rupiah).
func Dynamic(static string, amount int64) (string, error) {
	static = strings.TrimSpace(static)
	if !Valid(static) {
		return "", errors.New("qris: static payload is malformed or its checksum is wrong")
	}
	fields, err := parse(static)
	if err != nil {
		return "", err
	}
	var hasFormat, hasInit bool
	for _, f := range fields {
		switch f.tag {
		case "00":
			hasFormat = f.value == "01"
		case "01":
			hasInit = true
		}
	}
	if !hasFormat || !hasInit {
		return "", errors.New("qris: static payload is missing the format or initiation fields")
	}
	return render(fields, amount)
}

// Sandbox builds a well-formed dynamic payload for a fake merchant. It is meant for local
// development and demos when no real static QRIS is configured: real apps will not accept it.
func Sandbox(amount int64) (string, error) {
	acct := tlv("00", "ID.CO.QRIS.WWW") + tlv("01", "ID0000000000001") + tlv("02", "SEWAGEAR0001") + tlv("03", "UMI")
	dom := tlv("00", "ID.CO.QRIS.WWW") + tlv("02", "ID0000000000001") + tlv("03", "UMI")
	return render([]field{
		{"00", "01"}, {"01", "11"}, {"26", acct}, {"51", dom}, {"52", "5999"}, {"53", "360"},
		{"58", "ID"}, {"59", "SEWAGEAR SANDBOX"}, {"60", "JAKARTA"}, {"61", "10110"},
	}, amount)
}

// Build returns a dynamic payload from the configured static QRIS, or a sandbox payload when none is set.
func Build(static string, amount int64) (string, error) {
	if strings.TrimSpace(static) == "" {
		return Sandbox(amount)
	}
	return Dynamic(static, amount)
}
