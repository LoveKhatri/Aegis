package logger

type LogConfig struct {
	// General settings
	Environment string `yaml:"environment"`
	ServiceName string `yaml:"serviceName"`
	LogLevel    string `yaml:"logLevel"`

	// Console output settings
	Console ConsoleConfig `yaml:"console"`

	// File output settings
	File FileConfig `yaml:"file"`

	// Loki settings
	Loki LokiConfig `yaml:"loki"`

	// Sensitive fields that should be redacted
	SensitiveFields []string `yaml:"sensitiveFields"`

	// Separate file configurations
	FileOutputs map[string]FileConfig `yaml:"file_outputs"`
}

// GetFileConfig returns config for specific log type
// func (c *LogConfig) getFileConfig(logType string) FileConfig {
// 	if cfg, ok := c.FileOutputs[logType]; ok {
// 		return cfg
// 	}
// 	return c.File // fallback to default
// }

type ConsoleConfig struct {
	Enabled bool   `yaml:"enabled"`
	Format  string `yaml:"format"` // text or json
	Colors  bool   `yaml:"colors"`
}

type FileConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Directory  string `yaml:"directory"`
	MaxSize    int    `yaml:"maxSize"`    // megabytes
	MaxAge     int    `yaml:"maxAge"`     // days
	MaxBackups int    `yaml:"maxBackups"` // number of backups
	Compress   bool   `yaml:"compress"`   // compress old files
}

// MergeWithDefaults fills in missing values with defaults
func (f *FileConfig) mergeWithDefaults() {
	if f.Directory == "" {
		f.Directory = defaultFileConfig.Directory
	}
	if f.MaxSize == 0 {
		f.MaxSize = defaultFileConfig.MaxSize
	}
	if f.MaxAge == 0 {
		f.MaxAge = defaultFileConfig.MaxAge
	}
	if f.MaxBackups == 0 {
		f.MaxBackups = defaultFileConfig.MaxBackups
	}
}

type LokiConfig struct {
	Enabled  bool   `yaml:"enabled"`
	URL      string `yaml:"url"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Default configuration values
var defaultFileConfig = FileConfig{
	Enabled:    true,
	Directory:  "logs",
	MaxSize:    100,
	MaxAge:     7,
	MaxBackups: 5,
	Compress:   true,
}
