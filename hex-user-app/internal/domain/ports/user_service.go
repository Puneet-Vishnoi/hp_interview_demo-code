package ports

//  (Inbound Port)
type UserService interface {
	RegisterUser(name, email string) error
}
