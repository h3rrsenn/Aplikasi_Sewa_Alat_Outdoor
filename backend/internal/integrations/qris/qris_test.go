package qris

import (
	"strings"
	"testing"
)

const (
	staticSample  = "00020101021126620014ID.CO.QRIS.WWW0115ID12345678901230214TOKOSEWAGEAR010303UMI51440014ID.CO.QRIS.WWW0215ID12345678901230303UMI5204599953033605802ID5916SEWAGEAR OUTDOOR6008SURABAYA6105601116304C023"
	dynamicWant   = "00020101021226620014ID.CO.QRIS.WWW0115ID12345678901230214TOKOSEWAGEAR010303UMI51440014ID.CO.QRIS.WWW0215ID12345678901230303UMI52045999530336054061500005802ID5916SEWAGEAR OUTDOOR6008SURABAYA6105601116304EB16"
	sandboxWant30 = "00020101021226600014ID.CO.QRIS.WWW0115ID00000000000010212SEWAGEAR00010303UMI51440014ID.CO.QRIS.WWW0215ID00000000000010303UMI5204599953033605405300005802ID5916SEWAGEAR SANDBOX6007JAKARTA61051011063044E62"
)

func TestCRC16(t *testing.T) {
	if got := crc16("123456789"); got != 0x29B1 { // standard CRC-16/CCITT-FALSE check value
		t.Fatalf("crc16 = %04X, want 29B1", got)
	}
}

func TestValid(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"Valid/static_sample", staticSample, true},
		{"Valid/dynamic_sample", dynamicWant, true},
		{"Valid/rejects_wrong_checksum", staticSample[:len(staticSample)-1] + "0", false},
		{"Valid/rejects_truncated", staticSample[:30], false},
		{"Valid/rejects_empty", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Valid(tc.in); got != tc.want {
				t.Errorf("Valid = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDynamic(t *testing.T) {
	t.Run("Dynamic/ok_matches_reference", func(t *testing.T) {
		got, err := Dynamic(staticSample, 150000)
		if err != nil {
			t.Fatal(err)
		}
		if got != dynamicWant {
			t.Errorf("got  %s\nwant %s", got, dynamicWant)
		}
		if !strings.Contains(got, "010212") || !strings.Contains(got, "5406150000") || !Valid(got) {
			t.Errorf("dynamic payload malformed: %s", got)
		}
	})
	t.Run("Dynamic/replaces_existing_amount", func(t *testing.T) {
		first, _ := Dynamic(staticSample, 150000)
		again, err := Dynamic(first, 99000)
		if err != nil || strings.Count(again, "5406") != 0 || !strings.Contains(again, "540599000") || !Valid(again) {
			t.Errorf("err=%v payload=%s", err, again)
		}
	})
	bad := []struct {
		name   string
		static string
		amount int64
	}{
		{"Dynamic/requires_positive_amount", staticSample, 0},
		{"Dynamic/requires_amount_within_limit", staticSample, MaxAmount + 1},
		{"Dynamic/requires_valid_checksum", staticSample[:len(staticSample)-1] + "0", 1000},
		{"Dynamic/requires_well_formed_static", "not-a-qris", 1000},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Dynamic(tc.static, tc.amount); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestSandboxAndBuild(t *testing.T) {
	t.Run("Sandbox/matches_reference", func(t *testing.T) {
		got, err := Sandbox(30000)
		if err != nil || got != sandboxWant30 || !Valid(got) {
			t.Errorf("err=%v got=%s", err, got)
		}
	})
	t.Run("Build/uses_sandbox_without_static", func(t *testing.T) {
		got, err := Build("  ", 30000)
		if err != nil || got != sandboxWant30 {
			t.Errorf("err=%v got=%s", err, got)
		}
	})
	t.Run("Build/uses_static_when_configured", func(t *testing.T) {
		got, err := Build(staticSample, 150000)
		if err != nil || got != dynamicWant {
			t.Errorf("err=%v got=%s", err, got)
		}
	})
	t.Run("Build/requires_positive_amount", func(t *testing.T) {
		if _, err := Build("", -1); err == nil {
			t.Error("expected an error")
		}
	})
}
