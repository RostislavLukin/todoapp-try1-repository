package userstransporthttp

import "todoapp-try1/internal/core/domain"

type UserResponse struct {
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
	Version     int     `json:"version"`
	ID          int     `json:"id"`
}

func NewUserResponse(
	fullName string,
	phoneNumber *string,
	version int,
	id int,
) UserResponse {
	return UserResponse{
		FullName:    fullName,
		PhoneNumber: phoneNumber,
		Version:     version,
		ID:          id,
	}
}

func domainFromDTO(dto CreateUserRequest) domain.User {
	return domain.NewUserUninitialized(
		dto.FullName,
		dto.PhoneNumber,
	)
}

func dtoFromDomain(domain domain.User) UserResponse {
	return UserResponse{
		FullName:    domain.FullName,
		PhoneNumber: domain.PhoneNumber,
		Version:     domain.Version,
		ID:          domain.ID,
	}
}

func usersResponseFromDomains(domains []domain.User) []UserResponse {
	usersResponse := make([]UserResponse, len(domains))

	for i, domain := range domains {
		usersResponse[i] = UserResponse{
			FullName:    domain.FullName,
			PhoneNumber: domain.PhoneNumber,
			Version:     domain.Version,
			ID:          domain.ID,
		}
	}

	return usersResponse
}

