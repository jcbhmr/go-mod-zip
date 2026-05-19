package main

import (
	"bytes"
	"errors"
	"flag"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/zip"
)

func MustGetwd() string {
	p, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return p
}

func MustAbs(path string) string {
	p, err := filepath.Abs(path)
	if err != nil {
		panic(err)
	}
	return p
}

func ModUp(cwd string) (string, error) {
	dir := MustAbs(cwd)
	for nextDir := filepath.Dir(dir); dir != nextDir; dir, nextDir = nextDir, filepath.Dir(nextDir) {
		p := filepath.Join(dir, "go.mod")
		stats, err := os.Lstat(p)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			} else {
				return "", err
			}
		}
		if stats.Mode().IsRegular() {
			return p, nil
		}
	}
	return "", nil
}

var outputFlag = flag.String("o", "", "output zip")
var modfileFlag = flag.String("modfile", "go.mod", "go.mod path")

func main() {
	flag.Parse()

	gomodPath := MustAbs(*modfileFlag)

	data, err := os.ReadFile(gomodPath)
	if err != nil {
		log.Fatal(err)
	}

	gomodFile, err := modfile.Parse(gomodPath, data, nil)
	if err != nil {
		log.Fatal(err)
	}

	m := gomodFile.Module.Mod
	m.Version = flag.Arg(0)

	output := *outputFlag
	if output == "" {
		output = m.Version
	}
	if !strings.HasSuffix(output, ".zip") {
		output += ".zip"
	}

	zipBuffer := &bytes.Buffer{}

	err = zip.CreateFromDir(zipBuffer, m, filepath.Dir(gomodPath))
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(output, zipBuffer.Bytes(), 0o666)
	if err != nil {
		log.Fatal(err)
	}
}
