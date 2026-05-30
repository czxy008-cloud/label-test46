//go:build mage
// +build mage

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/magefile/mage/sh"
)

const (
	appName    = "mq-service"
	mainPath   = "./cmd/mq-service"
	outputDir  = "dist"
	version    = "1.0.0"
)

var platforms = []struct {
	os   string
	arch string
}{
	{"linux", "amd64"},
	{"linux", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"windows", "amd64"},
}

// Build 构建当前平台的二进制文件
func Build() error {
	fmt.Printf("Building %s for %s/%s...\n", appName, runtime.GOOS, runtime.GOARCH)

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	output := filepath.Join(outputDir, binaryName(runtime.GOOS, runtime.GOARCH))
	buildTime := time.Now().Format(time.RFC3339)

	ldflags := fmt.Sprintf(
		"-s -w -X main.Version=%s -X main.BuildTime=%s -X main.GoVersion=%s",
		version, buildTime, runtime.Version(),
	)

	env := map[string]string{
		"CGO_ENABLED": "0",
		"GOOS":        runtime.GOOS,
		"GOARCH":      runtime.GOARCH,
	}

	args := []string{
		"build",
		"-ldflags", ldflags,
		"-o", output,
		mainPath,
	}

	if err := sh.RunWith(env, "go", args...); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	fmt.Printf("Build successful! Output: %s\n", output)
	return nil
}

// BuildAll 构建所有支持平台的二进制文件
func BuildAll() error {
	fmt.Printf("Building %s v%s for all platforms...\n", appName, version)

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	buildTime := time.Now().Format(time.RFC3339)
	ldflags := fmt.Sprintf(
		"-s -w -X main.Version=%s -X main.BuildTime=%s -X main.GoVersion=%s",
		version, buildTime, runtime.Version(),
	)

	for _, p := range platforms {
		fmt.Printf("Building for %s/%s...\n", p.os, p.arch)

		output := filepath.Join(outputDir, binaryName(p.os, p.arch))
		env := map[string]string{
			"CGO_ENABLED": "0",
			"GOOS":        p.os,
			"GOARCH":      p.arch,
		}

		args := []string{
			"build",
			"-ldflags", ldflags,
			"-o", output,
			mainPath,
		}

		if err := sh.RunWith(env, "go", args...); err != nil {
			return fmt.Errorf("build failed for %s/%s: %w", p.os, p.arch, err)
		}

		fmt.Printf("✓ %s/%s built successfully\n", p.os, p.arch)
	}

	fmt.Println("\nAll builds completed successfully!")
	return nil
}

// Clean 清理构建产物
func Clean() error {
	fmt.Println("Cleaning build artifacts...")

	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("failed to remove output directory: %w", err)
	}

	if err := sh.Run("go", "clean", "-cache"); err != nil {
		return fmt.Errorf("failed to clean go cache: %w", err)
	}

	fmt.Println("Clean completed successfully!")
	return nil
}

// Test 运行测试
func Test() error {
	fmt.Println("Running tests...")

	args := []string{
		"test",
		"-v",
		"-cover",
		"./...",
	}

	if err := sh.Run("go", args...); err != nil {
		return fmt.Errorf("tests failed: %w", err)
	}

	fmt.Println("All tests passed!")
	return nil
}

// Lint 运行代码检查
func Lint() error {
	fmt.Println("Running lint...")

	if err := sh.Run("go", "vet", "./..."); err != nil {
		return fmt.Errorf("vet failed: %w", err)
	}

	fmt.Println("Lint completed successfully!")
	return nil
}

// Run 运行服务
func Run() error {
	fmt.Println("Starting mq-service...")
	return sh.Run("go", "run", mainPath)
}

// Dependencies 下载依赖
func Dependencies() error {
	fmt.Println("Downloading dependencies...")

	if err := sh.Run("go", "mod", "download"); err != nil {
		return fmt.Errorf("failed to download dependencies: %w", err)
	}

	if err := sh.Run("go", "mod", "tidy"); err != nil {
		return fmt.Errorf("failed to tidy dependencies: %w", err)
	}

	fmt.Println("Dependencies installed successfully!")
	return nil
}

// Release 生成发布版本（构建所有平台 + 压缩）
func Release() error {
	fmt.Println("Creating release...")

	if err := BuildAll(); err != nil {
		return err
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return fmt.Errorf("failed to read output directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		src := filepath.Join(outputDir, entry.Name())
		dst := filepath.Join(outputDir, fmt.Sprintf("%s-%s", entry.Name(), version))

		if err := os.Rename(src, dst); err != nil {
			return fmt.Errorf("failed to rename file: %w", err)
		}

		fmt.Printf("✓ Renamed: %s -> %s\n", entry.Name(), filepath.Base(dst))
	}

	fmt.Printf("\nRelease v%s created successfully in %s/\n", version, outputDir)
	return nil
}

func binaryName(goos, goarch string) string {
	name := fmt.Sprintf("%s-%s-%s", appName, goos, goarch)
	if goos == "windows" {
		return name + ".exe"
	}
	return name
}
