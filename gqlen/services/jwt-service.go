package services

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService interface {
	GenerateToken(name string, role string) string
	ValidateToken(tokenStrng string) (*jwt.Token, error)
}

type jwtCustomClaims struct {
	Name string `json:"name"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type jwtService struct {
	secretKey string
	issuer    string
}

func NewJWTService() JWTService {
	return &jwtService{
		secretKey: getSecretKey(),
		issuer:    "github.com/Puneet-Vishnoi/issuer",
	}
}

func getSecretKey() string{
	secret := os.Getenv("JWT_SECRET")
	if secret == ""{
		secret = "Secret"
	}
	return secret
}

func (jwtSrv *jwtService) GenerateToken(username string, role string) string {
	claims := &jwtCustomClaims{
		username,
		role,
		jwt.RegisteredClaims{
			ExpiresAt:  jwt.NewNumericDate(time.Now().Add(time.Hour * 72)),
			Issuer:    jwtSrv.issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	t, err := token.SignedString([]byte(jwtSrv.secretKey))
	if err != nil{
		panic(err)
	}
	return t
}


func (jwtSrv *jwtService) ValidateToken(tokenString string)(*jwt.Token, error){
	return jwt.Parse(tokenString, func(token *jwt.Token)(interface{}, error){
		// siging method validation
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok{
			return nil, fmt.Errorf("unexpected siging method: %v", token.Header["alg"])
		}

		return []byte(jwtSrv.secretKey), nil
	})
}