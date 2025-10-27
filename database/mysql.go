package database

var connection string

func init() {
	connection = "MySQL database connection"
}

func GetConnection() string {
	return connection
}
