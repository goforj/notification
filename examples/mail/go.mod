module goforj.dev/notification/examples/mail

go 1.24.0

require (
	goforj.dev/mail v0.4.0
	goforj.dev/notification v0.2.0
	goforj.dev/notification/driver/mail v0.2.0
)

replace goforj.dev/notification => ../..

replace goforj.dev/notification/driver/mail => ../../driver/mail
