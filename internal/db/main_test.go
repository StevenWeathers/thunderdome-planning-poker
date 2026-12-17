package db_test

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	dropTemplate()
	os.Exit(code)
}
