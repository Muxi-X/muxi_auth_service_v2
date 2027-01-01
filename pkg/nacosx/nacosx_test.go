package nacosx

import (
	"testing"
)

func TestParseNacosDSN(t *testing.T) {
	const env = "TEST_AUTH_NACOS_DSN"
	t.Setenv(env, "localhost:18848?namespace=muxi-auth&username=test-user&password=p%2B%26ss&group=QA&dataId=auth-config")
	conf, err := parseNacosDSN(env)
	if err != nil {
		t.Fatal(err)
	}
	if conf.Server != "localhost" || conf.Port != 18848 || conf.Namespace != "muxi-auth" || conf.User != "test-user" ||
		conf.Password != "p+&ss" || conf.Group != "QA" || conf.DataId != "auth-config" {
		t.Fatal("unexpected Nacos DSN fields")
	}
	t.Setenv(env, "localhost?group=QA&dataId=auth-config")
	conf, err = parseNacosDSN(env)
	if err != nil || conf.Port != 8848 || conf.Namespace != "public" {
		t.Fatal("default port or namespace changed")
	}
}

func TestGetConfigFromNacosRejectsIncompleteDSN(t *testing.T) {
	const env = "TEST_AUTH_NACOS_DSN"
	for _, dsn := range []string{"", "localhost:1?group=QA", "localhost:1?dataId=auth-config"} {
		t.Setenv(env, dsn)
		if _, err := GetConfigFromNacos(env); err == nil {
			t.Fatal("incomplete DSN accepted")
		}
	}
}
