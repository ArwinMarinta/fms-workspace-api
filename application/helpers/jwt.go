package helpers

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const jwtIssuer = "fms-workspace-api"

type JWTClaims struct {
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret     []byte
	expiration time.Duration
}

func NewJWTManager(
	secret string,
	expiration string,
) (*JWTManager, error) {
	if len(secret) < 32 {
		return nil, errors.New(
			"JWT secret must contain at least 32 bytes",
		)
	}

	duration, err := time.ParseDuration(expiration)

	if err != nil || duration <= 0 {
		return nil, errors.New(
			"invalid JWT expiration configuration",
		)
	}

	return &JWTManager{
		secret:     []byte(secret),
		expiration: duration,
	}, nil
}

func (j *JWTManager) GenerateToken(
	userID uuid.UUID,
) (string, error) {
	now := time.Now().UTC()

	claims := JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: userID.String(),

			Issuer: jwtIssuer,

			ID: uuid.NewString(),

			IssuedAt: jwt.NewNumericDate(now),

			ExpiresAt: jwt.NewNumericDate(
				now.Add(j.expiration),
			),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(j.secret)
}

func (j *JWTManager) ValidateToken(
	tokenString string,
) (*JWTClaims, error) {
	claims := &JWTClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,

		func(token *jwt.Token) (any, error) {
			return j.secret, nil
		},

		jwt.WithValidMethods(
			[]string{
				jwt.SigningMethodHS256.Alg(),
			},
		),

		jwt.WithIssuer(jwtIssuer),

		jwt.WithExpirationRequired(),
	)

	if err != nil || !token.Valid {
		return nil, errors.New(
			"invalid or expired access token",
		)
	}

	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, errors.New(
			"invalid token subject",
		)
	}

	return claims, nil
}

func (j *JWTManager) ExpiresIn() int64 {
	return int64(j.expiration.Seconds())
}
