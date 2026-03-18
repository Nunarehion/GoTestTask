package usecase

import (
	"app/internal/user/models"
	"app/internal/utils"
)

type UserRepository interface {
	AddNewUser(user *models.EntUser) (int, error)
	GetUser(id int) (*models.DaoUser, error)
	UpdateUserEmail(id int, email string) error
	SearchUserFromEmail(email string) (int, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser - создает пользователя или возвращает существующего
func (self *UserService) CreateUser(name, email, password string) (*models.DaoUser, bool, error) {
	// 1. Валидация
	if err := utils.ValidateEmail(email); err != nil {
		return nil, false, err
	}

	// 2. Проверка существования
	existingID, err := self.repo.SearchUserFromEmail(email)

	// Если пользователь уже существует
	if err == nil && existingID != 0 {
		// Получаем полные данные существующего пользователя
		existingUser, err := self.repo.GetUser(existingID)
		if err != nil {
			return nil, false, err
		}
		// Возвращаем существующего пользователя и флаг false (не создан)
		return existingUser, false, nil
	}

	// 3. Хеширование пароля
	passwordHash := utils.HashPass(password)

	// 4. Создание пользователя
	user := &models.EntUser{
		Name:     name,
		Email:    email,
		Password: passwordHash,
	}

	// 5. Сохранение в БД
	id, err := self.repo.AddNewUser(user)
	if err != nil {
		return nil, false, err
	}

	// 6. Получаем созданного пользователя
	newUser, err := self.repo.GetUser(id)
	if err != nil {
		return nil, false, err
	}

	return newUser, true, nil
}
