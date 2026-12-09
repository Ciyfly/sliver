package models

import (
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
)

// 外部构建器取构建配置时会走一次 protobuf → 数据库模型 → protobuf 的往返，
// 这里确认共享库/服务相关字段在往返后不丢失（RunAtLoad 曾经漏转，导致
// 外部构建出来的动态库不会主动加载）。
func TestImplantConfigProtobufRoundTripSharedLib(t *testing.T) {
	pbConfig := &clientpb.ImplantConfig{
		GOOS:        "windows",
		GOARCH:      "amd64",
		Format:      clientpb.OutputFormat_SHARED_LIB,
		IsSharedLib: true,
		RunAtLoad:   true,
		Exports:     []string{"StartSliver"},
		IsService:   true,
		ServiceName: "sliversvc",
	}

	roundTripped := ImplantConfigFromProtobuf(pbConfig).ToProtobuf()

	if !roundTripped.IsSharedLib {
		t.Fatal("IsSharedLib was lost in the round trip")
	}
	if !roundTripped.RunAtLoad {
		t.Fatal("RunAtLoad was lost in the round trip")
	}
	if !roundTripped.IsService {
		t.Fatal("IsService was lost in the round trip")
	}
	if roundTripped.ServiceName != "sliversvc" {
		t.Fatalf("ServiceName = %q, want sliversvc", roundTripped.ServiceName)
	}
	if roundTripped.Format != clientpb.OutputFormat_SHARED_LIB {
		t.Fatalf("Format = %v, want SHARED_LIB", roundTripped.Format)
	}
	if len(roundTripped.Exports) != 1 || roundTripped.Exports[0] != "StartSliver" {
		t.Fatalf("Exports = %v, want [StartSliver]", roundTripped.Exports)
	}
}
