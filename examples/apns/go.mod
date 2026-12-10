module goforj.dev/notification/examples/apns

go 1.24.0

require (
	goforj.dev/notification v0.2.0
	goforj.dev/notification/driver/apns v0.2.0
)

require github.com/golang-jwt/jwt/v5 v5.3.1 // indirect

replace goforj.dev/notification => ../..

replace goforj.dev/notification/driver/apns => ../../driver/apns
