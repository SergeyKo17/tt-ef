package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type Config struct {
	Addr int    `yaml:"addr"`
	Host string `yaml:"host"`
}

type Server struct {
	config *Config
	//database *pgx.Conn
	router *chi.Mux
	logger *log.Logger
}

func (srv *Server) loadConfig() {
	// получение конфигураций сервера
	addrRAW := os.Getenv("API_PORT")
	if addrRAW == "" || addrRAW == " " {
		srv.logger.Fatal("wrong api port")
	}

	host := os.Getenv("API_HOST")
	if host == "" || host == " " {
		srv.logger.Fatal("wrong api host")
	}

	addr, err := strconv.Atoi(addrRAW)
	if err != nil {
		srv.logger.Fatal(err.Error())
	}

	// var config Config
	// config.Addr = addr
	// config.Host = host
	// fmt.Println(config.Addr, config.Host)

	srv.config = &Config{
		Addr: addr,
		Host: host,
	}
}

// тоже возможно, возвращать ошибку
func NewApp(router *chi.Mux, logger *zap.Logger) *Server {
	// создание экземпляяра сервера
	var srv Server
	srv.router = router
	srv.logger = zap.NewStdLog(logger)

	// получение настроек сервера из файла config
	srv.loadConfig()

	return &srv
}

// возможно, возвращать ошибку
func (srv *Server) Run() *http.Server {
	server := http.Server{
		Addr:     fmt.Sprintf("%s:%d", srv.config.Host, srv.config.Addr),
		Handler:  srv.router,
		ErrorLog: srv.logger,
	}

	// добавить greateful shutdown
	// эндпоинты контроля здоровья
	srv.logger.Printf("Starting server on %s", server.Addr)

	return &server
	// if err := server.ListenAndServe(); err != nil {
	// 	srv.logger.Fatal("starting server error: ", err)
	// }
}
