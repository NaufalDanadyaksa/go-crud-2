package constants

import "time"

type envKeys struct {
	Env               string
	ServerAddress     string
	CorsAllowedOrigin string
	DBDriver          string
	DBSource          string
}

type headers struct{
	Origin string
	ContentLength string
}

var EnvKeys = envKeys{
	Env: "ENV",
	ServerAddress: "SERVER_ADDRESS",
	CorsAllowedOrigin: "CORS_ALLOWED_ORIGINS",
	DBDriver: "DB_DRIVER",
	DBSource: "DB_SOURCE",
}

var Headers = headers{
 Origin:        "Origin",
 ContentLength: "Content-Length",
}

var MaxAge = 12 * time.Hour



