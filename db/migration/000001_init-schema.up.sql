CREATE TABLE categoria (
  id_categoria INT AUTO_INCREMENT PRIMARY KEY,
  nombre VARCHAR(100) NOT NULL,
  descripcion VARCHAR(255)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE usuario (
  id_usuario INT AUTO_INCREMENT PRIMARY KEY,
  nombre VARCHAR(100) NOT NULL,
  apellidos VARCHAR(100) NOT NULL,
  email VARCHAR(150) NOT NULL UNIQUE,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  contrasena VARCHAR(255) NOT NULL,
  remember_token VARCHAR(255)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE contacto (
  id_contacto INT AUTO_INCREMENT PRIMARY KEY,
  telefono VARCHAR(20),
  correo VARCHAR(150) NOT NULL,
  sitio_web VARCHAR(150),
  ubicacion VARCHAR(150),
  id_usuario INT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_contacto_usuario
    FOREIGN KEY (id_usuario)
    REFERENCES usuario(id_usuario)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE redessociales (
  id_redSocial INT AUTO_INCREMENT PRIMARY KEY,
  nombre VARCHAR(100) NOT NULL,
  detalles VARCHAR(255)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE contactoredessociales (
  id_contacto_redes_sociales INT AUTO_INCREMENT PRIMARY KEY,
  id_contacto INT NOT NULL,
  id_redSocial INT NOT NULL,

  CONSTRAINT fk_crs_contacto
    FOREIGN KEY (id_contacto)
    REFERENCES contacto(id_contacto)
    ON DELETE CASCADE,

  CONSTRAINT fk_crs_redsocial
    FOREIGN KEY (id_redSocial)
    REFERENCES redessociales(id_redSocial)
    ON DELETE CASCADE
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE rol (
  id_rol INT AUTO_INCREMENT PRIMARY KEY,
  nombre VARCHAR(50) NOT NULL
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE usuariorol (
  id_usuarioRol INT AUTO_INCREMENT PRIMARY KEY,
  id_usuario INT NOT NULL,
  id_rol INT NOT NULL,

  CONSTRAINT fk_ur_usuario
    FOREIGN KEY (id_usuario)
    REFERENCES usuario(id_usuario),

  CONSTRAINT fk_ur_rol
    FOREIGN KEY (id_rol)
    REFERENCES rol(id_rol)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE publicacion (
  id_publicacion INT AUTO_INCREMENT PRIMARY KEY,
  id_contacto INT NOT NULL,
  id_categoria INT NOT NULL,
  id_usuario INT NOT NULL,
  estado VARCHAR(50) NOT NULL,
  logo_url VARCHAR(255),
  titulo VARCHAR(150) NOT NULL,
  descripcion TEXT NOT NULL,
  fecha_creacion DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  fecha_aprobacion DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  CONSTRAINT fk_pub_contacto
    FOREIGN KEY (id_contacto)
    REFERENCES contacto(id_contacto),

  CONSTRAINT fk_pub_categoria
    FOREIGN KEY (id_categoria)
    REFERENCES categoria(id_categoria),

  CONSTRAINT fk_pub_usuario
    FOREIGN KEY (id_usuario)
    REFERENCES usuario(id_usuario)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE denuncia (
  id_denuncia INT AUTO_INCREMENT PRIMARY KEY,
  id_usuario INT NOT NULL,
  id_publicacion INT NOT NULL,
  motivo TEXT NOT NULL,
  fecha DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  estado VARCHAR(50) NOT NULL,
  respuesta_admin TEXT,
  fecha_solucion DATETIME NULL,

  CONSTRAINT fk_den_usuario
    FOREIGN KEY (id_usuario)
    REFERENCES usuario(id_usuario),

  CONSTRAINT fk_den_publicacion
    FOREIGN KEY (id_publicacion)
    REFERENCES publicacion(id_publicacion)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE imagen (
  id_imagen INT AUTO_INCREMENT PRIMARY KEY,
  id_publicacion INT NOT NULL,
  url VARCHAR(255) NOT NULL,

  CONSTRAINT fk_img_publicacion
    FOREIGN KEY (id_publicacion)
    REFERENCES publicacion(id_publicacion)
    ON DELETE CASCADE
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE notificacion (
  id_notificacion INT AUTO_INCREMENT PRIMARY KEY,
  id_usuario INT NOT NULL,
  titulo VARCHAR(150) NOT NULL,
  mensaje TEXT NOT NULL,
  fecha DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  leido TINYINT(1) DEFAULT 0,
  id_publicacion INT,
  tipo VARCHAR(50) NOT NULL,

  CONSTRAINT fk_not_usuario
    FOREIGN KEY (id_usuario)
    REFERENCES usuario(id_usuario),

  CONSTRAINT fk_not_publicacion
    FOREIGN KEY (id_publicacion)
    REFERENCES publicacion(id_publicacion)
) ENGINE=InnoDB;

-- -----------------------------------------------------
CREATE TABLE resena (
  id_resena INT AUTO_INCREMENT PRIMARY KEY,
  id_publicacion INT NOT NULL,
  id_usuario INT NOT NULL,
  calificacion INT NOT NULL,
  comentario TEXT,
  fecha DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

  CONSTRAINT fk_res_publicacion
    FOREIGN KEY (id_publicacion)
    REFERENCES publicacion(id_publicacion),

  CONSTRAINT fk_res_usuario
    FOREIGN KEY (id_usuario)
    REFERENCES usuario(id_usuario)
) ENGINE=InnoDB;