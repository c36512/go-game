package config

type DsnProvider interface {
	Dsn() string
}

type SpecializedDB struct {
	Disable   bool   `mapstructure:"disable" json:"disable" yaml:"disable"`
	AliasName string `mapstructure:"aliasName" json:"aliasName" yaml:"aliasName"`
	DB        string `mapstructure:"db" json:"db" yaml:"db"`
}
