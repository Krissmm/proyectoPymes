package api

import (
	"net/http"
	"rest/dto"
	"rest/security"
	"strconv"

	"github.com/gin-gonic/gin"
)

// -REQUESTS-

type createPublicacionRequest struct {
	Titulo      string `json:"titulo" binding:"required"`
	Descripcion string `json:"descripcion" binding:"required"`
	IDCategoria int32  `json:"id_categoria" binding:"required"`
	//IDContacto  int32  `json:"id_contacto" binding:"required"`
}

type updatePublicacionRequest struct {
	Titulo      string `json:"titulo" binding:"required"`
	Descripcion string `json:"descripcion" binding:"required"`
}

// -HANDLERS-

func (server *Server) createPublicacion(ctx *gin.Context) {

	var req createPublicacionRequest

	// Convierte el json a struct
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Parametros para sqlc

	authPayload := ctx.MustGet("authorized").(*security.Payload)

	idContacto, err := server.dbtx.GetContactoByUsuario(
		ctx,
		authPayload.UsuarioID,
	)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "El usuario no tiene contacto asociado",
		})
		return
	}
	args := dto.CreatePublicacionParams{
		IDContacto:  idContacto,
		IDCategoria: req.IDCategoria,
		IDUsuario:   authPayload.UsuarioID,
		Titulo:      req.Titulo,
		Descripcion: req.Descripcion,
	}
	// Inserta en BD
	err = server.dbtx.CreatePublicacion(ctx, args)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Publicación creada",
	})
}

func (server *Server) getPublicaciones(ctx *gin.Context) {

	// Consultar todas las publicaciones
	publicaciones, err := server.dbtx.GetPublicaciones(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, publicaciones)
}

// Obtener una publicacion por id
func (server *Server) getPublicacionByID(ctx *gin.Context) {

	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	// Trae publicaciones
	pub, err := server.dbtx.ListPublicaciones(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// Buscar publicacion
	for _, p := range pub {

		if p.IDPublicacion == int32(id) {
			ctx.JSON(http.StatusOK, p)
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{
		"error": "Publicación no encontrada",
	})
}

// Actualizar publicacion
func (server *Server) updatePublicacion(ctx *gin.Context) {

	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	var req updatePublicacionRequest

	// Lee body
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Actualiza con sqlc
	err = server.dbtx.UpdatePublicacion(ctx, dto.UpdatePublicacionParams{
		Titulo:        req.Titulo,
		Descripcion:   req.Descripcion,
		IDPublicacion: int32(id),
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Publicación actualizada",
	})
}

// Elimina publicacion
func (server *Server) deletePublicacion(ctx *gin.Context) {

	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	// Elimina con sqlc
	err = server.dbtx.DeletePublicacion(ctx, int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Publicación eliminada",
	})
}

// -IMAGENES-

func (server *Server) subirImagen(ctx *gin.Context) {

	// Obtiene id de la publicacion
	idParam := ctx.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido",
		})
		return
	}

	// Obtiene archivo del form data
	file, err := ctx.FormFile("imagen")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Imagen requerida",
		})
		return
	}

	// Ruta donde se guarda fisicamente
	filePath := "./uploads/" + file.Filename

	// Url para acceder a la imagen
	url := "http://localhost:8080/uploads/" + file.Filename

	// Guardar archivo fisico
	if err := ctx.SaveUploadedFile(file, filePath); err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// Guardar en base de datos con sqlc
	err = server.dbtx.CreateImagen(ctx, dto.CreateImagenParams{
		IDPublicacion: int32(id),
		Url:           url,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Imagen subida correctamente",
	})
}
