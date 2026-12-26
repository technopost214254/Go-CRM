package user

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Identity struct {
	ID          int64
	Name        string
	Active      bool
	password    string
	Kind        string
	Visibility  string
	Permissions []string
}

// CredentialTag invalidates a session when its stored password hash changes.
func (u Identity) CredentialTag() string {
	if u.password == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(u.password))
	return string(digest[:])
}

func (u Identity) Allows(key string) bool {
	if !u.Active {
		return false
	}
	if u.Kind == "all" {
		return true
	}
	for _, p := range u.Permissions {
		if p == key && u.Kind == "custom" {
			return true
		}
	}
	return false
}

func ValidEmail(email string) bool {
	a, err := mail.ParseAddress(email)
	return err == nil && a.Address == email && len(email) <= 255 && !strings.ContainsAny(email, "\r\n")
}

type Queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Accounts struct{ DB Queryer }

const lookup = "SELECT u.id,u.name,u.status,COALESCE(u.password,''),r.permission_type,r.permissions,COALESCE(u.view_permission,'individual') FROM users u JOIN roles r ON r.id=u.role_id WHERE "

func (a Accounts) find(ctx context.Context, condition string, value any) (Identity, error) {
	var u Identity
	var permissions []byte
	err := a.DB.QueryRowContext(ctx, lookup+condition, value).Scan(&u.ID, &u.Name, &u.Active, &u.password, &u.Kind, &permissions, &u.Visibility)
	if err == nil && len(permissions) > 0 {
		err = json.Unmarshal(permissions, &u.Permissions)
	}
	return u, err
}

func (a Accounts) ByID(ctx context.Context, id int64) (Identity, error) {
	return a.find(ctx, "u.id=?", id)
}

var ErrInvalid = errors.New("invalid credentials")

func (a Accounts) Authenticate(ctx context.Context, email, password string) (Identity, error) {
	u, err := a.find(ctx, "u.email=?", email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Identity{}, err
	}
	// Keep absent and passwordless accounts on the bcrypt path too.
	hash := u.password
	if hash == "" {
		hash = "$2y$12$......................uZ.1ezpK5G8o3sU3jdVgbDwDLo4X9YO"
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || u.password == "" || len(password) > 72 {
		return Identity{}, ErrInvalid
	}
	return u, nil
}
