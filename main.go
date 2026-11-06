package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"mi-noticiero/internal/app"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/desktop"
	"mi-noticiero/internal/platform"
	"mi-noticiero/internal/syncer"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed frontend/index.html frontend/src/styles.css frontend/src/newspaper.css frontend/assets/newspaper/* frontend/dist/app.js catalog/sources.json catalog/games.json
var assets embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Mi Noticiero:", err)
		os.Exit(1)
	}
}
func run() error {
	profile := flag.String("profile-dir", "", "Directorio aislado de datos para comprobaciones")
	check := flag.Bool("self-check", false, "Comprobar almacenamiento y catálogo sin abrir ventana")
	version := flag.Bool("version", false, "Mostrar versión")
	flag.Parse()
	if *version {
		fmt.Println("Mi Noticiero 0.1.0")
		return nil
	}
	paths, err := platform.Paths()
	if err != nil {
		return err
	}
	if *profile != "" {
		base, err := filepath.Abs(*profile)
		if err != nil {
			return err
		}
		paths = platform.AppPaths{DataDir: filepath.Join(base, "data"), ConfigDir: filepath.Join(base, "config"), StateDir: filepath.Join(base, "state")}
	}
	b, err := assets.ReadFile("catalog/sources.json")
	if err != nil {
		return err
	}
	c, err := catalog.Parse(b)
	if err != nil {
		return err
	}
	extra, err := assets.ReadFile("catalog/games.json")
	if err != nil {
		return err
	}
	if err = catalog.AddFeature(&c, extra); err != nil {
		return err
	}
	service, err := app.New(paths, c, nil)
	if err != nil {
		return err
	}
	defer service.Close()
	if *check {
		state, err := service.Bootstrap()
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"storage": "ok", "categories": len(state.Categories), "sources": len(state.Sources), "follows": len(state.Follows), "desktop": "not-tested", "liveSources": "not-tested"})
	}
	document, _ := assets.ReadFile("frontend/index.html")
	css, _ := assets.ReadFile("frontend/src/styles.css")
	newspaperCSS, _ := assets.ReadFile("frontend/src/newspaper.css")
	newspaperFont, _ := assets.ReadFile("frontend/assets/newspaper/masthead.ttf")
	css = append(css, []byte("\n"+strings.ReplaceAll(string(newspaperCSS), "/*NEWSPAPER_FONT*/", base64.StdEncoding.EncodeToString(newspaperFont)))...)
	javascript, _ := assets.ReadFile("frontend/dist/app.js")
	html := strings.Replace(string(document), "/*APP_CSS*/", string(css), 1)
	html = strings.Replace(html, "/*APP_JS*/", string(javascript), 1)
	service.SetEventHandler(func(e syncer.Event) {
		b, _ := json.Marshal(e)
		desktop.Deliver("window.__nativeEvent && window.__nativeEvent(" + string(b) + ");")
	})
	service.Start()
	var requests sync.WaitGroup
	err = desktop.Run(html, func(raw string) {
		requests.Add(1)
		go func() {
			defer requests.Done()
			response := service.Dispatch(raw)
			desktop.Deliver("window.__nativeReceive && window.__nativeReceive(" + response + ");")
		}()
	}, func() { go service.Focus() }, func() { _ = service.Close() })
	_ = service.Close()
	requests.Wait()
	return err
}
