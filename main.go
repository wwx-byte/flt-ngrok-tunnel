package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.ngrok.com/ngrok/v2"
)

var version = "dev"

type config struct {
	Authtoken string `json:"authtoken"`
	URL       string `json:"url"`
	Upstream  string `json:"upstream"`
}

func loadConfig(path string) (config, error) {
	var cfg config
	file, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("读取配置失败: %w", err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return config{}, errors.New("配置不是有效 JSON，或包含未知字段")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return config{}, errors.New("配置只能包含一个 JSON 对象")
	}
	if token := os.Getenv("NGROK_AUTHTOKEN"); token != "" {
		cfg.Authtoken = token
	}
	cfg.Authtoken = strings.TrimSpace(cfg.Authtoken)
	cfg.URL = strings.TrimSpace(cfg.URL)
	cfg.Upstream = strings.TrimSpace(cfg.Upstream)
	if cfg.Authtoken == "" {
		return config{}, errors.New("请设置 authtoken 或 NGROK_AUTHTOKEN 环境变量")
	}
	if cfg.Upstream == "" {
		cfg.Upstream = "http://127.0.0.1:8766"
	}
	for _, field := range []struct{ name, value string }{{"url", cfg.URL}, {"upstream", cfg.Upstream}} {
		u, err := url.Parse(field.value)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "http" && u.Scheme != "https") {
			return config{}, fmt.Errorf("%s 必须是完整的 HTTP(S) 源地址，不含账号、路径或查询参数", field.name)
		}
		if field.name == "url" && u.Scheme != "https" {
			return config{}, errors.New("公网 url 必须使用 HTTPS")
		}
	}
	return cfg, nil
}

func run(ctx context.Context, cfg config) error {
	agent, err := ngrok.NewAgent(ngrok.WithAuthtoken(cfg.Authtoken))
	if err != nil {
		return err
	}
	defer agent.Disconnect()
	endpoint, err := agent.Forward(ctx, ngrok.WithUpstream(cfg.Upstream), ngrok.WithURL(cfg.URL))
	if err != nil {
		return fmt.Errorf("连接 ngrok 失败: %w", err)
	}
	log.Printf("隧道已连接: %s -> %s", endpoint.URL(), cfg.Upstream)
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := endpoint.CloseWithContext(shutdown); err != nil {
			return fmt.Errorf("关闭隧道失败: %w", err)
		}
		log.Print("隧道已停止")
		return nil
	case <-endpoint.Done():
		return errors.New("ngrok 隧道已关闭，请检查网络、账号额度和域名状态后重新启动")
	}
}

func main() {
	executable, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	path := flag.String("config", filepath.Join(filepath.Dir(executable), "tunnel.json"), "配置文件路径（默认读取程序旁的 tunnel.json）")
	showVersion := flag.Bool("version", false, "显示版本")
	flag.Parse()
	if *showVersion {
		fmt.Println("flt-ngrok-tunnel " + version)
		return
	}
	cfg, err := loadConfig(*path)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil && ctx.Err() == nil {
		log.Fatal(strings.ReplaceAll(err.Error(), cfg.Authtoken, "[redacted]"))
	}
}
