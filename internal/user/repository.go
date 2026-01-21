package user

import "server/pkg/db"

// Create
// FindByEmail

type UserRepository struct {
	database *db.Db
}

func NewUserRepository(database *db.Db) *UserRepository {
	return &UserRepository{
		database: database,
	}
}

func (userRepository *UserRepository) Create(user *User) (*User, error) {
	result := userRepository.database.DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

func (userRepository *UserRepository) FindByEmail(email string) (*User, error) {
	user := &User{}
	result := userRepository.database.DB.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}
