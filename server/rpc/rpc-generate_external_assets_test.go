package rpc

import (
	"errors"
	"strings"
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFillWasmEncoderAssetDataReadsOnlyWasmAssets(t *testing.T) {
	config := &clientpb.ImplantConfig{
		Assets: []*commonpb.File{
			{Name: "xor.wasm"},
			{Name: "notes.txt"},
			{Name: "preset.wasm", Data: []byte("already embedded")},
			nil,
		},
	}
	var reads []string
	readFile := func(name string) ([]byte, error) {
		reads = append(reads, name)
		return []byte("wasm bytes"), nil
	}

	if err := fillWasmEncoderAssetData(config, readFile); err != nil {
		t.Fatalf("fillWasmEncoderAssetData() unexpected error: %v", err)
	}
	if got := string(config.Assets[0].Data); got != "wasm bytes" {
		t.Fatalf("wasm asset data = %q, want %q", got, "wasm bytes")
	}
	if len(config.Assets[1].Data) != 0 {
		t.Fatalf("non-wasm asset was filled: %q", config.Assets[1].Data)
	}
	if got := string(config.Assets[2].Data); got != "already embedded" {
		t.Fatalf("prefilled asset was overwritten: %q", got)
	}
	if len(reads) != 1 || reads[0] != "xor.wasm" {
		t.Fatalf("read files = %v, want [xor.wasm]", reads)
	}
}

func TestFillWasmEncoderAssetDataReportsReadFailure(t *testing.T) {
	config := &clientpb.ImplantConfig{
		Assets: []*commonpb.File{{Name: "missing.wasm"}},
	}
	readFile := func(string) ([]byte, error) {
		return nil, errors.New("no such file")
	}

	err := fillWasmEncoderAssetData(config, readFile)
	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal, got %v (%v)", status.Code(err), err)
	}
	if !strings.Contains(err.Error(), "missing.wasm") {
		t.Fatalf("error does not name the asset: %v", err)
	}
}

func TestFillWasmEncoderAssetDataHandlesNilConfig(t *testing.T) {
	readFile := func(string) ([]byte, error) {
		t.Fatal("readFile must not be called for a nil config")
		return nil, nil
	}
	if err := fillWasmEncoderAssetData(nil, readFile); err != nil {
		t.Fatalf("nil config returned an error: %v", err)
	}
}
