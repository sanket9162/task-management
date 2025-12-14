package utils

import (
	"testing"

)

type TestPayload struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
}

func TestValidate(t *testing.T) {
	test := []struct {
		name string
		payload TestPayload
		wantErr bool

	}{	
		{
			name: "Valid Payload",
			payload: TestPayload{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			wantErr: false,
		},
		{
			name: "Missing Name",
			payload: TestPayload{
				Name:  "",
				Email: "john@example.com",
			},
			wantErr: true,
		},
		{
			name: "Invalid Email",
			payload: TestPayload{
				Name:  "John",
				Email: "not-an-email",
			},
			wantErr: true,
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(&tt.payload)

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

		})
	}

}
