package fincode

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/pepabo/fincode-go/api"
)

// paypayRegisterResponse is a PayPay response of POST /v1/payments containing payment_method_id, which is also a property of paymentDirectdebitResponse.
const paypayRegisterResponse = `{
  "shop_id": "s_00000000000",
  "id": "o_paypay_register",
  "pay_type": "Paypay",
  "status": "UNPROCESSED",
  "access_id": "a_xxxxxxxxxxxxxxxxxxxxxx",
  "process_date": "2026/01/01 00:00:00.000",
  "job_code": "CAPTURE",
  "amount": 100,
  "tax": 0,
  "total_amount": 100,
  "customer_id": null,
  "code_expiry_date": null,
  "auth_max_date": null,
  "order_description": null,
  "capture_description": null,
  "update_description": null,
  "cancel_description": null,
  "redirect_url": null,
  "redirect_type": null,
  "client_field_1": null,
  "client_field_2": null,
  "client_field_3": null,
  "store_id": null,
  "code_id": null,
  "code_url": null,
  "payment_id": null,
  "paypay_result_code": null,
  "merchant_payment_id": null,
  "merchant_capture_id": null,
  "merchant_update_id": null,
  "merchant_revert_id": null,
  "merchant_refund_id": null,
  "payment_date": null,
  "bill_id": null,
  "paypay_method": null,
  "payment_method_id": null,
  "subscription_id": null,
  "bulk_payment_id": null,
  "error_code": null,
  "created": "2026/01/01 00:00:00.000",
  "updated": "2026/01/01 00:00:00.000"
}`

func TestDecodePaymentsPostOK(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in       string
		wantType api.PaymentsPostOKType
		wantErr  bool
	}{
		{
			name:     "PayPay response with payment_method_id",
			in:       paypayRegisterResponse,
			wantType: api.PaymentPaypayResponsePaymentsPostOK,
		},
		{
			name:     "Card response with payment_method_id",
			in:       `{"pay_type":"Card","id":"o_card","access_id":"a_card","card_no":"************1234","payment_method_id":null}`,
			wantType: api.PaymentCardResponsePaymentsPostOK,
		},
		{
			name:     "pay_type after other keys",
			in:       `{"id":"o_paypay","code_url":null,"payment_method_id":null,"pay_type":"Paypay","access_id":"a_paypay"}`,
			wantType: api.PaymentPaypayResponsePaymentsPostOK,
		},
		{
			name:    "unknown pay_type",
			in:      `{"pay_type":"Amazonpay","id":"o_amazonpay","access_id":"a_amazonpay"}`,
			wantErr: true,
		},
		{
			name:    "missing pay_type",
			in:      `{"id":"o_paypay","access_id":"a_paypay","code_url":null}`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got api.PaymentsPostOK
			err := got.Decode(jx.DecodeStr(tt.in))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("want error, got type %q", got.Type)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Type != tt.wantType {
				t.Errorf("got type %q, want %q", got.Type, tt.wantType)
			}
		})
	}
}

func TestDecodePaymentsPostOKPaypayFields(t *testing.T) {
	t.Parallel()
	var got api.PaymentsPostOK
	if err := got.Decode(jx.DecodeStr(paypayRegisterResponse)); err != nil {
		t.Fatal(err)
	}
	res, ok := got.GetPaymentPaypayResponse()
	if !ok {
		t.Fatalf("want PaymentPaypayResponse, got %q", got.Type)
	}
	if want := "a_xxxxxxxxxxxxxxxxxxxxxx"; res.AccessID.Value != want {
		t.Errorf("got access_id %q, want %q", res.AccessID.Value, want)
	}
	if want := 100; res.Amount.Value != want {
		t.Errorf("got amount %d, want %d", res.Amount.Value, want)
	}
}

func TestDecodePaymentsIDGetOK(t *testing.T) {
	t.Parallel()
	var got api.PaymentsIDGetOK
	if err := got.Decode(jx.DecodeStr(paypayRegisterResponse)); err != nil {
		t.Fatal(err)
	}
	if got.Type != api.PaymentPaypayResponsePaymentsIDGetOK {
		t.Errorf("got type %q, want %q", got.Type, api.PaymentPaypayResponsePaymentsIDGetOK)
	}
}
