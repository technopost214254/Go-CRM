package user

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

// Administrator manages local credentials from the terminal only.
func Administrator(db *sql.DB, email string, create bool) error {
	if !ValidEmail(email) {
		return errors.New("enter a valid administrator email")
	}
	if create {
		password := rand.Text()
		hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
		if err != nil {
			return err
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir := filepath.Join(home, ".config", "mahi-go-crm")
		if err = os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		path := filepath.Join(dir, "initial-password")
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		success := false
		defer func() {
			if !success {
				os.Remove(path)
			}
		}()
		_, err = f.WriteString(password + "\n")
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		result, err := db.Exec("INSERT INTO users(name,email,password,status,view_permission,role_id,created_at,updated_at) SELECT 'Administrator',?,?,1,'global',id,NOW(),NOW() FROM roles WHERE id=1 AND permission_type='all' AND NOT EXISTS(SELECT 1 FROM users)", email, hash)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return errors.New("first administrator requires the seeded role and an empty users table")
		}
		success = true
		fmt.Println("Initial password saved to", path)
		return nil
	}
	read := func(label string) (string, error) {
		fmt.Print(label)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		return string(b), err
	}
	password, err := read("New password: ")
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(password)) < 12 || len(password) > 72 {
		return errors.New("choose a password of 12 to 72 bytes")
	}
	confirm, err := read("Confirm password: ")
	if err != nil {
		return err
	}
	if password != confirm {
		return errors.New("passwords do not match")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}
	result, err := db.Exec("UPDATE users u JOIN roles r ON u.role_id=r.id SET u.password=?,u.remember_token=NULL,u.updated_at=NOW() WHERE u.email=? AND r.permission_type='all'", hash, email)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.New("administrator not found")
	}
	return nil
}
