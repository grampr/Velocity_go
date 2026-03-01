package plugin

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

const velocityManifestName = "velocity-plugin.json"

type Manifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Main        string `json:"main"`
	Description string `json:"description,omitempty"`
	JarPath     string `json:"jar_path"`
}

type manifestFile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Main        string `json:"main"`
	Description string `json:"description"`
}

func Discover(pluginDir string) ([]Manifest, error) {
	var manifests []Manifest
	err := filepath.WalkDir(pluginDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".jar") {
			return nil
		}

		manifest, err := readManifest(path)
		if err != nil {
			return fmt.Errorf("load plugin manifest from %s: %w", path, err)
		}
		manifests = append(manifests, manifest)
		return nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "no such file or directory") {
			return nil, nil
		}
		return nil, err
	}
	sort.Slice(manifests, func(i, j int) bool {
		return manifests[i].ID < manifests[j].ID
	})
	return manifests, nil
}

func readManifest(jarPath string) (Manifest, error) {
	zr, err := zip.OpenReader(jarPath)
	if err != nil {
		return Manifest{}, err
	}
	defer zr.Close()

	for _, file := range zr.File {
		if file.Name != velocityManifestName {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			return Manifest{}, err
		}
		defer rc.Close()

		var parsed manifestFile
		if err := json.NewDecoder(rc).Decode(&parsed); err != nil {
			return Manifest{}, err
		}
		if parsed.ID == "" || parsed.Main == "" {
			return Manifest{}, fmt.Errorf("manifest missing id/main")
		}
		return Manifest{
			ID:          parsed.ID,
			Name:        parsed.Name,
			Version:     parsed.Version,
			Main:        parsed.Main,
			Description: parsed.Description,
			JarPath:     jarPath,
		}, nil
	}
	return Manifest{}, fmt.Errorf("%s not found", velocityManifestName)
}
