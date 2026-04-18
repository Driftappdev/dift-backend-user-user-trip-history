module dift_userinfo_go/user-trip-history

go 1.25

require (
	github.com/diftappdev/libpackage/auth v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/cache v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/circuit v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/error v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/logger v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/logmid v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/metrics v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/pagination v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/ratelimit v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/retry v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/sanitizer v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/timeout v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/tracing v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/validate v0.0.0-00010101000000-000000000000
	github.com/diftappdev/libpackage/validator v0.0.0-00010101000000-000000000000
	github.com/gin-gonic/gin v1.10.0
	github.com/lib/pq v1.10.9
	github.com/nats-io/nats.go v1.49.0
	github.com/segmentio/kafka-go v0.4.49
	google.golang.org/grpc v1.64.0
	google.golang.org/protobuf v1.36.6
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/bytedance/sonic v1.11.6 // indirect
	github.com/bytedance/sonic/loader v0.1.1 // indirect
	github.com/cloudwego/base64x v0.1.4 // indirect
	github.com/cloudwego/iasm v0.2.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/gin-contrib/sse v0.1.0 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.20.0 // indirect
	github.com/goccy/go-json v0.10.2 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/compress v1.18.2 // indirect
	github.com/klauspost/cpuid/v2 v2.2.7 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/nats-io/nkeys v0.4.12 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	github.com/pelletier/go-toml/v2 v2.2.4 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/ugorji/go/codec v1.2.12 // indirect
	golang.org/x/arch v0.8.0 // indirect
	golang.org/x/crypto v0.46.0 // indirect
	golang.org/x/net v0.47.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
)

replace github.com/diftappdev/libpackage/auth => ../../dift_backend_auth_go/lib_package/auth

replace github.com/diftappdev/libpackage/cache => ../../dift_backend_auth_go/lib_package/cache

replace github.com/diftappdev/libpackage/circuit => ../../dift_backend_auth_go/lib_package/circuit

replace github.com/diftappdev/libpackage/error => ../../dift_backend_auth_go/lib_package/error

replace github.com/diftappdev/libpackage/logger => ../../dift_backend_auth_go/lib_package/logger

replace github.com/diftappdev/libpackage/logmid => ../../dift_backend_auth_go/lib_package/logmid

replace github.com/diftappdev/libpackage/metrics => ../../dift_backend_auth_go/lib_package/metrics

replace github.com/diftappdev/libpackage/pagination => ../../dift_backend_auth_go/lib_package/pagination

replace github.com/diftappdev/libpackage/ratelimit => ../../dift_backend_auth_go/lib_package/ratelimit

replace github.com/diftappdev/libpackage/retry => ../../dift_backend_auth_go/lib_package/retry

replace github.com/diftappdev/libpackage/sanitizer => ../../dift_backend_auth_go/lib_package/sanitizer

replace github.com/diftappdev/libpackage/timeout => ../../dift_backend_auth_go/lib_package/timeout

replace github.com/diftappdev/libpackage/tracing => ../../dift_backend_auth_go/lib_package/tracing

replace github.com/diftappdev/libpackage/validate => ../../dift_backend_auth_go/lib_package/validate

replace github.com/diftappdev/libpackage/validator => ../../dift_backend_auth_go/lib_package/validator
