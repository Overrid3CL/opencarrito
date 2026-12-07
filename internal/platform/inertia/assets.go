package inertia

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"strings"
	"sync"
)

type manifestAsset struct {
	File    string   `json:"file"`
	Css     []string `json:"css"`
	Imports []string `json:"imports"`
	IsEntry bool     `json:"isEntry"`
}

const defaultEntry = "app.tsx"

var (
	prodHeadOnce sync.Once
	prodHeadHTML template.HTML
	prodHeadErr  error
)

// viteHeadHTML returns script/link tags for production build or Vite HMR.
// In production the manifest never changes, so the result is computed once and cached.
func viteHeadHTML() (template.HTML, error) {
	hotPath := repoPath("web/public/hot")
	if _, err := os.Stat(hotPath); err == nil {
		return hotViteHead(hotPath)
	}
	prodHeadOnce.Do(func() {
		prodHeadHTML, prodHeadErr = productionViteHead()
	})
	return prodHeadHTML, prodHeadErr
}

func hotViteHead(hotFile string) (template.HTML, error) {
	base := readHotURL(hotFile)
	// React Fast Refresh preamble must run before any JSX module when HTML is served
	// from Go (:8080) and scripts from Vite (:5170).
	tags := []string{
		fmt.Sprintf(`<script type="module">
import RefreshRuntime from %q
RefreshRuntime.injectIntoGlobalHook(window)
window.$RefreshReg$ = () => {}
window.$RefreshSig$ = () => (type) => type
window.__vite_plugin_react_preamble_installed__ = true
</script>`, base+"/@react-refresh"),
		fmt.Sprintf(`<script type="module" src="%s/@vite/client"></script>`, base),
		fmt.Sprintf(`<script type="module" src="%s/app.tsx"></script>`, base),
	}
	return template.HTML(strings.Join(tags, "\n")), nil
}

func readHotURL(hotFile string) string {
	content, err := os.ReadFile(hotFile)
	if err != nil {
		return "http://localhost:5173"
	}
	url := strings.TrimSpace(string(content))
	url = strings.TrimSuffix(url, "/")
	if url == "" {
		return "http://localhost:5173"
	}
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	if strings.HasPrefix(url, "//") {
		return "http:" + url
	}
	return "http://" + url
}

func productionViteHead() (template.HTML, error) {
	data, err := readManifest()
	if err != nil {
		return "", err
	}
	var manifest map[string]manifestAsset
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", err
	}
	entry, ok := manifest[defaultEntry]
	if !ok {
		return "", fmt.Errorf("manifest entry %q not found", defaultEntry)
	}
	var tags []string

	// Preload the critical body font before the stylesheet is parsed to eliminate FOUT.
	for key, asset := range manifest {
		if strings.Contains(key, "plus-jakarta-sans-latin-wght-normal") && asset.File != "" {
			tags = append(tags, fmt.Sprintf(
				`<link rel="preload" as="font" type="font/woff2" crossorigin href="/static/build/%s">`,
				asset.File,
			))
			break
		}
	}

	// Modulepreload vendor chunks so the browser fetches them in parallel with the entry script.
	for _, importKey := range entry.Imports {
		if chunk, ok := manifest[importKey]; ok && chunk.File != "" {
			tags = append(tags, fmt.Sprintf(
				`<link rel="modulepreload" href="/static/build/%s">`,
				chunk.File,
			))
		}
	}

	for _, css := range entry.Css {
		tags = append(tags, fmt.Sprintf(
			`<link rel="stylesheet" href="/static/build/%s">`,
			css,
		))
	}
	if entry.File != "" {
		tags = append(tags, fmt.Sprintf(
			`<script type="module" src="/static/build/%s"></script>`,
			entry.File,
		))
	}
	return template.HTML(strings.Join(tags, "\n")), nil
}
