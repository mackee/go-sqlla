package postgresql

//go:generate go tool sqlla --dialect=postgresql --dir-all
//go:generate go tool genddl -outpath=./postgresql.sql -driver=pg
