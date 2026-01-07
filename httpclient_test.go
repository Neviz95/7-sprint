package main

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMainHandlerWhenCountMoreThanTotal(t *testing.T) {
	totalCount := 4
	req := httptest.NewRequest("GET", "/cafe?count=6&city=moscow", nil) // здесь нужно создать запрос к сервису

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	// здесь нужно добавить необходимые проверки
	status := responseRecorder.Code
	require.Equal(t, http.StatusOK, status)
	assert.NotEmpty(t, responseRecorder.Body.String())
	body := responseRecorder.Body.String()
	cafes := strings.Split(body, ",")
	assert.Len(t, cafes, totalCount)
}

func TestMainHandlerWhenCityNotExist(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?count=3&city=tula", nil)
	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)
	status := responseRecorder.Code
	require.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, "wrong city", responseRecorder.Body.String())

}
