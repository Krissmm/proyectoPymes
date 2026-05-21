package security

import "time"

// Builder es una interfaz para construir y verificar tokens de autenticación
type Builder interface {
	// CreateToken crea un nuevo token con los datos del usuario y duración especificada
	CreateToken(usuarioID int32, nombre string, apellidos string, email string, roles []string, duration time.Duration) (string, error)
	// VerifyToken verifica la validez del token y devuelve el payload si es válido
	VerifyToken(token string) (*Payload, error)
}
