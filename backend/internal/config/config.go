package config

import (
	"strconv"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}
type OpenAIConfig struct {
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
	Model   string `mapstructure:"model"`
}
type MysqlConfig struct {
	LogLevel     string `mapstructure:"log_level"`
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	Charset      string `mapstructure:"charset"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"` // 空闲连接池上限
	MaxOpenConns int    `mapstructure:"max_open_conns"` // 最大打开连接数
}

// DSN = Data Source Name（数据源名称）
// 就是连数据库用的一整串连接地址，把主机、端口、账号、密码、库名等拼在一起。
// 前端 JSON 字符串
//
//	→ Parse / ParseInLocation → time.Time
//	→ GORM 写入 MySQL DATETIME
//	→ 读回时靠 DSN：parseTime=True&loc=Local → 再变成 time.Time
func (m *MysqlConfig) DSN() string {
	return m.Username + ":" + m.Password +
		"@tcp(" + m.Host + ":" + itoa(m.Port) + ")/" + m.Database +
		"?charset=" + m.Charset + "&parseTime=True&loc=Local"
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

func (r *RedisConfig) Addr() string {
	return r.Host + ":" + itoa(r.Port)
}

type LogConfig struct {
	Level    string `mapstructure:"level"`
	Encoding string `mapstructure:"encoding"`
	Output   string `mapstructure:"output"`
}

type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	Issuer      string `mapstructure:"issuer"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

type RateLimitConfig struct {
	Enabled        bool `mapstructure:"enabled"`
	LimitPerMinute int  `mapstructure:"limit_per_minute"`
}
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Log       LogConfig       `mapstructure:"log"`
	Mysql     MysqlConfig     `mapstructure:"mysql"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Redis     RedisConfig     `mapstructure:"redis"`
	OpenAI    OpenAIConfig    `mapstructure:"openai"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile((path)) // 设置配置文件路径
	viper.AutomaticEnv()        // 自动加载环境变量

	// 读取LoadConfig
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}
	// 判断错误
	var cfg Config
	// 返回
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// mapstructure 是一个 Go 库（github.com/mitchellh/mapstructure），作用是：把 map[string]any 这类“键值数据”映射进结构体。

// Viper 读完 yaml 后，内部先是类似 map 的配置数据；调用 viper.Unmarshal(&cfg) 时，底层就靠 mapstructure，按 tag 把字段填进去。

// Port int `mapstructure:"port"`
// 意思是：配置里的键名 port → 填到结构体字段 Port。

// 为什么不用 yaml:"port"？
// 因为 Viper 不只读 yaml，还可能叠环境变量等；统一用 mapstructure 更合适。你项目里 Viper + 这个 tag，就是标准写法。

func itoa(n int) string {
	return strconv.Itoa(n)
}
