package watcher

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/context-plus/server/internal/indexer"
	"github.com/context-plus/server/internal/logger"
	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	indexer *indexer.Indexer
	fw      *fsnotify.Watcher
	dedup   map[string]*time.Timer
	root    string
}

func NewWatcher(idx *indexer.Indexer, root string) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	return &Watcher{
		indexer: idx,
		fw:      fw,
		dedup:   make(map[string]*time.Timer),
		root:    root,
	}, nil
}

func (w *Watcher) Start() error {
	// Add root recursively
	// fsnotify on Windows/Linux is not recursive by default usually?
	// Actually most libs handle it or we assume root.
	// Wait, fsnotify is NOT recursive on Linux (inotify). On Windows (ReadDirectoryChangesW) it can be.
	// But `fsnotify` library treats add/remove recursively differently.
	// For MVP, we'll walk and add all dirs.

	err := filepath.Walk(w.root, func(path string, infoFn os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if infoFn.IsDir() {
			path, _ = filepath.Abs(path)
			// check ignore
			if isIgnored(path) {
				return filepath.SkipDir
			}
			return w.fw.Add(path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	go w.watchLoop()
	return nil
}

func (w *Watcher) watchLoop() {
	debounceDuration := 500 * time.Millisecond

	for {
		select {
		case event, ok := <-w.fw.Events:
			if !ok {
				return
			}

			// Ignore chmod
			if event.Op&fsnotify.Chmod == fsnotify.Chmod {
				continue
			}

			path, _ := filepath.Abs(event.Name)

			// Simple ignores
			if isIgnored(path) {
				continue
			}

			// Debounce
			if t, ok := w.dedup[path]; ok {
				t.Stop()
			}
			w.dedup[path] = time.AfterFunc(debounceDuration, func() {
				w.handleEvent(event)
				delete(w.dedup, path)
			})

		case err, ok := <-w.fw.Errors:
			if !ok {
				return
			}
			logger.Error("Watcher error", map[string]interface{}{"error": err.Error()})
		}
	}
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
	path, _ := filepath.Abs(event.Name)

	// If dir created, add watch
	if isDir(path) && (event.Op&fsnotify.Create == fsnotify.Create) {
		w.fw.Add(path)
	}

	ctx := context.Background() // Is this safe? Yes, watcher is background.
	if event.Op&fsnotify.Remove == fsnotify.Remove || event.Op&fsnotify.Rename == fsnotify.Rename {
		w.indexer.RemoveFile(ctx, path)
	} else if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
		w.indexer.UpdateFile(ctx, path)
	}
}

func (w *Watcher) Close() error {
	return w.fw.Close()
}

func isIgnored(path string) bool {
	// Basic check
	return strings.Contains(path, ".git") || strings.Contains(path, "node_modules")
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return fi.IsDir()
}
