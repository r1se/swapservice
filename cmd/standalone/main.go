package main

import (
	"flag"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/grpclog"
	"io"
	"net"
	"os"
	"os/signal"
	"strconv"
	"swapservice/insecure"
	"swapservice/internal/app"
	"swapservice/internal/config"
	"swapservice/internal/logger"
	"swapservice/pkg/messaging"
	"swapservice/pkg/storage"
	swapservice "swapservice/protofile"
	"syscall"
	"time"
)

func main() {

	//TODO docker-compose for start
	//TODO test
	//TODO go docs

	//Read config
	flag.Parse()
	conf := config.ReadConfig()

	// Add logger
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = conf.LogLevel
	}
	log := logger.NewLogger(conf.LogFile, logLevel)
	grpclog.SetLoggerV2(grpclog.NewLoggerV2(os.Stdout, io.Discard, io.Discard))
	defer recoverFromPanic(log)

	// Start network listen
	addr := conf.GRPCApiHost + ":" + strconv.Itoa(conf.GRPCApiPort)
	grpcGatewayAddr := conf.RESTApiHost + ":" + strconv.Itoa(conf.RESTApiPort)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Errorf("Failed to listen network, error: %v", err)
		os.Exit(1)
	}

	// Add NATS connection
	natsConn, err := messaging.NewMessagingConnect(fmt.Sprintf("nats://%v:%v@%v:%v", conf.NatsUser, conf.NatsPassword, conf.NatsHost, conf.NatsPort))
	if err != nil {
		log.Errorf("Failed connect to Nats: %v", err)
		//os.Exit(1)
	}

	// Add DB address from env or config
	var dbHostName, dbPort, dbUserName, dbPass, dbName string
	pgDSN := ""
	dbHostName = os.Getenv("PGSQL_HOSTNAME")
	if dbHostName == "" {
		dbHostName = conf.PgSQLHost
	}
	dbPort = os.Getenv("PGSQL_PORT")
	if dbPort == "" {
		dbPort = conf.PgSQLPort
	}
	dbUserName = os.Getenv("MYSQL_USERNAME")
	if dbUserName == "" {
		dbUserName = conf.PgSQLLogin
	}
	dbPass = os.Getenv("MYSQL_PASSWORD")
	if dbPass == "" {
		dbPass = conf.PgSQLPassword
	}
	pgDSN = dbUserName + ":" + dbPass + "@(" + dbHostName + ":" + dbPort + ")"

	dbName = os.Getenv("MYSQL_DATABASE")
	if dbName == "" {
		dbName = conf.PgSQLDB
	}

	// Add Redis for store
	redisStorage, err := storage.NewRedisConnect(conf.RedisHost+":"+strconv.Itoa(conf.RedisPort), conf.RedisUsername, conf.RedisPassword, 0)
	if err != nil {
		log.Errorf("Failed connect to Redis: %v", err)
		//os.Exit(1)
	} else {
		log.Infof("Redis server connect to %v", conf.RedisHost+":"+strconv.Itoa(conf.RedisPort))
	}

	//Start storage
	dbConnect, err := storage.NewDBConnect(dbName, pgDSN)
	if err != nil {
		log.Errorf("Failed connect to DB: %v", err)
		//os.Exit(1)
	}

	store, err := storage.NewStore(redisStorage, dbConnect)
	if err != nil {
		log.Errorf("Failed create store package: %v", err)
		//os.Exit(1)
	}

	//Add deduplication time
	swapTTL := time.Duration(conf.DeduplicationTimeInMS) * time.Millisecond
	log.Infof("swap deduplication TTL is %v", swapTTL)

	//Create app
	ourApp := app.New(log, store, natsConn, redisStorage)
	var newServer *grpc.Server
	newServer = grpc.NewServer(grpc.Creds(credentials.NewServerTLSFromCert(&insecure.Cert)))
	swapservice.RegisterSwapserviceServer(newServer, ourApp)
	grpc_prometheus.Register(newServer)

	// Serve gRPC Server
	log.Infof("Serving gRPC on https://%v", addr)
	go func() {
		err = newServer.Serve(lis)
		if err != nil {
			log.Errorf("Failed to server gRPC: %v", err)
			os.Exit(1)
		}
	}()

	// Serve http gateway
	err = app.StartGateway("dns:///"+addr, grpcGatewayAddr, log, store, natsConn, swapTTL)
	if err != nil {
		log.Errorf("Failed to start gateway: %v", err)
		os.Exit(1)
	}

	// Get termination signal
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
}

func recoverFromPanic(log logger.Logger) {
	if r := recover(); r != nil {
		log.Errorf("Recovered from panic: %v", r)
	}
}
