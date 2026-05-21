package security

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Errores relacionados con tokens
var (
	ErrorInvalidToken = errors.New("Token invalido")
	ErrorExpiredToken = errors.New("Token expirado")
)

// Payload representa el contenido del token JWT/Paseto con datos del usuario
type Payload struct {
	ID        uuid.UUID `json:"id"` // ID único del token
	UsuarioID int32     `json:"usuario_id"`
	Nombre    string    `json:"nombre"`
	Apellidos string    `json:"apellidos"`
	Email     string    `json:"email"`
	Roles     []string  `json:"roles"` // Nuevo campo para roles del usuario
	IssuedAt  time.Time `json:"issued_at"`
	ExpiredAt time.Time `json:"expired_at"`
}

// NewPayload crea un nuevo payload para el token con los datos proporcionados
func NewPayload(usuarioID int32, nombre string, apellidos string, email string, roles []string, duration time.Duration) (*Payload, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	payload := &Payload{
		ID:        tokenID,
		UsuarioID: usuarioID,
		Nombre:    nombre,
		Apellidos: apellidos,
		Email:     email,
		Roles:     roles, // Nuevo lo tuve que crear,signa roles al payload
		IssuedAt:  time.Now(),
		ExpiredAt: time.Now().Add(duration),
	}
	return payload, nil
}

// Valid verifica si el token no ha expirado
func (payload *Payload) Valid() error {
	if time.Now().After(payload.ExpiredAt) {
		return ErrorExpiredToken
	}
	return nil
}
