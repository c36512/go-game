package main

import (
	"encoding/json"
	"fmt"
	
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"github.com/hashicorp/consul/api"
)

type Services struct {    // Services 对应 JSON 配置文件的结构
	Proxies []ProxyRule `json:"proxies"`
}

type ProxyRule struct {
	Path        string `json:"path"`
	ServiceName string `json:"service_name"`
}

func load_services(file_name string) (*Services, error) {    // 加载配置文件函数
	data, the_error := os.ReadFile(file_name)

	if the_error != nil {
		return nil, the_error
	}
	
	var services Services

	if the_error := json.Unmarshal(data, &services); the_error != nil {
		return nil, the_error
	}

	return &services, nil
}

func register_service(client *api.Client, name string, port int, id string) {    // 注册服务函数，带有健康检查
	registration := &api.AgentServiceRegistration{
		ID:      id,
		Name:    name,
		Port:    port,
		Address: "127.0.0.1",

		Check: &api.AgentServiceCheck{
			HTTP:     fmt.Sprintf("http://127.0.0.1:%d/health", port),
			Interval: "5s",
			Timeout:  "1s",
		},
	}

	client.Agent().ServiceRegister(registration)
}

func consul_proxy(client *api.Client, serviceName string) http.HandlerFunc {    // 动态服务发现转发函数
	return func(w http.ResponseWriter, r *http.Request) {

		entries, _, the_error := client.Health().Service(serviceName, "", true, nil)    // 从 Consul 获取健康的服务实例列表

		if the_error != nil || len(entries) == 0 {
			http.Error(w, "My: Service Not Found in Consul", http.StatusServiceUnavailable)

			return
		}

		target := entries[0].Service    // 简单负载均衡，取第一个可用实例

		targetURL := &url.URL{
			Scheme: "http",
			Host:   fmt.Sprintf("%s:%d", target.Address, target.Port),
		}

		proxy := httputil.NewSingleHostReverseProxy(targetURL)    // 执行转发
		proxy.ServeHTTP(w, r)
	}
}

func main() {
	config := api.DefaultConfig()
	client, _ := api.NewClient(config)    // 初始化 Consul 客户端

	services, the_error := load_services("configs/services.json")    // 加载配置文件

	if the_error != nil {
		fmt.Println("My: 无法加载配置文件", the_error)
	}

	go func() {    // 启动并注册服务 One ，端口为 81
		mux := http.NewServeMux()
		mux.HandleFunc("/one", func(writer http.ResponseWriter, request *http.Request) { fmt.Fprint(writer, "one_ok") })
		mux.HandleFunc("/health", func(writer http.ResponseWriter, request *http.Request) { writer.WriteHeader(http.StatusOK) })
		register_service(client, "one", 81, "service-one-81")

		http.ListenAndServe(":81", mux)
	}()

	go func() {    // 启动并注册服务 Two ，端口为 82
		mux := http.NewServeMux()
		mux.HandleFunc("/two", func(writer http.ResponseWriter, request *http.Request) { fmt.Fprint(writer, "two_ok") })
		mux.HandleFunc("/health", func(writer http.ResponseWriter, request *http.Request) { writer.WriteHeader(http.StatusOK) })
		register_service(client, "two", 82, "service-two-82")

		http.ListenAndServe(":82", mux)
	}()

	for _, rule := range services.Proxies {    // 根据配置，动态设置路由转发
		fmt.Printf("My: 注册代理路由，%s -> %s\n", rule.Path, rule.ServiceName)

		http.HandleFunc(rule.Path, consul_proxy(client, rule.ServiceName))
	}

	go func() {
		fmt.Println("My: 主服务已启动，端口为 80，动态从 Consul 发现服务")

		http.ListenAndServe(":80", nil)    // 主服务，端口为 80 ，动态转发
	}()

	quit := make(chan os.Signal, 1)    // 优雅停机清理
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	client.Agent().ServiceDeregister("service-one-81")
	client.Agent().ServiceDeregister("service-two-82")
}