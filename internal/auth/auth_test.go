package auth_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/IOU4/chirpy/internal/auth"
	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name string
		password string
		wantErr  bool
	}{
		{
			name: "hashPasswordShouldHashtThePassword",
			password: "test1234",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.HashPassword(tt.password)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("HashPassword() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("HashPassword() succeeded unexpectedly")
			}
			if got == "" {
				t.Errorf("HashPassword() is empty, want not Empty")
			}
		})
	}
}


func TestCheckPasswordHash(t *testing.T) {
	password := "valid1234"
	validHash, _ := argon2id.CreateHash(password, argon2id.DefaultParams)
	tests := []struct {
		name			string
		password	string
		hash			string
		want			bool
		wantErr		bool
	}{
		{
			name: "sould check valid hash",
			password: password,
			hash: validHash,
			want: true,
			wantErr: false,
		},
		{
			name: "sould check valid hash",
			password: "invalid1234",
			hash: validHash,
			want: false,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.CheckPasswordHash(tt.password, tt.hash)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("CheckPasswordHash() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("CheckPasswordHash() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("CheckPasswordHash() = %v, want %v", got, tt.want)
			}
		})
	}
}


func TestMakeJWT(t *testing.T) {
	userID, _ := uuid.NewRandom()
	tokenSecret := "this is secret"
	tests := []struct {
		name string
		userID      uuid.UUID
		tokenSecret string
		expiresIn   time.Duration
		want        string
		wantErr     bool
	}{
		{
			name: "sould crate a jwt",
			userID: userID,
			tokenSecret: tokenSecret,
			expiresIn: 1*time.Minute,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.MakeJWT(tt.userID, tt.tokenSecret, tt.expiresIn)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("MakeJWT() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("MakeJWT() succeeded unexpectedly")
			}
			if got == "" {
				t.Errorf("MakeJWT() should not be empty")
			}
		})
	}
}


func TestValidateJWT(t *testing.T) {
	userID, _ := uuid.NewRandom()
	tokenSecret := "secret1234"
	tokenString, _ := auth.MakeJWT(userID, tokenSecret, 1*time.Minute)
	invalidTokenString, _ := auth.MakeJWT(userID, tokenSecret, -1*time.Minute)
	tests := []struct {
		name string // description of this test case
		tokenString string
		tokenSecret string
		want        uuid.UUID
		wantErr     bool
	}{
		{
			name: "should return userID for valid jwt",
			tokenSecret: tokenSecret,
			tokenString: tokenString,
			want: userID,
			wantErr: false,
		},
		{
			name: "should error for expired jwt",
			tokenSecret: tokenSecret,
			tokenString: invalidTokenString,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.ValidateJWT(tt.tokenString, tt.tokenSecret)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ValidateJWT() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ValidateJWT() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("ValidateJWT() = %v, want %v", got, tt.want)
			}
		})
	}
}


func TestGetBearerToken(t *testing.T) {
	token := "mytoken"
	tests := []struct {
		name string
		headers http.Header
		want    string
		wantErr bool
	}{
		{
			name: "should return the token",
			headers: http.Header{"Authorization": []string{"Bearer " + token}},
			want: token,
			wantErr: false,
		},
		{
			name: "should error when the header is empty",
			headers: http.Header{},
			wantErr: true,
		},
		{
			name: "should error when the token does not start with Bearer",
			headers: http.Header{"Authorization": []string{"something invalid"}},
			wantErr: true,
		},
		{
			name: "should error when the token is empty",
			headers: http.Header{"Authorization": []string{"Bearer"}},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.GetBearerToken(tt.headers)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetBearerToken() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetBearerToken() succeeded unexpectedly")
			}
			if got != token {
				t.Errorf("GetBearerToken() = %v, want '%v'", got, tt.want)
			}
		})
	}
}

