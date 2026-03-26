package config

type Consul struct {
	ServiceName string `mapstructure:"serviceName" json:"serviceName" yaml:"serviceName"`
	ServicePort int    `mapstructure:"servicePort" json:"servicePort" yaml:"servicePort"`
	ConsulAddr  string `mapstructure:"consulAddr" json:"consulAddr" yaml:"consulAddr"`
	LocalIp     string `mapstructure:"localIp" json:"localIp" yaml:"localIp"`
}
