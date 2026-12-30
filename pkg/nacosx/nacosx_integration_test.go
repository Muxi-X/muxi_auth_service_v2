package nacosx

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// The test creates and deletes an isolated config document. Run only against a
// dedicated loopback Nacos instance with a pre-created test namespace.
func TestNacosConfigIntegration(t *testing.T) {
	addr := os.Getenv("NACOS_INTEGRATION_ADDR")
	if addr == "" {
		t.Skip("set NACOS_INTEGRATION_ADDR to run against isolated Nacos")
	}
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil || host != "127.0.0.1" {
		t.Fatal("integration endpoint must be an isolated IPv4 loopback address")
	}
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil || port == 0 {
		t.Fatal("invalid integration endpoint port")
	}
	ns := os.Getenv("NACOS_INTEGRATION_NAMESPACE")
	user := os.Getenv("NACOS_INTEGRATION_USERNAME")
	pass := os.Getenv("NACOS_INTEGRATION_PASSWORD")
	if ns == "" || ns == "public" || user == "" || pass == "" {
		t.Fatal("integration test requires a dedicated namespace and authentication")
	}

	// GetConfigFromNacos uses relative SDK cache/log paths; keep all integration
	// files isolated from the checkout and from other tests.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})

	writerConfig := constant.ClientConfig{
		NamespaceId: ns, Username: user, Password: pass, TimeoutMs: 5000,
		NotLoadCacheAtStart: true, DisableUseSnapShot: true,
		CacheDir: "./writerCache", LogDir: "./writerLog",
	}
	writer, err := clients.NewConfigClient(vo.NacosClientParam{
		ClientConfig:  &writerConfig,
		ServerConfigs: []constant.ServerConfig{{IpAddr: host, Port: port, Scheme: "http"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.CloseClient()

	group := fmt.Sprintf("AUTH_SDK_TEST_%d", time.Now().UnixNano())
	dataId := "auth-config-test.yaml"
	content := "version: nacos-sdk-v2-integration\n"
	param := vo.ConfigParam{DataId: dataId, Group: group, Content: content, Type: "yaml"}
	ok, err := writer.PublishConfig(param)
	if err != nil || !ok {
		t.Fatalf("publish test document: success=%t, error=%v", ok, err)
	}
	defer func() {
		if ok, err := writer.DeleteConfig(param); err != nil || !ok {
			t.Errorf("delete test document: success=%t, error=%v", ok, err)
		}
	}()

	const env = "TEST_AUTH_NACOS_DSN"
	params := url.Values{
		"namespace": {ns}, "username": {user}, "password": {pass},
		"group": {group}, "dataId": {dataId},
	}
	// Check invalid credentials before the reader has cached a snapshot.
	// The writer uses a separate cache directory.
	params.Set("password", pass+"-invalid")
	t.Setenv(env, addr+"?"+params.Encode())
	if got, err := GetConfigFromNacos(env); err == nil || got == content {
		t.Fatal("invalid credentials were accepted on a fresh client")
	}
	params.Set("password", pass)
	t.Setenv(env, addr+"?"+params.Encode())
	got, err := GetConfigFromNacos(env)
	if err != nil || got != content {
		t.Fatalf("GetConfigFromNacos: content matches=%t, error=%v", got == content, err)
	}

	// A different group must not accidentally select the published document.
	params.Set("group", group+"_MISSING")
	t.Setenv(env, addr+"?"+params.Encode())
	if _, err := GetConfigFromNacos(env); err == nil {
		t.Fatal("missing group/dataId must return error for local config fallback")
	}
}
