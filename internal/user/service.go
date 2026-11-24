package user

import (
	"context"
	"errors"
	"fmt"
	"notes-auth/internal/auth"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo  *UserRepo
	JwtSecret string
}

func GetUserService(r *UserRepo, jwtSecret string) *UserService {
	return &UserService{UserRepo: r, JwtSecret: jwtSecret}
}

type RegisterUserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token string     `json:"token"`
	User  PublicUser `json:"user"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (uS *UserService) RegisterUser(ctx context.Context, rUser RegisterUserInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(rUser.Email))
	password := strings.ToLower(strings.TrimSpace(rUser.Password))

	if email == "" || password == "" {
		return AuthResult{}, errors.New("Email and password are required")
	}

	if len(password) < 6 {
		return AuthResult{}, errors.New("Password must be 6 characters or more")
	}

	_, err := uS.UserRepo.GetUserByEmail(ctx, email)
	if err == nil {
		return AuthResult{}, errors.New("Email already registered")
	}

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return AuthResult{}, err
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("Password harshing failed : %w", err)
	}
	now := time.Now().UTC()
	u := User{
		Email:     rUser.Email,
		PassWordH: string(hashBytes),
		Role:      "user",
		CreatedOn: now,
		UpdatedOn: now,
	}

	created, err := uS.UserRepo.Create(ctx, u)
	if err != nil {
		return AuthResult{}, err
	}

	token, err := auth.CreateToken(uS.JwtSecret, created.ID.Hex(), created.Role)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Token: token,
		User:  ToPublicUser(created),
	}, nil

}

func (uS *UserService) Login(ctx context.Context, lInput LoginInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(lInput.Email))
	password := strings.ToLower(strings.TrimSpace(lInput.Password))

	if email == "" || password == "" {
		return AuthResult{}, errors.New("Email and password are required")
	}

	if len(password) < 6 {
		return AuthResult{}, errors.New("Password must be 6 characters or more")
	}
	u, err := uS.UserRepo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return AuthResult{}, fmt.Errorf("Email not registered")
		}
		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PassWordH), []byte(password)); err != nil {
		return AuthResult{}, fmt.Errorf("Invalid password!")
	}

	token, err := auth.CreateToken(uS.JwtSecret, u.ID.Hex(), u.Role)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:  ToPublicUser(u),
		Token: token,
	}, nil

}
