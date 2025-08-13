package ports

//  (Outbound Port)

import "hex-user-app/internal/domain/entity"

type UserRepository interface {
	Save(user *entity.User) error
}
