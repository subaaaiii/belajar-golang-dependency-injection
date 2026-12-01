package simple

type Database struct {
	Name string
}

type DatabaseMongoDB Database
type DatabasePostgreSQL Database

func NewDatabaseMongoDB() *DatabaseMongoDB {
	return &DatabaseMongoDB{Name: "mongodb"}
}

func NewDatabasePostgreSQL() *DatabasePostgreSQL {
	return &DatabasePostgreSQL{Name: "postgresql"}
}

type DatabaseRepository struct {
	DatabaseMongoDB    *DatabaseMongoDB
	DatabasePostgreSQL *DatabasePostgreSQL
}

func NewDatabaseRepository(mongodb *DatabaseMongoDB, postgresql *DatabasePostgreSQL) *DatabaseRepository {
	return &DatabaseRepository{DatabaseMongoDB: mongodb, DatabasePostgreSQL: postgresql}
}
