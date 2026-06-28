package service

import (
	"errors"
	"net/url"
	"testing"

	"github.com/google/uuid"
)

func TestCreatePaymentURL(t *testing.T) {
	t.Run("Returns mock url when fallback enabled and missing credentials", func(t *testing.T) {
		svc := NewVNPayServiceWithFallback("", "", "http://test", true, true)
		req := PaymentRequest{
			BookingID:   uuid.New(),
			Amount:      100000,
			Description: "Test",
		}
		res, err := svc.CreatePaymentURL(req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if res == nil {
			t.Fatal("expected payment result, got nil")
		}
	})

	t.Run("Returns error when fallback disabled and missing credentials", func(t *testing.T) {
		svc := NewVNPayServiceWithFallback("", "", "http://test", true, false)
		req := PaymentRequest{
			BookingID:   uuid.New(),
			Amount:      100000,
			Description: "Test",
		}
		res, err := svc.CreatePaymentURL(req)
		if !errors.Is(err, ErrServiceNotConfigured) {
			t.Fatalf("expected ErrServiceNotConfigured, got %v", err)
		}
		if res != nil {
			t.Fatal("expected nil result")
		}
	})

	t.Run("Returns real url when credentials present", func(t *testing.T) {
		svc := NewVNPayServiceWithFallback("test", "test", "http://test", true, false)
		req := PaymentRequest{
			BookingID:   uuid.New(),
			Amount:      100000,
			Description: "Test",
		}
		res, err := svc.CreatePaymentURL(req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if res == nil {
			t.Fatal("expected payment result, got nil")
		}
	})
}

func TestVerifyCallback(t *testing.T) {
	t.Run("Returns success in mock mode when fallback enabled and missing credentials", func(t *testing.T) {
		svc := NewVNPayServiceWithFallback("", "", "http://test", true, true)
		params := url.Values{}
		params.Set("vnp_TxnRef", "test")
		params.Set("vnp_ResponseCode", "00")
		isValid, callback := svc.VerifyCallback(params)
		if !isValid {
			t.Fatal("expected mock verification to be valid")
		}
		if callback == nil {
			t.Fatal("expected callback to be returned")
		}
		if !callback.IsSuccess() {
			t.Fatal("expected callback to be successful")
		}
	})

	t.Run("Returns false when fallback disabled and missing credentials", func(t *testing.T) {
		svc := NewVNPayServiceWithFallback("", "", "http://test", true, false)
		params := url.Values{}
		params.Set("vnp_TxnRef", "test")
		params.Set("vnp_ResponseCode", "00")
		isValid, callback := svc.VerifyCallback(params)
		if isValid {
			t.Fatal("expected verification to fail")
		}
		if callback != nil {
			t.Fatal("expected nil callback")
		}
	})

	t.Run("Returns false on invalid hash when credentials present", func(t *testing.T) {
		svc := NewVNPayServiceWithFallback("test", "test", "http://test", true, false)
		params := url.Values{}
		params.Set("vnp_TxnRef", "test")
		params.Set("vnp_ResponseCode", "00")
		params.Set("vnp_SecureHash", "invalid-hash")
		isValid, callback := svc.VerifyCallback(params)
		if isValid {
			t.Fatal("expected verification to fail")
		}
		if callback != nil {
			t.Fatal("expected nil callback")
		}
	})
}
