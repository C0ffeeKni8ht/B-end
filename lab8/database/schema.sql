CREATE DATABASE IF NOT EXISTS assembler_db
    CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE assembler_db;

DROP TABLE IF EXISTS element_parameters;
DROP TABLE IF EXISTS elements;
DROP TABLE IF EXISTS parameters;
DROP TABLE IF EXISTS categories;

CREATE TABLE categories (
                            id INT AUTO_INCREMENT PRIMARY KEY,
                            name VARCHAR(300) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE elements (
                          id INT AUTO_INCREMENT PRIMARY KEY,
                          name VARCHAR(300) NOT NULL,
                          syntax VARCHAR(300) NOT NULL,
                          example VARCHAR(300) NOT NULL,
                          category_id INT NOT NULL,
                          photo VARCHAR(255) NULL,
                          FOREIGN KEY (category_id) REFERENCES categories(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE parameters (
                            id INT AUTO_INCREMENT PRIMARY KEY,
                            name VARCHAR(300) NOT NULL,
                            units VARCHAR(300) NOT NULL DEFAULT ''
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE element_parameters (
                                    id INT AUTO_INCREMENT PRIMARY KEY,
                                    element_id INT NOT NULL,
                                    parameter_id INT NOT NULL,
                                    value VARCHAR(300) NOT NULL,
                                    FOREIGN KEY (element_id) REFERENCES elements(id) ON DELETE CASCADE,
                                    FOREIGN KEY (parameter_id) REFERENCES parameters(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS users (
                                     id INT AUTO_INCREMENT PRIMARY KEY,
                                     login VARCHAR(50) NOT NULL UNIQUE,
                                     password_hash VARCHAR(255) NOT NULL,
                                     created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;