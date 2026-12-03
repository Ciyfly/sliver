package assets

import (
	"fmt"
	"os"
	"path/filepath"
)

type goPlatform struct {
	os          string
	arch        string
	archiveExt  string
	includeSrc  bool
	toolRemoves []string
}

func (r *runner) buildGoAssets() error {
	r.logger.Section("Go")

	platforms := []goPlatform{
		{
			os:         "darwin",
			arch:       "amd64",
			archiveExt: "tar.gz",
			includeSrc: true,
			toolRemoves: []string{
				"pkg/tool/darwin_amd64/doc",
				"pkg/tool/darwin_amd64/tour",
				"pkg/tool/darwin_amd64/test2json",
			},
		},
		{
			os:         "darwin",
			arch:       "arm64",
			archiveExt: "tar.gz",
			includeSrc: true,
			toolRemoves: []string{
				"pkg/tool/darwin_arm64/doc",
				"pkg/tool/darwin_arm64/tour",
				"pkg/tool/darwin_arm64/test2json",
			},
		},
		{
			os:         "linux",
			arch:       "amd64",
			archiveExt: "tar.gz",
			// includeSrc: 上游只有 darwin 两条会生成 src.zip；而 src.zip 是**平台无关**的
			// Go 源码包，运行时必用（server/assets/assets-helpers.go 解包到 $SLIVER_HOME/go/src，
			// garble 打补丁依赖它）。当用 SLIVER_ASSET_PLATFORMS 过滤掉 darwin 时必须由
			// linux 条目补上，否则 clean 构建产出的二进制缺 src.zip，混淆编译会静默降级/失败。
			includeSrc: true,
			toolRemoves: []string{
				"pkg/tool/linux_amd64/doc",
				"pkg/tool/linux_amd64/tour",
				"pkg/tool/linux_amd64/test2json",
			},
		},
		{
			os:         "linux",
			arch:       "arm64",
			archiveExt: "tar.gz",
			includeSrc: true, // 同 linux/amd64：过滤掉 darwin 后由 linux 条目负责产出 src.zip
			toolRemoves: []string{
				"pkg/tool/linux_arm64/doc",
				"pkg/tool/linux_arm64/tour",
				"pkg/tool/linux_arm64/test2json",
			},
		},
		{
			os:         "windows",
			arch:       "amd64",
			archiveExt: "zip",
			toolRemoves: []string{
				"pkg/tool/windows_amd64/doc.exe",
				"pkg/tool/windows_amd64/tour.exe",
				"pkg/tool/windows_amd64/test2json.exe",
			},
		},
		{
			os:         "windows",
			arch:       "arm64",
			archiveExt: "zip",
			toolRemoves: []string{
				"pkg/tool/windows_arm64/doc.exe",
				"pkg/tool/windows_arm64/tour.exe",
				"pkg/tool/windows_arm64/test2json.exe",
			},
		},
	}

	for _, platform := range platforms {
		if !platformSelected(platform.os, platform.arch) {
			continue
		}
		label := fmt.Sprintf("%s/%s", platform.os, platform.arch)
		r.goIndex++
		r.logger.Logf("Fetch go %s (%d/%d)", label, r.goIndex, goTotal)

		if existingNonEmpty(filepath.Join(r.outputDir, platform.os, platform.arch, "go.zip")) {
			r.logger.Logf("Skip go %s (already present)", label)
			continue
		}

		archiveName := fmt.Sprintf("go%s.%s-%s.%s", goVersion, platform.os, platform.arch, platform.archiveExt)
		archiveURL := fmt.Sprintf("https://dl.google.com/go/%s", archiveName)
		archivePath := filepath.Join(r.workDir, archiveName)

		if err := r.downloadFile(archiveURL, archivePath); err != nil {
			return err
		}

		r.logger.Logf("Extract go %s", label)
		goDir := filepath.Join(r.workDir, "go")
		if err := os.RemoveAll(goDir); err != nil {
			return fmt.Errorf("remove previous go dir: %w", err)
		}

		if platform.archiveExt == "zip" {
			if err := extractZip(archivePath, r.workDir); err != nil {
				return err
			}
		} else {
			if err := extractTarGz(archivePath, r.workDir); err != nil {
				return err
			}
		}

		if err := removePaths(goDir, goBloatPaths); err != nil {
			return err
		}

		if platform.includeSrc {
			r.logger.Logf("Pack src.zip (%s)", label)
			srcZipPath := filepath.Join(r.outputDir, "src.zip")
			if err := zipDir(goDir, "src", srcZipPath); err != nil {
				return err
			}
		}

		if err := os.RemoveAll(filepath.Join(goDir, "src")); err != nil {
			return fmt.Errorf("remove src dir: %w", err)
		}

		if err := removePaths(goDir, platform.toolRemoves); err != nil {
			return err
		}

		r.logger.Logf("Pack go.zip (%s)", label)
		outputDir := filepath.Join(r.outputDir, platform.os, platform.arch)
		if err := ensureDir(outputDir); err != nil {
			return err
		}
		destZip := filepath.Join(outputDir, "go.zip")
		if err := zipDir(r.workDir, "go", destZip); err != nil {
			return err
		}

		if err := os.RemoveAll(goDir); err != nil {
			return fmt.Errorf("remove go dir: %w", err)
		}
		if err := os.Remove(archivePath); err != nil {
			return fmt.Errorf("remove go archive: %w", err)
		}
	}

	return nil
}

func removePaths(root string, paths []string) error {
	for _, path := range paths {
		path = trimLeadingDot(path)
		if path == "" {
			continue
		}
		full := filepath.Join(root, path)
		if err := os.RemoveAll(full); err != nil {
			return fmt.Errorf("remove %s: %w", full, err)
		}
	}
	return nil
}
