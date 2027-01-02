package toolimport

import (
	"context"
	"encoding/json"
	"io"
	"os"
)

// readHerdr takes the name and the folder of each space.
func readHerdr(_ context.Context, file string) ([]Folder, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxDocument+1))
	if err != nil || len(raw) > maxDocument {
		return nil, errFormat
	}
	var docs struct {
		App struct {
			Value struct {
				Spaces *[]struct {
					Name   string `json:"name"`
					Folder string `json:"folder"`
				} `json:"spaces"`
			} `json:"value"`
		} `json:"herdr-app"`
	}
	if json.Unmarshal(raw, &docs) != nil || docs.App.Value.Spaces == nil {
		return nil, errFormat
	}
	var folders []Folder
	for _, space := range *docs.App.Value.Spaces {
		folders = append(folders, Folder{Name: space.Name, Path: space.Folder})
	}
	return folders, nil
}
