package build

import (
	"fmt"
	"net/url"
)

func BuildMySQLDSN(user, password, host string, port int, database string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=True",
		user, url.QueryEscape(password), host, port, database)
}


func BuildPostgresDSN(user, password, host string, port int, database string) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		user,
		url.QueryEscape(password),
		host,
		port,
		database,
	)
}
