package config

import "github.com/spf13/viper"

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type LogConfig struct {
	Level    string `mapstructure:"level"`
	Encoding string `mapstructure:"encoding"`
	Output   string `mapstructure:"output"`
}
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Log    LogConfig    `mapstructure:"log"`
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
