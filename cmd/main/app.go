package main

import (
	"FirstBacekendAPI/internal/config"
	"FirstBacekendAPI/internal/user"
	"FirstBacekendAPI/pkg/logging"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/julienschmidt/httprouter"
)

func main() {
	logger := logging.GetLogger()
	logger.Info("create router")
	router := httprouter.New()

	cfg := config.GetConfig()

	//cfgMongo := cfg.MongoDB
	//
	//client, err := mongodb.NewClient(context.Background(), cfgMongo.Host,
	//	cfgMongo.Port, cfgMongo.Username,
	//	cfgMongo.Password, cfgMongo.Database,
	//	cfgMongo.Auth_db)
	//
	//if err != nil {
	//	panic(err)
	//}
	//
	//user1 := user.User{
	//	ID:           "",
	//	Username:     "theartofdevel",
	//	Email:        "myemail@example.com",
	//	PasswordHash: "1234456",
	//}
	//storage := db.NewStorage(client, cfg.MongoDB.Collection, logger)
	//user1ID, err := storage.Create(context.Background(), user1)
	//users, err := storage.FindAll(context.Background())
	//fmt.Println(users)
	//if err != nil {
	//	panic(err)
	//}
	//logger.Info(user1ID)
	handler := user.NewHandler(logger)
	handler.Register(router)

	start(router, cfg)
}

func start(router *httprouter.Router, cfg *config.Config) {
	logger := logging.GetLogger()
	logger.Infof("start server")

	var listener net.Listener
	var listenErr error

	if cfg.Listen.Type == "sock" {
		appDir, err := filepath.Abs(filepath.Dir(os.Args[0]))
		if err != nil {
			logger.Fatal(err)
		}
		logger.Infof("create socket")
		socketPath := path.Join(appDir, "app.sock")
		logger.Debugf("socket path: %s", socketPath)

		logger.Info("Listen unix socket")
		listener, listenErr = net.Listen("unix", socketPath)
	} else {
		logger.Infof("Listen tcp")
		listener, listenErr = net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Listen.BindIp, cfg.Listen.Port))
	}

	if listenErr != nil {
		logger.Fatal(listenErr)
	}
	server := &http.Server{
		Handler:      router,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Fatal(server.Serve(listener))
}
