package domain

type Config struct {
	PasswordHashSecret string `yaml:"PASSWORD_HASH_SECRET"`
	JWTSecret          string `yaml:"JWT_SECRET"`
}
