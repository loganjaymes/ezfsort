package main

import (
	"fmt"
	"os"
 	"log"
	"io/fs"
	"path/filepath"
	"flag"
)

// Overkill idea, just to touch multithreading: have individual threads work based on extension (fe. one thread for .png, .jpg, .pdf, etc)
// CLI, potentially: 1. on startup, print "I am in the ___ directory!" 2. optional commands for sorting only specified file types. Variable argument list
// **IMPORTANT** Ensure that, when built as executable, it's portable

func makeDirs(fexts []string) {
	for _, e := range fexts {
		newpath := filepath.Join("fsort", e[1:])
		err := os.MkdirAll(newpath, os.ModePerm)

		if err != nil {	log.Fatal(e) }

		log.Println("Successfully created directory", newpath)
	}
}

func findFiles(ext string) []string {
 	res := make([]string, 0)
 
	filepath.WalkDir("./", func(s string, d fs.DirEntry, e error) error {
		if e != nil { return e }
		if filepath.Ext(d.Name()) == ext {
			res = append(res, s)
		}

		return nil
	})

	return res
}

func sortFiles() {
	dir := make(map[string][]string)

	ext := []string{".pdf", ".png", ".jpg"} // slice despite fixed length since CLI will come later
	makeDirs(ext)

 	for _, e := range ext {
		dir[e] = findFiles(e)
 	}
	
	// fmt.Println(dir)
	for e, farr := range dir {
		newdir := filepath.Join("fsort", e[1:])
		log.Println(newdir)

		for _, f := range farr {
			e := os.Rename(f, filepath.Join(newdir, f))
			if e != nil {
				log.Fatal(e)
			}
		}
	}
}

type arrFlags []string

func (i *arrFlags) String() string {
	return ""
}

func (s *arrFlags) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func main() {
	var flags arrFlags
	flag.Var(&flags, "ext", "List of extensions to be sorted.")
	flag.Parse()

	fmt.Println("Flags:", flags)

	os.Exit(3)


	sortFiles()
}
