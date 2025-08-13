package service
//   (Domain Service)

import (
    "hex-user-app/internal/domain/entity"
    "hex-user-app/internal/domain/ports"
)

type UserService struct {
    repo ports.UserRepository
}

func NewUserService(r ports.UserRepository) *UserService {
    return &UserService{repo: r}
}

func (s *UserService) RegisterUser(name, email string) error {
    user := &entity.User{Name: name, Email: email}
    return s.repo.Save(user)
}
