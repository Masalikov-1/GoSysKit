package filesystem

import (
	"fmt"
	"os"
	"time"
)

func Explore() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	entries, err := os.ReadDir(cwd)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var files, directories int

	fmt.Println("========================================")
	fmt.Println("          GoSysKit FILESYSTEM")
	fmt.Println("========================================")
	fmt.Println("Path:", cwd)
	fmt.Println("----------------------------------------")

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		entryType := "FILE"

		if entry.IsDir() {
			entryType = "DIRECTORY"
			directories++
		} else {
			files++
		}

		modified := info.ModTime().Format(
			time.DateTime,
		)

		fmt.Printf(
			"%-10s %-18s %8d B  %-20s %s\n",
			entryType,
			entry.Name(),
			info.Size(),
			info.Mode().Perm(),
			modified,
		)
	}

	fmt.Println("----------------------------------------")
	fmt.Printf("Files: %d | Directories: %d\n",
		files, directories)
	fmt.Println("========================================")
}
