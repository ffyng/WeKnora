package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExternalOCRUsesConfiguredService(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/ocr", r.URL.Path)
		_, _, err := r.FormFile("file")
		require.NoError(t, err)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"text":"识别结果"}`))
	}))
	defer srv.Close()
	t.Setenv("WEKNORA_OCR_SERVICE_URL", srv.URL)

	r := &runContext{imageBytes: []byte("fake-image")}
	text, used, err := r.externalOCR(context.Background())
	require.NoError(t, err)
	assert.True(t, used)
	assert.Equal(t, "识别结果", text)
}

func TestExternalOCRDisabledWithoutEnv(t *testing.T) {
	t.Setenv("WEKNORA_OCR_SERVICE_URL", "")
	r := &runContext{imageBytes: []byte("x")}
	_, used, err := r.externalOCR(context.Background())
	require.NoError(t, err)
	assert.False(t, used)
}
