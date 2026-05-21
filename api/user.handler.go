package api

import (
	"database/sql"
	"net/http"
	"rest/dto"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// loginRequest representa la solicitud de login con email y contraseña
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse es la respuesta del login con token y payload
type LoginResponse struct {
	AccessToken string          `json:"access_token"`
	Payload     loginPayloadDTO `json:"payload"`
}

// loginPayloadDTO contiene los datos del usuario en el payload del token
type loginPayloadDTO struct {
	UsuarioID int32    `json:"usuario_id"`
	Nombre    string   `json:"nombre"`
	Apellidos string   `json:"apellidos"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
}

// login maneja la solicitud de login del usuario
func (server *Server) login(ctx *gin.Context) {
	var req loginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Obtener usuario por email (ahora devuelve GetUserByEmailRow)
	user, err := server.dbtx.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// Verificar contraseña
	if user.Contrasena != req.Password {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
		return
	}

	// Convertir roles de string a slice
	var rolesSlice []string

	rolesString := string(user.Roles.([]byte))

	if rolesString != "" {

		rolesSlice = strings.Split(rolesString, ",")

		// Limpiar espacios
		for i, rol := range rolesSlice {
			rolesSlice[i] = strings.TrimSpace(rol)
		}

	} else {
		rolesSlice = []string{"usuario"}
	}

	// Generar token (24 horas de duración)
	accessToken, err := server.tokenBuilder.CreateToken(
		user.IDUsuario,
		user.Nombre,
		user.Apellidos,
		user.Email,
		rolesSlice,
		time.Hour*24,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// Respuesta exitosa
	resp := LoginResponse{
		AccessToken: accessToken,
		Payload: loginPayloadDTO{
			UsuarioID: user.IDUsuario,
			Nombre:    user.Nombre,
			Apellidos: user.Apellidos,
			Email:     user.Email,
			Roles:     rolesSlice,
		},
	}

	ctx.JSON(http.StatusOK, resp)
}

// CRUD: Handlers
type createUserRequest struct {
	Nombre     string `json:"nombre" binding:"required"`
	Apellidos  string `json:"apellidos" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Contrasena string `json:"contrasena" binding:"required"`
}

type updateUserRequest struct {
	Nombre    string `json:"nombre" binding:"required"`
	Apellidos string `json:"apellidos" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
}

func (server *Server) createUser(ctx *gin.Context) {
	var req createUserRequest

	// Convierte el JSON a struct
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Prepara parámetros para sqlc
	args := dto.CreateUserParams{
		Nombre:     req.Nombre,
		Apellidos:  req.Apellidos,
		Email:      req.Email,
		Contrasena: req.Contrasena,
	}

	// Inserta en la BD
	err := server.dbtx.CreateUser(ctx, args)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Usuario creado exitosamente",
	})
}

func (server *Server) getUsers(ctx *gin.Context) {
	// Consultar todos los usuarios
	usuarios, err := server.dbtx.GetUsers(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, usuarios)
}

func (server *Server) getUserByID(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	// Obtiene usuario por ID
	usuario, err := server.dbtx.GetUserByID(ctx, int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Usuario no encontrado",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, usuario)
}

func (server *Server) updateUser(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	var req updateUserRequest

	// Lee body
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Actualiza con sqlc
	err = server.dbtx.UpdateUser(ctx, dto.UpdateUserParams{
		Nombre:    req.Nombre,
		Apellidos: req.Apellidos,
		Email:     req.Email,
		IDUsuario: int32(id),
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Usuario actualizado exitosamente",
	})
}

func (server *Server) deleteUser(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	// Elimina con sqlc
	err = server.dbtx.DeleteUser(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Usuario eliminado exitosamente",
	})
}
