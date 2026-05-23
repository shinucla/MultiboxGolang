package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/shin/multibox/internal/config"
	"github.com/shin/multibox/internal/multibox"
	"github.com/shin/multibox/internal/wow"
)

var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags)
	os.Exit(run())
}

func run() int {
	configPath := flag.String("config", "config.json", "path to config.json")
	validate := flag.Bool("validate", false, "load and validate config, then exit")
	deployAddon := flag.Bool("deploy-addon", false, "copy MultiboxControl addon into wow_dir")
	showVersion := flag.Bool("version", false, "print version")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return 0
	}

	resolved, err := resolveConfigPath(*configPath)
	if err != nil {
		log.Printf("config path: %v", err)
		return 1
	}
	log.Printf("using config: %s", resolved)

	cfg, err := config.Load(resolved)
	if err != nil {
		log.Printf("config: %v", err)
		return 1
	}

	if *validate {
		log.Println("config OK")
		log.Printf("accounts: %d", len(cfg.Accounts))
		return 0
	}

	projectRoot, err := projectRoot()
	if err != nil {
		log.Printf("project root: %v", err)
		return 1
	}

	platform := wow.NewPlatform()
	mgr := multibox.NewManager(cfg, platform, projectRoot)

	if *deployAddon {
		if err := mgr.DeployAddon(); err != nil {
			log.Printf("deploy-addon: %v", err)
			return 1
		}
		log.Println("addon deploy complete")
		return 0
	}

	if err := mgr.LaunchAll(); err != nil {
		log.Printf("launch: %v", err)
		return 1
	}

	if err := mgr.RegisterHotkeys(); err != nil {
		log.Printf("hotkeys: %v", err)
		return 1
	}

	log.Println("multibox running — close this window or press Ctrl+C to exit")
	if err := mgr.Run(); err != nil {
		log.Printf("run: %v", err)
		return 1
	}
	return 0
}

func resolveConfigPath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return path, nil
	}
	return filepath.Join(filepath.Dir(exe), path), nil
}

func projectRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return ".", nil
	}
	// dist/multibox.exe -> repo root
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "dist" {
		return filepath.Dir(dir), nil
	}
	return dir, nil
}
