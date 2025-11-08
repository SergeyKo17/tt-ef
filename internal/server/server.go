package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/sergeyko17/tt-ef/internal/handlers"
	"github.com/stretchr/testify/assert/yaml"
)

type Config struct {
	Addr int    `yaml:"addr"`
	Host string `yaml:"host"`
}

type Server struct {
	config *Config
	router *chi.Mux
	logger *log.Logger
}

func (srv *Server) loadConfig() {
	// загрузка переменных окружения из env файла
	err := godotenv.Load()
	if err != nil {
		srv.logger.Fatal("error loading .env file: ", err)
	}

	// адрес файла конфигурации
	configPath := os.Getenv("CONFIG_FILE")
	if configPath == "" || configPath == " " {
		srv.logger.Fatal("wrong config fila path: ", err)
	}
	// получение данных из файла конфигурации
	configFile, err := os.ReadFile(configPath)
	if err != nil {
		srv.logger.Fatal("error loading config file: ", err)
	}

	var config Config
	// десериализация данных настроек
	err = yaml.Unmarshal(configFile, &config)
	if err != nil {
		srv.logger.Fatal("wrong data in config file: ", err)
	}

	srv.config = &config
}

// получение роутера через интерфейс
func (srv *Server) getRouter() {
	newRouter := handlers.NewRouter()

	router := Routing.GetRouter(newRouter)
	srv.router = router
}

// тоже возможно, возвращать ошибку
func New(logger *log.Logger) *Server {
	// создание экземпляяра сервера
	var srv Server

	// получение настроек сервера из файла config
	srv.loadConfig()

	// получение роутера
	srv.getRouter()

	srv.logger = logger

	return &srv
}

// возможно, возвращать ошибку
func (srv *Server) Run() {
	server := http.Server{
		Addr:     fmt.Sprintf("%s:%d", srv.config.Host, srv.config.Addr),
		Handler:  srv.router,
		ErrorLog: srv.logger,
	}

	// добавить greateful shutdown
	// эндпоинты контроля здоровья
	if err := server.ListenAndServe(); err != nil {
		srv.logger.Fatal("starting server error: ", err)
	}
}
