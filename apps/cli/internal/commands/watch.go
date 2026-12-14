package commands

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/filesystem/watcher"
	"github.com/francogalfre/nxtgo/internal/terminal/warnings"
)

// session is one --watch run: the settings and the Go folders seen on the last good load.
type session struct {
	settings configuration.Config
	// overrides stay over the package.json key on every run; unsaved are the flags still to be saved to it.
	overrides configuration.Overrides
	unsaved   configuration.Overrides
	env       environment
	root      string
	// announced is the routes folder of the last "Watching" line.
	announced   string
	packageDirs []string
	// shown holds the warnings of the last run, so only new or changed ones are printed again.
	shown map[warnings.Item]bool
}

// watchGenerated generates, then regenerates on every change until ctrl+c; a failed run is shown and never stops it.
// The flags are saved after the first run that succeeds.
func watchGenerated(ctx context.Context, settings configuration.Config, flags configuration.Overrides, env environment) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return err
	}

	current := &session{settings: settings, overrides: flags, unsaved: flags, env: env, root: root}
	current.announce()

	return watcher.Run(ctx, watcher.Options{Root: root, Directories: current.directories, Regenerate: current.regenerate, Warn: current.warn})
}

func (current *session) regenerate(ctx context.Context) {
	started := time.Now()

	run, err := current.generate(ctx)
	if err != nil {
		current.report(current.env.theme.Error("✗"), strings.TrimSpace(err.Error()))

		return
	}

	current.packageDirs = localPackageDirectories(run)

	current.report(current.env.theme.Accent("✓"), changeSummary(run.changed, time.Since(started)))
	current.saveFlags()
	fresh, shown := newWarnings(current.shown, generationWarnings(run.discovered, run.result))
	current.shown = shown

	fmt.Fprint(current.env.standardOutput, warningBlock(current.env, fresh))
}

// announce says which routes folder is watched, once for each new one.
func (current *session) announce() {
	if current.settings.In == current.announced {
		return
	}

	current.announced = current.settings.In
	line := "Watching " + current.announced + " and the Go packages it imports, press ctrl+c to stop"
	fmt.Fprintf(current.env.standardOutput, "  %s\n\n", current.env.theme.Muted(line))
}

// generate reads the config again, because package.json is watched, and writes the files.
func (current *session) generate(ctx context.Context) (*pipeline, error) {
	settings, _, err := load(current.overrides)
	if err != nil {
		return nil, err
	}

	current.settings = settings
	current.announce()

	run := &pipeline{settings: settings}

	if err := run.runInMemory(ctx); err != nil {
		return nil, err
	}

	_, err = run.persist()

	return run, err
}

// warn shows a watcher error as a warning; watching goes on.
func (current *session) warn(err error) {
	fmt.Fprint(current.env.standardOutput, warningBlock(current.env, []warnings.Item{{
		Message: err.Error(),
		Hint:    "nxtgo keeps watching; if types look stale, save a route file to regenerate",
	}}))
}

// saveFlags saves the explicit flags once; empty flags are a no-op, so later runs do nothing.
func (current *session) saveFlags() {
	saved, err := persistFlags(current.unsaved, current.env)
	current.unsaved = configuration.Overrides{}

	if err != nil {
		current.report(current.env.theme.Error("✗"), strings.TrimSpace(err.Error()))

		return
	}

	fmt.Fprint(current.env.standardOutput, saved)
}

// report prints one regeneration line, prefixed with the local time.
func (current *session) report(mark, text string) {
	stamp := current.env.theme.Muted(time.Now().Format("15:04:05"))
	fmt.Fprintf(current.env.standardOutput, "  %s %s %s\n", stamp, mark, text)
}

// changeSummary says how many files changed, or that none did.
func changeSummary(changed int, elapsed time.Duration) string {
	if changed == 0 {
		return fmt.Sprintf("nothing changed in %.1fs", elapsed.Seconds())
	}

	return fmt.Sprintf("regenerated %s in %.1fs", count(changed, "file"), elapsed.Seconds())
}

// directories is the routes folder tree plus the module packages the routes import.
func (current *session) directories() []string {
	found := append([]string(nil), current.packageDirs...)

	// An unreadable folder is skipped; the next run walks it again.
	_ = filepath.WalkDir(current.settings.In, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || !entry.IsDir() {
			return nil
		}

		if name := entry.Name(); name == "node_modules" || strings.HasPrefix(name, ".") && path != current.settings.In {
			return filepath.SkipDir
		}

		if absolute, err := filepath.Abs(path); err == nil {
			found = append(found, absolute)
		}

		return nil
	})

	return found
}

// localPackageDirectories lists the folders of every loaded package that lives inside the user's module.
func localPackageDirectories(run *pipeline) []string {
	var directories []string

	for _, loaded := range run.loaded.Packages {
		for _, file := range loaded.GoFiles {
			if strings.HasPrefix(file, run.loaded.ModuleRoot+string(filepath.Separator)) {
				directories = append(directories, filepath.Dir(file))
			}
		}
	}

	return directories
}
