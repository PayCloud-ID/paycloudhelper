module github.com/PayCloud-ID/paycloudhelper

go 1.26.0

toolchain go1.26.12

require (
	dario.cat/mergo v1.0.2
	github.com/bytedance/sonic v1.15.0
	github.com/getsentry/sentry-go v0.43.0
	github.com/go-redsync/redsync/v4 v4.16.0
	github.com/joho/godotenv v1.5.1
	github.com/kataras/golog v0.1.13
	github.com/kataras/pio v0.0.14
	github.com/rabbitmq/amqp091-go v1.14.0
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc v1.48.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.48.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.48.0
	go.opentelemetry.io/otel/metric v1.48.0
	go.opentelemetry.io/otel/sdk v1.48.0
	go.opentelemetry.io/otel/sdk/metric v1.48.0
	go.opentelemetry.io/otel/trace v1.48.0
	golang.org/x/time v0.15.0
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require github.com/DATA-DOG/go-sqlmock v1.5.2

require (
	github.com/cenkalti/backoff/v7 v7.0.3 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
)

require (
	github.com/alicebob/gopher-json v0.0.0-20230218143504-906a9b012302 // indirect
	github.com/alicebob/miniredis/v2 v2.34.0
	github.com/bytedance/gopkg v0.1.3 // indirect
	github.com/bytedance/sonic/loader v0.5.0 // indirect
	github.com/cloudwego/base64x v0.1.6 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.0
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/klauspost/cpuid/v2 v2.2.9 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/proto/otlp v1.11.0
	go.uber.org/atomic v1.11.0 // indirect
	golang.org/x/arch v0.24.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261202194610-22e8acf14972 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261202194610-22e8acf14972 // indirect
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/json-iterator/go v1.1.12
	github.com/labstack/echo/v4 v4.16.6
	github.com/labstack/gommon v0.5.0 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.22 // indirect
	github.com/modern-go/concurrent v0.0.0-20180228061459-e0a39a4cb421 // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/redis/go-redis/v9 v9.18.0
	github.com/thedevsaddam/govalidator v1.9.10
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasttemplate v1.2.2 // indirect
	golang.org/x/crypto v0.60.0
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

retract (
	v1.7.0-beta.3
	v1.7.0-beta.2
	v1.7.0-beta.1
	//bug redis error message, should be quiet
	v1.6.3
	//bug in audit trail unsafe push, should be safe
	v1.6.0
	//bug in InitializeApp
	v1.5.2
)
