package api

import (
	//"database/sql"
	"rest/dto"
	"rest/security"
	"time"

	"github.com/gin-gonic/gin"
	cors "github.com/itsjamie/gin-cors"
)

// Server representa el servidor de la API, con base de datos, router y constructor de tokens
type Server struct {
	//db           *sql.DB
	dbtx         *dto.Queries     // Conexión a la base de datos
	router       *gin.Engine      // Router de Gin para manejar rutas
	tokenBuilder security.Builder // Constructor para tokens de autenticación
}

// NewServer crea una nueva instancia del servidor con la base de datos y el secreto para tokens
func NewServer(dbtx *dto.Queries, secret string) (*Server, error) {
	// Crear el constructor de tokens Paseto con el secreto
	builder, err := security.NewPasetoBuilder(secret)
	if err != nil {
		return nil, err
	}

	// Inicializar el servidor
	server := &Server{
		dbtx:         dbtx,
		tokenBuilder: builder,
	}

	// Configurar el router de Gin
	router := gin.Default()

	// Configuración CORS para permitir solicitudes desde cualquier origen
	router.Use(cors.Middleware(cors.Config{
		Origins:         "*",
		Methods:         "GET,POST,PUT,DELETE",
		RequestHeaders:  "Origin,Authorization,Content-Type",
		ExposedHeaders:  "",
		MaxAge:          50 * time.Second,
		Credentials:     false,
		ValidateHeaders: false,
	}))

	// RUTAS SIN MIDDLEWARE (públicas)
	router.POST("/api/v1/login", server.login) // Solo ruta de login
	router.GET("/api/v1/publicaciones", server.getPublicaciones)
	router.GET("/api/v1/publicaciones/:id", server.getPublicacionByID)

	router.GET("/api/v1/usuarios", server.getUsers)
	router.GET("/api/v1/usuarios/:id", server.getUserByID)

	router.Static("/uploads", "./uploads")

	router.GET("/api/v1/publicaciones/:id/resenas", server.getResenas)

	router.GET("/api/v1/denuncias", server.GetALLDenuncias)
	router.GET("/api/v1/denuncias/:id", server.GetDenunciasById)
	router.GET("/api/v1/publicaciones/:id/denuncias", server.GetDenunciasByPublicacion)
	router.GET("/api/v1/usuarios/:id/denuncias", server.GetDenunciasByUsuario)

	// RUTAS CON MIDDLEWARE (requieren autenticación) Valida tokens activos

	authRoutes := router.Group("/").Use(authMiddleware(server.tokenBuilder))

	authRoutes.POST("/api/v1/publicaciones", server.createPublicacion)
	authRoutes.PUT("/api/v1/publicaciones/:id", server.updatePublicacion)
	authRoutes.DELETE("/api/v1/publicaciones/:id", server.deletePublicacion)

	authRoutes.POST("/api/v1/usuarios", server.createUser)
	authRoutes.PUT("/api/v1/usuarios/:id", server.updateUser)
	authRoutes.DELETE("/api/v1/usuarios/:id", server.deleteUser)

	authRoutes.POST("/api/v1/publicaciones/:id/imagenes", server.subirImagen)

	authRoutes.POST("/api/v1/resenas", server.createResena)
	authRoutes.PUT("/api/v1/resenas/:id", server.updateResena)
	authRoutes.DELETE("/api/v1/resenas/:id", server.deleteResena)

	authRoutes.POST("/api/v1/denuncias", server.createDenuncia)
	authRoutes.PUT("/api/v1/denuncias/:id", server.UpdateDenunciaEstado)
	authRoutes.DELETE("/api/v1/denuncias/:id", server.DeleteDenuncia)

	authRoutes.POST("/api/v1/notificaciones", server.crearNotificacion)
	authRoutes.GET("/api/v1/notificaciones/:id", server.NotificacionById)
	authRoutes.GET("/api/v1/misNotificaciones", server.MisNotificaciones)
	authRoutes.GET("/api/v1/usuarios/:id/notificaciones", server.NotificacionByUsuario)
	authRoutes.PUT("/api/v1/notificaciones/:id/leida", server.MarcarNotificacion)
	authRoutes.DELETE("/api/v1/notificaciones/:id", server.DeleteNotificacion)

	authRoutes.PUT("/api/v1/admin/publicaciones/:id/aprobar", server.AprobarPublicacion)
	authRoutes.PUT("/api/v1/admin/publicaciones/:id/rechazar", server.RechazarPublicacion)
	authRoutes.GET("/api/v1/admin/denuncias/pendientes", server.listarDenunciasPendientes)
	authRoutes.PUT("/api/v1/admin/denuncias/:id/resolver", server.ResolverDenuncia)

	server.router = router
	return server, nil
}

// Start inicia el servidor en la URL especificada
func (server *Server) Start(url string) error {
	return server.router.Run(url)
}

// errorResponse crea una respuesta de error en formato JSON
func errorResponse(err error) gin.H {
	return gin.H{
		"error": err.Error(),
	}
}
