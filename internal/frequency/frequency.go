package frequency

import (
	"encoding/json"
	"fmt"
	"io/fs"

	"go.lucor.dev/zxcvbn/internal/data"
)

// List holds a frequency list
type List struct {
	Name string
	List []string
}

// LoadLists reads the embedded frequency lists.
func LoadLists() (map[string]List, error) {
	items := []struct {
		name string
		path string
	}{
		{
			name: "MaleNames",
			path: "data/MaleNames.json",
		},
		{
			name: "FemaleNames",
			path: "data/FemaleNames.json",
		},
		{
			name: "Surname",
			path: "data/Surnames.json",
		},
		{
			name: "English",
			path: "data/English.json",
		},
		{
			name: "Passwords",
			path: "data/Passwords.json",
		},
	}
	lists := make(map[string]List, len(items))
	for _, item := range items {
		content, err := fs.ReadFile(data.Assets, item.path)
		if err != nil {
			return nil, fmt.Errorf("read embedded frequency list %q: %w", item.path, err)
		}
		list, err := getStringList(content, item.name)
		if err != nil {
			return nil, err
		}
		lists[item.name] = list
	}
	return lists, nil
}

func getStringList(content []byte, name string) (List, error) {
	var tempList List
	err := json.Unmarshal(content, &tempList)
	if err != nil {
		return List{}, fmt.Errorf("decode frequency list %q: %w", name, err)
	}
	tempList.Name = name
	return tempList, nil
}
