package utils

import "testing"

const validPassword = "secret123"

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"Valid Password", validPassword, false},
		{"Empty Password", "", false}, // bcrypt allows empty passwords
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("HashPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if hash == "" {
				t.Error("HashPassword() returned empty hash")
			}
			if hash == tt.password {
				t.Error("HashPassword() returned hash identical to password")
			}
		})
	}
}

func TestCheckPassword(t *testing.T) {
	// Generate a valid has for the test
	hashedPassword, _ := HashPassword(validPassword)

	tests := []struct {
		name      string
		password  string
		hash      string
		wantMatch bool
		wantErr   bool
	}{
		{"Correct Password", validPassword, hashedPassword, true, false},
		{"Incorrect Password", "wrongpassword", hashedPassword, false, false},
		{"Empty Password", "", hashedPassword, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := CheckPassword(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if match != tt.wantMatch {
				t.Errorf("CheckPassword() match = %v, want %v", match, tt.wantMatch)
			}
		})
	}
}
