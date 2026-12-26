package user

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPrivateFields(t *testing.T) {
	secret := "private-marker"
	data, err := json.Marshal(User{Password: &secret, RememberToken: &secret})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), secret) {
		t.Fatal("private fields included in user JSON")
	}
}
