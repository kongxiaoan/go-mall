package config

// Config 表示项目整体配置
// 当前版本先用代码写死配置
// 下一版会使用 viper 从 config.yaml 中读取
type Config struct {
	Server ServerConfig // HTTP 服务配置
	MySQL  MySQLConfig  // MySQL 数据库配置
}

// ServerConfig 表示 HTTP 服务配置
type ServerConfig struct {
	Port string // 服务端口
}

// MySQLConfig 表示 MySQL 数据库配置
type MySQLConfig struct {
	Host     string // 数据库地址
	Port     string // 数据库端口
	Username string // 数据库用户名
	Password string // 数据库密码
	Database string // 数据库名称
	Charset  string // 字符集
}

// LoadConfig 加载配置
// 当前版本暂时返回写死的配置
// 后面接入 viper 后，会从配置文件读取
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: "8080",
		},
		MySQL: MySQLConfig{
			Host:     "127.0.0.1",
			Port:     "3306",
			Username: "root",
			Password: "123456",
			Database: "go_mall",
			Charset:  "utf8mb4",
		},
	}
}
