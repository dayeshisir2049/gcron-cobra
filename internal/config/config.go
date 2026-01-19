package config

import "time"

type Config struct {
	Timezone string `yaml:"timezone"`
	Jobs     []Job  `yaml:"jobs"`
}

type Job struct {
	Name      string        `yaml:"name"`
	Enabled   bool          `yaml:"enabled"`
	Schedule  Schedule      `yaml:"schedule"`
	Command   Command       `yaml:"command"`
	Timeout   time.Duration `yaml:"timeout"`
	Singleton bool          `yaml:"singleton"`
}

type Schedule struct {
	Type  string        `yaml:"type"` // cron / every
	Expr  string        `yaml:"expr"`
	Every time.Duration `yaml:"every"`
}

type Command struct {
	Root string   `yaml:"root"`
	Args []string `yaml:"args"`
}
