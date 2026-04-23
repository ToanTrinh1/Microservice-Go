package settings

type Config struct {
	Server     ServerSetting     `mapstructure:"server"`
	PostgreSQL PostgreSQLSetting `mapstructure:"postgresql"`
	Redis      RedisSetting      `mapstructure:"redis"`
	Logger     LoggerSetting     `mapstructure:"logger"`
	Kafka      KafkaSetting      `mapstructure:"kafka"`
	JWT        JWTSetting        `mapstructure:"jwt"`
	RateLimit  RateLimitSetting  `mapstructure:"rate_limit"`
	OTel       OTelSetting       `mapstructure:"otel"`
	GRPC       GRPCSetting       `mapstructure:"grpc"`
	SMTP       SMTPSetting       `mapstructure:"smtp"`
}

type ServerSetting struct {
	Port        int    `mapstructure:"port"`
	Mode        string `mapstructure:"mode"`
	LogRequests bool   `mapstructure:"log_requests"`
}

type PostgreSQLSetting struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	UserName        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	DbName          string `mapstructure:"dbname"`
	MaxIdleConns    int    `mapstructure:"maxIdleConns"`
	MaxOpenConns    int    `mapstructure:"maxOpenConns"`
	ConnMaxLifeTime int    `mapstructure:"connMaxLifeTime"`
}

type RedisSetting struct {
	Mode     string               `mapstructure:"mode"` // single | sentinel
	Addr     string               `mapstructure:"addr"`
	Password string               `mapstructure:"password"`
	DB       int                  `mapstructure:"db"`
	PoolSize int                  `mapstructure:"poolsize"`
	Sentinel RedisSentinelSetting `mapstructure:"sentinel"`
}

type RedisSentinelSetting struct {
	MasterName string   `mapstructure:"master_name"`
	Addrs      []string `mapstructure:"addrs"`
	Password   string   `mapstructure:"password"`
	DB         int      `mapstructure:"db"`
}

type LoggerSetting struct {
	LogLevel    string `mapstructure:"log_level"`
	FileLogName string `mapstructure:"file_log_name"`
	MaxSize     int    `mapstructure:"max_size"`
	MaxBackups  int    `mapstructure:"max_backups"`
	MaxAge      int    `mapstructure:"max_age"`
	Compress    bool   `mapstructure:"compress"`
}

type KafkaSetting struct {
	Brokers []string `mapstructure:"brokers"`
	Topic   string   `mapstructure:"topic"`
}

type JWTSetting struct {
	SecretKey          string `mapstructure:"secret_key"`
	RefreshSecretKey   string `mapstructure:"refresh_secret_key"`
	AccessTokenExpiry  int    `mapstructure:"access_token_expiry"`  // minutes
	RefreshTokenExpiry int    `mapstructure:"refresh_token_expiry"` // days
	Issuer             string `mapstructure:"issuer"`
}

type RateLimitSetting struct {
	Enabled       bool   `mapstructure:"enabled"`
	DefaultLimit  int    `mapstructure:"default_limit"`  // requests per period
	DefaultPeriod string `mapstructure:"default_period"` // e.g., "1m", "1h"
	AuthLimit     int    `mapstructure:"auth_limit"`     // stricter limit for auth endpoints
	AuthPeriod    string `mapstructure:"auth_period"`
	APILimit      int    `mapstructure:"api_limit"` // limit for authenticated API
	APIPeriod     string `mapstructure:"api_period"`
	TrustedIPs    string `mapstructure:"trusted_ips"` // comma-separated IPs to skip
}

type OTelSetting struct {
	Enabled        bool    `mapstructure:"enabled"`
	ServiceName    string  `mapstructure:"service_name"`
	ServiceVersion string  `mapstructure:"service_version"`
	Environment    string  `mapstructure:"environment"`
	OTLPEndpoint   string  `mapstructure:"otlp_endpoint"` // e.g., "localhost:4317"
	OTLPInsecure   bool    `mapstructure:"otlp_insecure"` // Use insecure connection
	SamplingRate   float64 `mapstructure:"sampling_rate"` // 0.0 to 1.0
	MetricsEnabled bool    `mapstructure:"metrics_enabled"`
	TracingEnabled bool    `mapstructure:"tracing_enabled"`
	LoggingEnabled bool    `mapstructure:"logging_enabled"`
}

type GRPCSetting struct {
	Enabled              bool `mapstructure:"enabled"`
	Port                 int  `mapstructure:"port"`
	MaxRecvMsgSize       int  `mapstructure:"max_recv_msg_size"` // bytes
	MaxSendMsgSize       int  `mapstructure:"max_send_msg_size"` // bytes
	MaxConcurrentStreams int  `mapstructure:"max_concurrent_streams"`
	EnableReflection     bool `mapstructure:"enable_reflection"`
}

type SMTPSetting struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}
