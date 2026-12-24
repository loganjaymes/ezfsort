package main

import (
	"fmt"
	"os"
	"log"
)

// Basic test: Open directory, list files, sort by extension
// Overkill idea, just to touch multithreading: have individual threads work based on extension (fe. one thread for .png, .jpg, .pdf, etc)
// CLI, potentially: 1. on startup, print "I am in the ___ directory!" 2. optional commands for sorting only specified file types. Variable argument list
// **IMPORTANT** Ensure that, when built as executable, it's portable

func getDir() {
	dir := make(map[string][]string)
	
	// change back to ./ after building
	entries, err := os.ReadDir("./testfiles")

	if err != nil {
		log.Fatal(err)
	}

 	for _, e := range entries {
		// init map, sort by extension
		/*
		logic:
		read entry
		parse string (anything past '.' = extension, for now. GO might have a native way of checking file extension)
		if first time ? make map key and add : add to existing slice
		cont
		*/
 	}

	fmt.Println(dir)

}

func main() {
	getDir()
}
