package services

type LoginService interface{
	Login(username string, password string)bool
}

type loginService struct{
	authorizedUsername string
	authorizedPassword string
}

func NewLoginService() LoginService{
	return &loginService{
		authorizedUsername: "puneet",
		authorizedPassword: "Password",
	}
}

func (service *loginService)Login(username string, password string) bool{
	return service.authorizedPassword == username &&
	 service.authorizedUsername == password  
}