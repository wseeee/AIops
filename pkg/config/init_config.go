package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Embedder   EmbedderConfig   `mapstructure:"embedder"`
	Milvus     MilvusConfig     `mapstructure:"milvus"`
	OpenAI     OpenAIConfig     `mapstructure:"openai"`
	Prometheus PrometheusConfig `mapstructure:"prometheus"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type EmbedderConfig struct {
	APIKey    string `mapstructure:"api_key"`
	Model     string `mapstructure:"model"`
	Dimension int    `mapstructure:"dimension"`
}

type MilvusConfig struct {
	Address string `mapstructure:"address"`
	DBname  string `mapstructure:"dbname"`
}

type OpenAIConfig struct {
	APIKey  string `mapstructure:"api_key"`
	Model   string `mapstructure:"model"`
	APIBase string `mapstructure:"api_base"`
}

type PrometheusConfig struct {
	URL string `mapstructure:"url"`
}

func InitConfig(configFile string) (*Config, error) {
	// 1. 加载 .env 文件（如果存在）
	envViper := viper.New()
	envViper.SetConfigFile(".env")
	envViper.SetConfigType("env")
	if err := envViper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read .env file: %w", err)
		}
	}

	// 2. 加载 YAML 配置文件
	v := viper.New()
	v.SetConfigFile(configFile)
	if strings.HasSuffix(configFile, ".yaml") || strings.HasSuffix(configFile, ".yml") {
		v.SetConfigType("yaml")
	}
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 3. 将 .env 中的值覆盖到 YAML 配置中
	envMapping := map[string]string{
		"EMBEDDER_API_KEY": "embedder.api_key",
		"OPENAI_API_KEY":   "openai.api_key",
	}
	for envKey, configKey := range envMapping {
		if envViper.IsSet(envKey) {
			v.Set(configKey, envViper.GetString(envKey))
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return &cfg, nil
}

func (c *Config) GetServerAddr() string { return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port) }
func (c *Config) GetMilvusAddr() string { return c.Milvus.Address }
func (c *Config) GetPrometheusURL() string {
	if c.Prometheus.URL == "" {
		return "http://localhost:9090"
	}
	return c.Prometheus.URL
}
