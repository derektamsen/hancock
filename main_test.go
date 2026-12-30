package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPHandler(t *testing.T) {
	config.AWSSvc = "s3"
	config.PresignTime = 5
	config.S3Bucket = "testbucket"

	orig := presignS3
	presignS3 = func(obj string, s3Bucket string, presignTime int) (string, error) {
		return "https://example.com/" + obj, nil
	}
	t.Cleanup(func() { presignS3 = orig })

	req, err := http.NewRequest("GET", "/s3-test-file", nil)
	if err != nil {
		t.Errorf("An error occurred. %v", err)
	}

	rr := httptest.NewRecorder()

	http.HandlerFunc(httpHandler).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("Status code differs. Expected %d .\n Got %d instead", http.StatusFound, status)
	}
}

func TestHTTPHandlerReturns500WhenPresignFails(t *testing.T) {
	config.AWSSvc = "s3"
	config.S3Bucket = ""
	config.PresignTime = 5

	req, err := http.NewRequest("GET", "/s3-test-file", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(httpHandler).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; location=%q", rr.Code, http.StatusInternalServerError, rr.Header().Get("Location"))
	}
}

func TestHTTPHandlerUnsupportedServiceReturns500(t *testing.T) {
	config.AWSSvc = "cloudfront"

	req, err := http.NewRequest("GET", "/s3-test-file", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(httpHandler).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusInternalServerError)
	}
}
