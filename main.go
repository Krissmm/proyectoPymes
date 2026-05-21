package main

//de momento solo pa iniciart

import (
	"database/sql"
	"log"
	"rest/api"
	"rest/dto"
	"rest/utils"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// Cargar configuración
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal("Error, no se puede cargar la configuración:", err)
	}

	// Conectar a la base de datos
	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("Error, no se pudo conectar a la base de datos:", err)
	}
	defer conn.Close()

	// Verificar conexión
	if err = conn.Ping(); err != nil {
		log.Fatal("Error, no se puede conectar a la base de datos:", err)
	}

	// Crear Queries
	dbtx := dto.New(conn)

	// Crear servidor
	server, err := api.NewServer(dbtx, config.Secret)
	if err != nil {
		log.Fatal("No se puede iniciar el servidor:", err)
	}

	// Iniciar servidor
	err = server.Start(config.ServerURL)
	if err != nil {
		log.Fatal("Error al iniciar el servidor:", err)
	}
}
