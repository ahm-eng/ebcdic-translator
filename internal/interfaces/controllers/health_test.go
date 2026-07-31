package controllers

import (
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	responseRecoder := httptest.NewRecorder()

	HealthHandler(responseRecoder, req)

	// check status code --> is it 200/OK?
	t.Logf("DEBUG >> Status Code: %d", responseRecoder.Code)
	t.Logf("DEBUG >> Response Body: %s", responseRecoder.Body.String())

}
