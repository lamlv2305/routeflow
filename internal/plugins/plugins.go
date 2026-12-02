// Package plugins lists the library plugins routeflow ships with. Each plugin is one
// package under this directory; add a new library by writing a package and listing it here.
package plugins

import (
	"routeflow/internal/plugins/amqp"
	"routeflow/internal/plugins/aws"
	"routeflow/internal/plugins/bun"
	"routeflow/internal/plugins/chi"
	"routeflow/internal/plugins/confluentkafka"
	"routeflow/internal/plugins/connectrpc"
	"routeflow/internal/plugins/databasesql"
	"routeflow/internal/plugins/echo"
	"routeflow/internal/plugins/ent"
	"routeflow/internal/plugins/fiber"
	"routeflow/internal/plugins/franzgo"
	"routeflow/internal/plugins/gin"
	"routeflow/internal/plugins/gocron"
	"routeflow/internal/plugins/goredis"
	"routeflow/internal/plugins/gorillamux"
	"routeflow/internal/plugins/gorm"
	"routeflow/internal/plugins/grpc"
	"routeflow/internal/plugins/kafkago"
	"routeflow/internal/plugins/memcache"
	"routeflow/internal/plugins/mongo"
	"routeflow/internal/plugins/nats"
	"routeflow/internal/plugins/nethttp"
	"routeflow/internal/plugins/pgx"
	"routeflow/internal/plugins/restate"
	"routeflow/internal/plugins/rueidis"
	"routeflow/internal/plugins/sarama"
	"routeflow/internal/plugins/sqlx"
	"routeflow/internal/plugins/temporal"
	"routeflow/internal/plugins/validator"
	"routeflow/internal/rules"
)

// All returns the built-in plugins. Order matters only for sink rules with the same prefix.
func All() []rules.Plugin {
	return []rules.Plugin{
		gin.Plugin,
		echo.Plugin,
		chi.Plugin,
		fiber.Plugin,
		gorillamux.Plugin,
		nethttp.Plugin,
		grpc.Plugin,
		connectrpc.Plugin,
		databasesql.Plugin,
		pgx.Plugin,
		gorm.Plugin,
		sqlx.Plugin,
		bun.Plugin,
		ent.Plugin,
		mongo.Plugin,
		goredis.Plugin,
		rueidis.Plugin,
		memcache.Plugin,
		nats.Plugin,
		kafkago.Plugin,
		sarama.Plugin,
		franzgo.Plugin,
		confluentkafka.Plugin,
		amqp.Plugin,
		aws.Plugin,
		restate.Plugin,
		temporal.Plugin,
		validator.Plugin,
		gocron.Plugin,
	}
}

// Default is the merged rule set of All.
var Default = rules.Merge(All()...)
