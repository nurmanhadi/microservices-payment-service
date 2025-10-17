package env

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type dbConfig struct {
	Host         string
	Port         string
	Username     string
	Password     string
	Name         string
	MaxIdleConns int
	MaxPoolConns int
	MaxLifetime  int
}
type midtransConfig struct {
	MerchantID string
	ClientKey  string
	ServerKey  string
}
type brokerConfig struct {
	VirtualHost string
	Host        string
	Port        string
	Username    string
	Password    string
	Exchange    struct {
		Payment string
	}
	RouteKey struct {
		PaymentCreated string
	}
	Queue struct {
		PaymentConsumer string
	}
}
type envConfig struct {
	Midtrans midtransConfig
	DB       dbConfig
	Broker   brokerConfig
}

var CONF envConfig

func Setup() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("failed to load env: %s", err)
	}
	envDB := dbConfig{
		Host:         os.Getenv("DB_HOST"),
		Port:         os.Getenv("DB_PORT"),
		Username:     os.Getenv("DB_USERNAME"),
		Password:     os.Getenv("DB_PASSWORD"),
		Name:         os.Getenv("DB_DATABASE"),
		MaxIdleConns: envAsInt(os.Getenv("DB_MAX_IDLE_CONNS"), 5),
		MaxPoolConns: envAsInt(os.Getenv("DB_MAX_POOL_CONNS"), 10),
		MaxLifetime:  envAsInt(os.Getenv("DB_CONN_MAX_LIFETIME"), 300),
	}
	envMidtrans := midtransConfig{
		MerchantID: os.Getenv("MIDTRANS_MERCHANT_ID"),
		ClientKey:  os.Getenv("MIDTRANS_CLIENT_KEY"),
		ServerKey:  os.Getenv("MIDTRANS_SERVER_KEY"),
	}
	envBroker := brokerConfig{
		VirtualHost: os.Getenv("BROCKER_VIRTUAL_HOSTS"),
		Host:        os.Getenv("BROKER_HOST"),
		Port:        os.Getenv("BROKER_PORT"),
		Username:    os.Getenv("BROKER_USERNAME"),
		Password:    os.Getenv("BROKER_PASSWORD"),
		Exchange: struct{ Payment string }{
			Payment: os.Getenv("BROKER_EXCHANGE_PAYMENT"),
		},
		RouteKey: struct{ PaymentCreated string }{
			PaymentCreated: os.Getenv("BROCKER_ROUTE_PAYMENT_CREATED"),
		},
		Queue: struct{ PaymentConsumer string }{
			PaymentConsumer: os.Getenv("BROKER_QUEUE_PAYMENT"),
		},
	}
	CONF.DB = envDB
	CONF.Midtrans = envMidtrans
	CONF.Broker = envBroker
}
func envAsInt(value string, defaultValue int) int {
	newValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return newValue
}
