package nacosx

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

func GetConfigFromNacos(confName string) (string, error) {
	conf, err := parseNacosDSN(confName)
	if err != nil {
		return "", err
	}

	// The v1 SDK required both fields. The v2 SDK silently substitutes
	// DEFAULT_GROUP for an empty group, which would change config selection.
	if conf.Group == "" || conf.DataId == "" {
		return "", fmt.Errorf("Nacos group and dataId must not be empty")
	}

	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: conf.Server,
			Port:   conf.Port,
			Scheme: "http",
		},
	}

	clientConfig := constant.ClientConfig{
		NamespaceId:         conf.Namespace,
		Username:            conf.User,
		Password:            conf.Password,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		CacheDir:            "./data/configCache",
	}

	configClient, err := clients.NewConfigClient(vo.NacosClientParam{
		ServerConfigs: serverConfigs,
		ClientConfig:  &clientConfig,
	})
	if err != nil {
		return "", err
	}

	// Configuration is read once at startup; the v2 client's GRPC connection
	// is not needed afterwards.
	defer configClient.CloseClient()

	content, err := configClient.GetConfig(vo.ConfigParam{
		DataId: conf.DataId,
		Group:  conf.Group,
	})
	if err != nil {
		return "", err
	}
	// A missing/empty remote document is not a usable service configuration.
	// Return an error so Config.initConfig can use its existing local fallback.
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("Nacos configuration is empty (group=%s, dataId=%s)", conf.Group, conf.DataId)
	}
	return content, nil
}

// DSN 示例： localhost:8848?namespace=default&username=nacos&password=1234&group=QA&dataId=autossl-qiniuyun-qa
func parseNacosDSN(conf string) (*DSNConf, error) {
	var dsnConf DSNConf
	var _ = godotenv.Load()

	dsn := os.Getenv(conf)
	if dsn == "" {
		return nil, fmt.Errorf("env %s not set", conf)
	}

	parts := strings.SplitN(dsn, "?", 2)
	host := parts[0]
	params := url.Values{}

	if len(parts) == 2 {
		params, _ = url.ParseQuery(parts[1])
	}

	hostParts := strings.Split(host, ":")
	dsnConf.Server = hostParts[0]
	if len(hostParts) > 1 {
		p, _ := strconv.Atoi(hostParts[1])
		dsnConf.Port = uint64(p)
	} else {
		dsnConf.Port = 8848
	}

	dsnConf.Namespace = params.Get("namespace")
	if dsnConf.Namespace == "" {
		dsnConf.Namespace = "public"
	}

	dsnConf.User = params.Get("username")
	dsnConf.Password = params.Get("password")
	dsnConf.Group = params.Get("group")
	dsnConf.DataId = params.Get("dataId")
	return &dsnConf, nil
}
