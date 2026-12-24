package main

import (
	"fmt"
	"os"
 	// "log"
	"io/fs"
	"path/filepath"
)

// Basic test: Open directory, list files, sort by extension
// Overkill idea, just to touch multithreading: have individual threads work based on extension (fe. one thread for .png, .jpg, .pdf, etc)
// CLI, potentially: 1. on startup, print "I am in the ___ directory!" 2. optional commands for sorting only specified file types. Variable argument list
// **IMPORTANT** Ensure that, when built as executable, it's portable

func makeDirs(ftypes []string) {
	for _, t := range ftypes {
		newpath := filepath.Join("fsort", t[1:])
		err := os.MkdirAll(newpath, os.ModePerm)

		if err != nil {
			fmt.Println("**ERROR**: Could not create directory", newpath)
		}

		fmt.Println("Successfully created directory", newpath)
	}
}

func parseDir() {
	dir := make(map[string][]string)

	ext := []string{".pdf", ".png", ".jpg"} // slice despite fixed length since CLI will come later
	makeDirs(ext)

 	for _, e := range ext {
		// init map, sort by extension
		/*
		CLI: know what extensions exist
		for extension in ext_list:
			map[extension] = findType(extension)
		*/
		dir[e] = findFiles(e)
 	}
	
	fmt.Println(dir)
}

func findFiles(ext string) []string {
 	res := make([]string, 0)
 
	filepath.WalkDir("./testfiles", func(s string, d fs.DirEntry, e error) error {
		if e != nil { return e }
		if filepath.Ext(d.Name()) == ext {
			res = append(res, s)
		}

		return nil
	})

	return res
}

func main() {
	parseDir()
}
