package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/hsfzxjy/cosmoup/actions"
	"github.com/hsfzxjy/cosmoup/cache"
	"github.com/hsfzxjy/cosmoup/errprint"
	"github.com/hsfzxjy/cosmoup/executor"
	"github.com/hsfzxjy/cosmoup/pkgs"
	"github.com/hsfzxjy/cosmoup/planner"
	"github.com/hsfzxjy/cosmoup/util"
)

func main() {
	logger := log.New(os.Stderr)
	logger.SetLevel(log.DebugLevel)
	cacheDir := filepath.Join(util.Must(os.UserCacheDir()), "cosmoup")
	logger.Debug("Using cache directory:", "dir", cacheDir)
	cacheManager := util.Must(cache.NewManager(cacheDir, logger))
	pkgResolver := pkgs.NewResolver(cacheManager, logger)
	planner := planner.NewPlanner(pkgResolver, "root.cosmoup")
	logger.Info("Planning construction of cosmocc toolchain...")
	acts, err := planner.Plan(context.Background())
	if err != nil {
		errprint.Print(err, logger.Error, logger.Info)
		os.Exit(1)
	}
	logger.Info(fmt.Sprintf("Planning completed, got %d actions to execute.", len(acts)))
	logger.Info("Detecting conflicts among actions...")
	err = actions.DetectConflicts(acts)
	if err != nil {
		errprint.Print(err, logger.Error, logger.Info)
		os.Exit(1)
	}
	logger.Info("No conflicts detected among actions.")
	logger.Info("Executing actions...")
	os.RemoveAll("./.cosmocc/")
	executor := executor.NewExecutor(acts, "./.cosmocc")
	err = executor.Execute()
	if err != nil {
		errprint.Print(err, logger.Error, logger.Info)
		os.Exit(1)
	}
	logger.Info("Execution completed successfully.")
}
