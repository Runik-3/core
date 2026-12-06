package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	d "github.com/runik-3/builder/dict"
	"github.com/runik-3/core/convert"
	c "github.com/runik-3/core/core"
)

// Handles name collisions -- does not count case sensitivity
func (a *AppService) handleNameCollisions(dictName string, caseSensitive bool, isDevice bool) error {
	var dicts c.Response[[]c.File]
	if isDevice {
		dicts = a.GetDeviceDictionaries()
	} else {
		dicts = a.GetLocalDictionaries()
	}

	if dicts.Error != "" {
		return errors.New(dicts.Error)
	}
	for _, dict := range dicts.Data {
		if caseSensitive {
			if dict.Display == dictName {
				return fmt.Errorf("A dictionary called '%s' already exists.", dictName)
			}
		} else {
			if strings.EqualFold(dict.Display, dictName) {
				return fmt.Errorf("A dictionary called '%s' already exists.", dictName)
			}
		}
	}

	return nil
}

func (a *AppService) BuildDictionary(wikiUrl string, name string, depth int, format string) c.Response[d.Dict] {
	// handle name collisions
	err := a.handleNameCollisions(name, false, false)
	if err != nil {
		return c.Response[d.Dict]{Data: d.Dict{}, Error: err.Error()}
	}

	dict, err := d.BuildDictionary(wikiUrl, d.GeneratorOptions{
		Name:         name,
		Output:       a.dictionaryDir,
		EntryLimit:   300000, // This should cover some of the largest fan wikis
		Depth:        depth,
		Format:       "json",
		ProgressHook: a.emitProgress,
	})
	if err != nil {
		return c.Response[d.Dict]{Data: d.Dict{}, Error: err.Error()}
	}
	return c.Response[d.Dict]{Data: dict, Error: ""}
}

func (a *AppService) InstallDictionaries(dictFiles []string) c.Response[string] {
	// handle name collisions
	for _, fileName := range dictFiles {
		dictName := strings.Split(fileName, ".json")[0]
		err := a.handleNameCollisions(dictName, false, true)
		if err != nil {
			return c.Response[string]{Data: "", Error: err.Error()}
		}
	}

	for _, fileName := range dictFiles {
		if a.device == nil || a.device.GetPath() == "" {
			return c.Response[string]{Data: "", Error: "No device connected"}
		}

		rawDictPath := filepath.Join(a.dictionaryDir, fileName)
		_, err := a.device.ConvertDictionary(rawDictPath)
		if err != nil {
			return c.Response[string]{Data: "", Error: err.Error()}
		}
	}
	return c.Response[string]{Data: "Install successful", Error: ""}
}

func (a *AppService) ExportDictionaries(dictType string, dicts []string) c.Response[string] {
	outDir := a.selectDirectory()
	if outDir == "" {
		return c.Response[string]{Data: "", Error: "No export destination selected."}
	}

	var err error
	for _, dictName := range dicts {
		dictPath := filepath.Join(a.dictionaryDir, dictName)

		switch dictType {
		case "stardict":
			_, err = convert.StarDict(dictPath, outDir, a.runikDir)

		case "dicthtml":
			_, err = convert.KoboDicthtml(dictPath, outDir, a.runikDir)

		case "mobi":
			_, err = convert.KindleMobi(dictPath, outDir, a.runikDir, a.config.KindlegenPath)
		default:
			return c.Response[string]{Data: "", Error: fmt.Sprintf("%s is not a valid dictionary format", dictType)}
		}
	}

	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}

	return c.Response[string]{Data: "Export successful", Error: ""}
}

func (a *AppService) GetLocalDictionaries() c.Response[[]c.File] {
	files, err := c.GetFilesFromPath(a.dictionaryDir)
	if err != nil {
		return c.Response[[]c.File]{Data: []c.File{}, Error: err.Error()}
	}

	localDicts := []c.File{}
	for _, file := range files {
		if file.Extension == "json" {
			localDicts = append(localDicts, file)
		}
	}

	return c.Response[[]c.File]{Data: localDicts, Error: ""}
}

func (a *AppService) GetDeviceDictionaries() c.Response[[]c.File] {
	// if no device connected, do no work and return empty with no error
	if a.device == nil || a.device.GetPath() == "" {
		return c.Response[[]c.File]{Data: []c.File{}, Error: ""}
	}

	deviceDicts, err := a.device.GetDictionaries()
	if err != nil {
		return c.Response[[]c.File]{Data: []c.File{}, Error: err.Error()}
	}

	return c.Response[[]c.File]{Data: deviceDicts, Error: ""}
}

func (a *AppService) ReadLocalDictionary(name string) c.Response[d.Dict] {
	path := filepath.Join(a.dictionaryDir, name)

	data, err := os.ReadFile(path)
	if err != nil {
		return c.Response[d.Dict]{Data: d.Dict{}, Error: err.Error()}
	}

	var dict d.Dict
	err = json.Unmarshal(data, &dict)

	return c.Response[d.Dict]{Data: dict, Error: ""}
}

/*
dictName: the current dict name including extension
newName: raw name not including extension (eg. .json)
*/
func (a *AppService) RenameLocalDictionary(dictName string, newName string) c.Response[string] {
	// Handle collisions
	// - allow for case-changes (eg. stardust.json -> Stardust.json)
	// - prevent overwriting existing dictionaries
	err := a.handleNameCollisions(newName, true, false)
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}

	originalPath := filepath.Join(a.dictionaryDir, dictName)

	// First, rename the file
	newPath := filepath.Join(a.dictionaryDir, fmt.Sprintf("%s.json", newName))
	err = os.Rename(originalPath, newPath)
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}

	// Load dict into memory
	dict, err := c.DictFromFile(newPath)
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}

	// Change name
	dict.Name = newName
	// write new metadata to new path
	newPath, err = dict.Write(a.dictionaryDir, "json")
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}

	return c.Response[string]{Data: newPath, Error: ""}
}

func (a *AppService) WriteLocalDictionary(dict d.Dict) c.Response[string] {
	// TODO: validate dictionary
	path, err := dict.Write(a.dictionaryDir, "json")
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}
	return c.Response[string]{Data: path, Error: ""}
}

func (a *AppService) DeleteLocalDictFile(name string) c.Response[string] {
	dictFilePath := filepath.Join(a.dictionaryDir, name)
	err := os.Remove(dictFilePath)
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}
	return c.Response[string]{Data: "", Error: ""}
}

func (a *AppService) DeleteDeviceDictFile(name string) c.Response[string] {
	if a.device == nil || a.device.GetPath() == "" {
		return c.Response[string]{Data: "", Error: "No device connected"}
	}

	err := a.device.DeleteDictionary(name)
	if err != nil {
		return c.Response[string]{Data: "", Error: err.Error()}
	}
	return c.Response[string]{Data: "", Error: ""}
}
