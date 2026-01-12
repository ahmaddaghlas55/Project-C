package models
type Role struct {

	ID                  int         `json:"ID"`
	Name				string		`json:"Name"`

}
//for type safty:
const
(
	RoleUser 	= "user"
	RoleAdmin 	= "admin"
) 