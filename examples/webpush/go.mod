module goforj.dev/notification/examples/webpush

go 1.24.0

require (
	goforj.dev/notification v0.2.0
	goforj.dev/notification/driver/webpush v0.2.0
)

require (
	github.com/SherClockHolmes/webpush-go v1.4.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	golang.org/x/crypto v0.46.0 // indirect
)

replace goforj.dev/notification => ../..

replace goforj.dev/notification/driver/webpush => ../../driver/webpush
