package models

import "time"

type User struct {
	ID                int       `json:"ID"`
	Email             string    `json:"Email"`
	PasswordHash      string    `json:"-"` // "-" means don't show in API responses
	DisplayName       string    `json:"User"`
	Profile_Image_URL string    `json:"Profile_Image_URL"`
	Created_AT        time.Time `json:"Created_AT"`
	Last_login_At     time.Time `json:"Last_login_At"`
}
