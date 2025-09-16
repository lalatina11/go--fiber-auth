package migrations

func MigrateDB() {
	PostMigration()
	UserMigration()
}
