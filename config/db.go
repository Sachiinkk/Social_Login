package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)


var DB *sql.DB


func InitDB() {
_ = godotenv.Load()


host := os.Getenv("DB_HOST")
port := os.Getenv("DB_PORT")
user := os.Getenv("DB_USER")
pass := os.Getenv("DB_PASS")
dbName := os.Getenv("DB_NAME")
ssl := os.Getenv("DB_SSLMODE")
if ssl == "" { ssl = "disable" }


// first try to connect to target DB
dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", host, port, user, pass, dbName, ssl)
var err error
DB, err = sql.Open("postgres", dsn)
if err != nil {
log.Fatal(err)
}


if err = DB.Ping(); err != nil {
log.Println("DB not found — creating ...")


// connect to postgres default DB
defaultDSN := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s", host, port, user, pass, ssl)
adminDB, err2 := sql.Open("postgres", defaultDSN)
if err2 != nil {
log.Fatal(err2)
}
defer adminDB.Close()


// create DB
_, err3 := adminDB.Exec("CREATE DATABASE " + dbName)
if err3 != nil {
log.Fatal("Error creating DB: ", err3)
}


// reconnect to new DB
DB, err = sql.Open("postgres", dsn)
if err != nil { log.Fatal(err) }
}
ensureUserTable()

}

func ensureUserTable() {
_, err := DB.Exec(`
CREATE TABLE IF NOT EXISTS users (
id BIGSERIAL PRIMARY KEY,
uuid UUID DEFAULT gen_random_uuid(),
provider VARCHAR(50) NOT NULL,
provider_id VARCHAR(255) NOT NULL,
email VARCHAR(255) NOT NULL UNIQUE,
name VARCHAR(255),
picture TEXT,
created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_provider_providerid ON users(provider, provider_id);
`)
if err != nil {
log.Fatalf("failed to create users table: %v", err)
}
}