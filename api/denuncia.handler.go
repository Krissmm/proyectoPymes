package api

import (
	"database/sql"
	"net/http"
	"rest/dto"
	"rest/security"
	"strconv"

	"github.com/gin-gonic/gin"
)

type createDenunciaRequest struct {
	IDPublicacion int32  `json:"id_publicacion" binding:"required"`
	Motivo        string `json:"motivo" binding:"required"`
}

type UpdateDenunciaEstadoRequest struct {
	Estado         string `json:"estado" binding:"required"`
	RespuestaAdmin string `json:"respuesta_admin"`
}

// crear denuncia
func (server *Server) createDenuncia(ctx *gin.Context) {
	var req createDenunciaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	authPayload := ctx.MustGet("authorized").(*security.Payload)
	args := dto.CrearDenunciaParams{
		IDPublicacion: req.IDPublicacion,
		IDUsuario:     authPayload.UsuarioID,
		Motivo:        req.Motivo,
		Estado:        "pendiente",
	}
	denuncia, err := server.dbtx.CrearDenuncia(ctx, args)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	var lastId, _ = denuncia.LastInsertId()
	ctx.JSON(http.StatusOK, gin.H{"generated_id": lastId})

}

// se obtienen denuncias por id
func (server *Server) GetDenunciasById(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	denuncia, err := server.dbtx.GetDenunciasById(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, denuncia)

}

// se obtienen todas las denuncias
func (server *Server) GetALLDenuncias(ctx *gin.Context) {
	denuncia, err := server.dbtx.GetALLDenuncias(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, denuncia)
}

// se obtienen por publicacion tambien
func (server *Server) GetDenunciasByPublicacion(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	denuncia, err := server.dbtx.GetDenunciasByPublicacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, denuncia)
}

// se obtienen por usuario
func (server *Server) GetDenunciasByUsuario(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	denuncia, err := server.dbtx.GetDenunciasByUsuario(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, denuncia)
}

// actualizar estado de la denuncia
func (server *Server) UpdateDenunciaEstado(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32) //esto es para que se pase de string a decimal

	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	var req UpdateDenunciaEstadoRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	args := dto.UpdateDenunciaEstadoParams{
		Estado: req.Estado,
		RespuestaAdmin: sql.NullString{
			String: req.RespuestaAdmin,
			Valid:  req.RespuestaAdmin != "",
		},
		IDDenuncia: int32(id),
	}
	err = server.dbtx.UpdateDenunciaEstado(ctx, args)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"mensaje": "se actualizo la denuncia de forma exitosa",
	})
}

// se eliminan
func (server *Server) DeleteDenuncia(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	err = server.dbtx.DeleteDenuncia(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Denuncia eliminada",
	})
}
