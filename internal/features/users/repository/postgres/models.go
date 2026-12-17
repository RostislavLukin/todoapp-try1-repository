package userspostgres

import "todoapp-try1/internal/core/domain"

type UserModel struct {
	FullName    string
	PhoneNumber *string
	Version     int
	ID          int
}

func userDomainsFromModels(models []UserModel) []domain.User {
	userDomains := make([]domain.User, len(models))

	for i, model := range models {
		userDomains[i] = domain.NewUser(
			model.FullName,
			model.PhoneNumber,
			model.Version,
			model.ID,
		)
	}

	return userDomains
}

func userDomainFromModel(userModel UserModel) domain.User {
	return domain.NewUser(
		userModel.FullName,
		userModel.PhoneNumber,
		userModel.Version,
		userModel.ID,
	)
}
