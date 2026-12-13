package database

var connection string

func init() {
	connection = "MySql"
}

func GetDB() string {
	return connection
}