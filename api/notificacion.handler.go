package api

import (
	"database/sql"
	"net/http"
	"rest/dto"
	"rest/security"
	"strconv"

	"github.com/gin-gonic/gin"
)

type createNotificacionRequest struct {
	Titulo        string `json:"titulo" binding:"required"`
	Mensaje       string `json:"mensaje" binding:"required"`
	IDPublicacion int32  `json:"id_publicacion"`
	Tipo          string `json:"tipo" binding:"required"`
}

type UpdateNotificacionRequest struct {
	Estado         string `json:"estado" binding:"required"`
	RespuestaAdmin string `json:"respuesta_admin"`
}

// crear denuncia
func (server *Server) crearNotificacion(ctx *gin.Context) {
	var req createNotificacionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	authPayload := ctx.MustGet("authorized").(*security.Payload)
	args := dto.CrearNotificacionParams{
		IDUsuario: authPayload.UsuarioID,
		Titulo:    req.Titulo,
		Mensaje:   req.Mensaje,
		IDPublicacion: sql.NullInt32{
			Int32: req.IDPublicacion,
			Valid: req.IDPublicacion != 0,
		},
		Tipo: req.Tipo,
	}
	notificacion, err := server.dbtx.CrearNotificacion(ctx, args)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	var lastId, _ = notificacion.LastInsertId()
	ctx.JSON(http.StatusOK, gin.H{"generated_id": lastId})

}

// se obtienen las notificaciones por id
func (server *Server) NotificacionById(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	notificacion, err := server.dbtx.GetNotificacionById(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, notificacion)

}

// aca es para obtener las notificaciones propias por asi decirlo
func (server *Server) MisNotificaciones(ctx *gin.Context) {

	authPayload := ctx.MustGet("authorized").(*security.Payload)
	notificaciones, err := server.dbtx.GetNotificacionByUsuario(
		ctx,
		authPayload.UsuarioID,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, notificaciones)
}

// se obtienen por usuario
func (server *Server) NotificacionByUsuario(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	notificacion, err := server.dbtx.GetNotificacionByUsuario(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, notificacion)
}

// se debe marcar como leida por parte del usuario
func (server *Server) MarcarNotificacion(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	err = server.dbtx.MarcarNotificacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensaje": "Notificacion leida",
	})
}

// se eliminan
func (server *Server) DeleteNotificacion(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	err = server.dbtx.DeleteNotificacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Notificacion eliminada",
	})
}
