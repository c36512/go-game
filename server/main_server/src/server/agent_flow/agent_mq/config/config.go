package config

type Server struct {
	Redis  Redis           `mapstructure:"redis" json:"redis" yaml:"redis"`
	DBList []SpecializedDB `mapstructure:"dbList" json:"dbList" yaml:"dbList"`
	Mysql  string          `mapstructure:"mysql" json:"mysql" yaml:"mysql"`
	Log    Log             `mapstructure:"log" json:"log" yaml:"log"`
}
