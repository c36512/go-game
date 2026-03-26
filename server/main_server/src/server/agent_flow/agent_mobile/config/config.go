package config

type Server struct {
	HttpPort                     string          `mapstructure:"http-port" json:"http-port" yaml:"http-port"`
	ConsulServiceMainServerAgent Consul          `mapstructure:"consulServiceMainServerAgent" json:"consulServiceMainServerAgent" yaml:"consulServiceMainServerAgent"`
	Redis                        Redis           `mapstructure:"redis" json:"redis" yaml:"redis"`
	DBList                       []SpecializedDB `mapstructure:"dbList" json:"dbList" yaml:"dbList"`
	Mysql                        string          `mapstructure:"mysql" json:"mysql" yaml:"mysql"`
	Log                          Log             `mapstructure:"log" json:"log" yaml:"log"`
	RegularMemberDisplayName     string          `mapstructure:"regularMemberDisplayName" json:"regularMemberDisplayName" yaml:"regularMemberDisplayName"`
}
