module shop

go 1.22

require github.com/gin-gonic/gin v0.0.0

replace github.com/gin-gonic/gin => ../stubs/gin

require go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.0.0

replace go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp => ../stubs/otelhttp

require (
	github.com/nats-io/nats.go v0.0.0
	github.com/redis/go-redis/v9 v9.0.0
	golang.org/x/sync v0.0.0
)

replace (
	github.com/nats-io/nats.go => ../stubs/nats
	github.com/redis/go-redis/v9 => ../stubs/redis
	golang.org/x/sync => ../stubs/xsync
)

require github.com/labstack/echo/v4 v4.0.0

replace github.com/labstack/echo/v4 => ../stubs/echo

require github.com/go-chi/chi/v5 v5.0.0

replace github.com/go-chi/chi/v5 => ../stubs/chi

require github.com/gofiber/fiber/v2 v2.0.0

replace github.com/gofiber/fiber/v2 => ../stubs/fiber

require github.com/gorilla/mux v0.0.0

replace github.com/gorilla/mux => ../stubs/mux
require (
	connectrpc.com/connect v1.0.0
	google.golang.org/grpc v1.0.0
)

replace (
	connectrpc.com/connect => ../stubs/connect
	google.golang.org/grpc => ../stubs/grpc
)

require github.com/go-co-op/gocron/v2 v2.0.0

replace github.com/go-co-op/gocron/v2 => ../stubs/gocron

require (
	github.com/IBM/sarama v0.0.0
	github.com/jackc/pgx/v5 v5.0.0
	github.com/segmentio/kafka-go v0.0.0
	gorm.io/gorm v0.0.0
)

replace (
	github.com/IBM/sarama => ../stubs/sarama
	github.com/jackc/pgx/v5 => ../stubs/pgx
	github.com/segmentio/kafka-go => ../stubs/kafkago
	gorm.io/gorm => ../stubs/gorm
)
