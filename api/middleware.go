package api

import (
	"errors"
	"net/http"
	"rest/security"
	"strings"

	"github.com/gin-gonic/gin"
)

// authMiddleware es un middleware de autenticación que verifica el token JWT en la cabecera Authorization.
// Utiliza un builder de tokens para validar el token y establece el payload en el contexto si es válido.
func authMiddleware(token security.Builder) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Obtener la cabecera de autorización
		authHeader := ctx.GetHeader("authorization")
		if len(authHeader) == 0 {
			err := errors.New("Token no suministrado en la cabecera")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		// Dividir la cabecera en campos (tipo y token)
		fields := strings.Fields(authHeader)
		if len(fields) < 2 {
			err := errors.New("Formato del token invalido")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		// Verificar que el tipo de autorización sea Bearer
		if strings.ToLower(fields[0]) != "bearer" {
			err := errors.New("tipo de autorizacion no soportado")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		// Extraer el token de acceso
		accessToken := fields[1]

		// Verificar el token usando el builder
		payload, err := token.VerifyToken(accessToken)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		// Establecer el payload en el contexto para uso posterior
		ctx.Set("authorized", payload)
		ctx.Next()

	}
}
