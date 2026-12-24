package fltk_bridge

import (
	"testing"

	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestSecretInput(t *testing.T) { guitest.Run(t, testSecretInput) }

func testSecretInput(t *testing.T) {
	win := NewWindow(200, 200, "Test SecretInput")
	win.Begin()
	secret := NewSecretInput(10, 10, 100, 30, "Password")
	win.End()

	if secret == nil {
		t.Fatal("NewSecretInput returned nil")
	}

	secret.SetValue("testpass")
	if secret.Value() != "testpass" {
		t.Errorf("Expected 'testpass', got '%s'", secret.Value())
	}
}
