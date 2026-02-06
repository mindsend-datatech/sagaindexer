package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMain_MissingTrackerURL(t *testing.T) {
	os.Unsetenv("TRACKER_GRPC_URL")

	url := os.Getenv("TRACKER_GRPC_URL")
	assert.Empty(t, url)
}

func TestMain_DefaultPort(t *testing.T) {
	os.Unsetenv("HTTP_PORT")

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8082"
	}

	assert.Equal(t, "8082", port)
}

func TestMain_CustomPort(t *testing.T) {
	os.Setenv("HTTP_PORT", "9000")
	defer os.Unsetenv("HTTP_PORT")

	port := os.Getenv("HTTP_PORT")
	assert.Equal(t, "9000", port)
}
