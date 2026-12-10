module goforj.dev/notification/examples/mail

go 1.24.0

require (
	github.com/goforj/mail v0.3.1
	goforj.dev/notification v0.2.0
	goforj.dev/notification/driver/mail v0.2.0
)

replace goforj.dev/notification => ../..

replace goforj.dev/notification/driver/mail => ../../driver/mail
