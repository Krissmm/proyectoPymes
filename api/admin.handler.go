package api

import (
	"database/sql"
	"net/http"
	"rest/dto"
	"rest/security"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (server *Server) AprobarPublicacion(ctx *gin.Context) {
	_ = ctx.MustGet("authorized").(*security.Payload)

	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	err = server.dbtx.AprobarPublicacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensaje": "Publicacion aprobada exitosamente",
	})
}

func (server *Server) RechazarPublicacion(ctx *gin.Context) {
	_ = ctx.MustGet("authorized").(*security.Payload)

	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	err = server.dbtx.RechazarPublicacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensaje": "Publicacion rechazada correctamente",
	})
}

func (server *Server) listarDenunciasPendientes(ctx *gin.Context) {
	denuncias, err := server.dbtx.GetDenunciasPendientes(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, denuncias)
}

type resolveDenunciaRequest struct {
	RespuestaAdmin string `json:"respuesta_admin" binding:"required"`
}

func (server *Server) ResolverDenuncia(ctx *gin.Context) {
	authPayload := ctx.MustGet("authorized").(*security.Payload)

	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	var req resolveDenunciaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	respuestaAdmin := sql.NullString{
		String: req.RespuestaAdmin,
		Valid:  true,
	}
	//aca se verifica que existe
	denuncia, err := server.dbtx.GetDenunciasById(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Denuncia no encontrada"})
		return
	}

	// verificar que esta aun pendiente
	if denuncia.Estado != "pendiente" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "La denuncia ya fue procesada"})
		return
	}

	// actualizar la denuncia
	err = server.dbtx.UpdateDenunciaEstado(ctx, dto.UpdateDenunciaEstadoParams{
		Estado:         "resuelta",
		RespuestaAdmin: respuestaAdmin,
		IDDenuncia:     int32(id),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensaje":      "Denuncia resuelta exitosamente",
		"resuelto_por": authPayload.UsuarioID,
	})
}
