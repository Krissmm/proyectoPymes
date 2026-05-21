package security

import (
	"fmt"
	"time"

	"github.com/aead/chacha20poly1305"
	"github.com/o1egl/paseto"
)

// PasetoBuilder implementa la interfaz Builder usando tokens Paseto
type PasetoBuilder struct {
	paseto      *paseto.V2 // Instancia de Paseto v2
	symetricKey []byte     // Llave simétrica para encriptar/desencriptar
}

// NewPasetoBuilder crea un nuevo constructor de tokens Paseto con la llave proporcionada
func NewPasetoBuilder(key string) (Builder, error) {
	if len(key) != chacha20poly1305.KeySize {
		return nil, fmt.Errorf("tamaño de la llave es invalido: debe ser %d caracteres", chacha20poly1305.KeySize)
	}
	builder := &PasetoBuilder{
		paseto:      paseto.NewV2(),
		symetricKey: []byte(key),
	}
	return builder, nil
}

// CreateToken crea un token Paseto con los datos del usuario y duración
func (builder *PasetoBuilder) CreateToken(usuarioID int32, nombre string, apellidos string, email string, roles []string, duration time.Duration) (string, error) {
	payload, err := NewPayload(usuarioID, nombre, apellidos, email, roles, duration)
	if err != nil {
		return "", err
	}
	return builder.paseto.Encrypt(builder.symetricKey, payload, nil)
}

// VerifyToken verifica y desencripta el token Paseto, devolviendo el payload si es válido
func (builder *PasetoBuilder) VerifyToken(token string) (*Payload, error) {
	payload := &Payload{}
	err := builder.paseto.Decrypt(token, builder.symetricKey, payload, nil)
	if err != nil {
		return nil, ErrorInvalidToken
	}
	err = payload.Valid()
	if err != nil {
		return nil, err
	}
	return payload, nil
}
