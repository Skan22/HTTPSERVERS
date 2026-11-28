package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy_access",
		IssuedAt: jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		Subject: userID.String(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error){
	keyfunc:=func(t *jwt.Token) (any, error) {
            return []byte(tokenSecret), nil}
    
	token,err:= jwt.ParseWithClaims(tokenString,&jwt.RegisteredClaims{},keyfunc)
	if err!=nil{
		return uuid.Nil,err
	}
	sub,err:=token.Claims.GetSubject()
	if err!=nil{
		return uuid.Nil,err
	}
	return uuid.Parse(sub)

}
	 
