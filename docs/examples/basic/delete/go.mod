module github.com/mackee/go-sqlla/v2/docs/examples/basic/delete

go 1.24.2

require (
	github.com/mackee/go-genddl v0.0.0-20250412142736-38a48fe3878c
	github.com/mackee/go-sqlla/examples/utils v0.0.0-00010101000000-000000000000
	github.com/mackee/go-sqlla/v2 v2.0.0-00010101000000-000000000000
)

require (
	github.com/Masterminds/goutils v1.1.1 // indirect
	github.com/gertd/go-pluralize v0.2.1 // indirect
	github.com/go-sql-driver/mysql v1.6.0 // indirect
	github.com/go-task/slim-sprig v0.0.0-20210107165309-348f09dbbbc0 // indirect
	github.com/mattn/go-sqlite3 v1.14.28 // indirect
	github.com/nxadm/tail v1.4.11 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/serenize/snaker v0.0.0-20201027110005-a7ad2135616e // indirect
	golang.org/x/mod v0.21.0 // indirect
	golang.org/x/sync v0.13.0 // indirect
	golang.org/x/text v0.24.0 // indirect
	golang.org/x/tools v0.25.0 // indirect
)

replace github.com/mackee/go-sqlla/v2 => ../../../..

replace github.com/mackee/go-sqlla/examples/utils => ../../utils

tool github.com/mackee/go-genddl/cmd/genddl
