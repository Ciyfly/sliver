//go:build go_sqlite

package db

import (
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/server/db/models"
)

// saveConfigWithAsset 保存一个启用编码器的植入体配置，资产只带文件名
// （wasm 字节由服务端按名字从 TrafficEncoderFS 补）。
func saveConfigWithAsset(t *testing.T, assetName string) *clientpb.ImplantConfig {
	t.Helper()
	saved, err := SaveImplantConfig(&clientpb.ImplantConfig{
		GOOS:                   "linux",
		GOARCH:                 "amd64",
		TrafficEncodersEnabled: true,
		Assets:                 []*commonpb.File{{Name: assetName}},
	})
	if err != nil {
		t.Fatalf("SaveImplantConfig(%s): %v", assetName, err)
	}
	return saved
}

// 外部构建器取配置走 ImplantConfigWithC2sByID；漏掉 Assets 预加载会让
// 服务端认为没有编码器资产，wasm 字节补不进构建配置。
func TestImplantConfigWithC2sByIDPreloadsAssets(t *testing.T) {
	saved := saveConfigWithAsset(t, "hex.wasm")
	got, err := ImplantConfigWithC2sByID(saved.ID)
	if err != nil {
		t.Fatalf("ImplantConfigWithC2sByID: %v", err)
	}
	if !got.TrafficEncodersEnabled {
		t.Error("TrafficEncodersEnabled 丢失")
	}
	if len(got.Assets) != 1 || got.Assets[0].Name != "hex.wasm" {
		t.Fatalf("Assets = %v, want [hex.wasm]", got.Assets)
	}
}

// 每个资产行必须有独立的非零主键，否则后保存的配置会覆盖前一行的
// implant_config_id，两个构建共用同一条资产记录。
func TestEncoderAssetIDsNonZeroAndUnique(t *testing.T) {
	first := saveConfigWithAsset(t, "hex.wasm")
	second := saveConfigWithAsset(t, "b64.wasm")

	firstCfg, err := ImplantConfigWithC2sByID(first.ID)
	if err != nil {
		t.Fatalf("load first config: %v", err)
	}
	secondCfg, err := ImplantConfigWithC2sByID(second.ID)
	if err != nil {
		t.Fatalf("load second config: %v", err)
	}
	if len(firstCfg.Assets) != 1 || firstCfg.Assets[0].Name != "hex.wasm" {
		t.Fatalf("first config assets = %v, want [hex.wasm]", firstCfg.Assets)
	}
	if len(secondCfg.Assets) != 1 || secondCfg.Assets[0].Name != "b64.wasm" {
		t.Fatalf("second config assets = %v, want [b64.wasm]", secondCfg.Assets)
	}

	assets := []models.EncoderAsset{}
	err = Session().Where("implant_config_id IN ?", []string{first.ID, second.ID}).Find(&assets).Error
	if err != nil {
		t.Fatalf("query encoder_assets: %v", err)
	}
	if len(assets) != 2 {
		t.Fatalf("encoder_assets 行数 = %d, want 2", len(assets))
	}
	seen := map[models.UUID]bool{}
	for _, asset := range assets {
		if asset.ID == models.NilUUID() {
			t.Errorf("asset %q 主键仍是全零 UUID", asset.Name)
			continue
		}
		if seen[asset.ID] {
			t.Errorf("asset 主键重复: %s", asset.ID)
		}
		seen[asset.ID] = true
	}
}
