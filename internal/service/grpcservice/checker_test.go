package grpcservice

import (
	"testing"
)

func TestCheckURL(t *testing.T) {
	testCases := []struct {
		url    string
		expect bool
	}{
		{
			url:    "https://google.com",
			expect: true,
		},
		{
			url:    "https://mail.ru",
			expect: true,
		},
		{
			url:    "https://badurl.bad",
			expect: false,
		},
	}

	for _, tc := range testCases {
		err := checkUrl(tc.url)
		if err != tc.expect {
			t.Errorf("expected %v, got %v", tc.expect, err)
		}
	}
}
