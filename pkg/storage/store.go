package storage

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

type Store struct {
	redisConnect *redis.ClusterClient
	dbConnect    *gorm.DB
}

func NewStore(redisConnect *redis.ClusterClient, dbConnect *gorm.DB) (*Store, error) {
	return &Store{redisConnect: redisConnect, dbConnect: dbConnect}, nil
}

func NewDBConnect(dbName, dbDSN string) (*gorm.DB, error) {
	err := createDatabase(dbDSN, dbName)
	if err != nil {
		return nil, err
	}

	dbDSN = dbDSN + "/" + dbName
	// Logger settings and start connection to DB
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second,   // Slow SQL threshold
			LogLevel:                  logger.Silent, // Log level
			IgnoreRecordNotFoundError: true,          // Ignore ErrRecordNotFound error for logger
			ParameterizedQueries:      true,          // Don't include params in the SQL log
			Colorful:                  false,         // Disable color
		},
	)

	// Open connect to db with gorm config
	db, err := gorm.Open(mysql.Open(dbDSN), &gorm.Config{
		AllowGlobalUpdate: true,
		Logger:            newLogger,
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func NewRedisConnect(RedisHost, UserName, Password string, Db int) (*redis.ClusterClient, error) {

	if RedisHost == "" {
		RedisHost = ":6379"
	}

	client := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:    []string{RedisHost},
		Username: UserName,
		Password: Password,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return client, nil
}

// Shutdown close postgres session
func (s *Store) Shutdown() {
	_ = s.redisConnect.Close()
}

func createDatabase(dbDSN, dbName string) error {
	db, err := sql.Open("postgresql", dbDSN+"/")
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			return
		}
	}(db)
	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`;", dbName))
	if err != nil {
		return err
	}
	return nil
}
