package paymentproxy

import (
	"net/url"
	"strings"
	"testing"
)

func TestParseVoucherRejectsMalformedSignatures(t *testing.T) {
	cases := map[string]string{
		"invalid hex":   "0xnot-hex",
		"short payload": "0x01",
		"long payload":  "0x" + strings.Repeat("00", 66),
	}

	for name, signature := range cases {
		t.Run(name, func(t *testing.T) {
			params := url.Values{
				CHANNEL_ID_VOUCHER_PARAM: {"0x01"},
				AMOUNT_VOUCHER_PARAM:     {"1"},
				SIGNATURE_VOUCHER_PARAM:  {signature},
			}

			if _, err := parseVoucher(params); err == nil {
				t.Fatalf("parseVoucher accepted malformed signature %q", name)
			}
		})
	}
}

func TestParseVoucherRejectsMalformedAmounts(t *testing.T) {
	for _, amount := range []string{"not-a-number", "-1"} {
		t.Run(amount, func(t *testing.T) {
			params := url.Values{
				CHANNEL_ID_VOUCHER_PARAM: {"0x01"},
				AMOUNT_VOUCHER_PARAM:     {amount},
				SIGNATURE_VOUCHER_PARAM:  {"0x" + strings.Repeat("00", 65)},
			}

			if _, err := parseVoucher(params); err == nil {
				t.Fatalf("parseVoucher accepted malformed amount %q", amount)
			}
		})
	}
}
