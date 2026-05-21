package api

import (
	"database/sql"
	"net/http"
	"rest/dto"
	"rest/security"
	"strconv"

	"github.com/gin-gonic/gin"
)

//--REQUESTS--

// estructuras
type createResenaRequest struct {
	IDPublicacion int32  `json:"id_publicacion" binding:"required"`
	Calificacion  int32  `json:"calificacion" binding:"required"`
	Comentario    string `json:"comentario"`
}

type updateResenaRequest struct {
	Calificacion int32  `json:"calificacion" binding:"required"`
	Comentario   string `json:"comentario"`
}

// -HANDLERS-

func (server *Server) createResena(ctx *gin.Context) {
	var req createResenaRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// validar rango
	if req.Calificacion < 1 || req.Calificacion > 5 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Calificación inválida"})
		return
	}

	authPayload := ctx.MustGet("authorized").(*security.Payload)

	args := dto.CreateResenaParams{
		IDPublicacion: req.IDPublicacion,
		IDUsuario:     authPayload.UsuarioID,
		Calificacion:  req.Calificacion,
		Comentario: sql.NullString{
			String: req.Comentario,
			Valid:  req.Comentario != "",
		},
	}

	err := server.dbtx.CreateResena(ctx, args)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Reseña creada"})
}

// reseñas por publicacion
func (server *Server) getResenas(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	resenas, err := server.dbtx.GetResenasByPublicacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, resenas)
}

// actualizar
func (server *Server) updateResena(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req updateResenaRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// validar rango
	if req.Calificacion < 1 || req.Calificacion > 5 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Calificación inválida"})
		return
	}

	args := dto.UpdateResenaParams{
		Calificacion: req.Calificacion,
		Comentario: sql.NullString{
			String: req.Comentario,
			Valid:  req.Comentario != "",
		},
		IDResena: int32(id),
	}

	err = server.dbtx.UpdateResena(ctx, args)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Reseña actualizada"})
}

// eliminar
func (server *Server) deleteResena(ctx *gin.Context) {
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	err = server.dbtx.DeleteResena(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Reseña eliminada"})
}
