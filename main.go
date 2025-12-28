package main

import (
	"flag"
	"fmt"
	"github.com/midnightfreddie/nbt2json"
	"os"
	"strings"
	"sync"
)

func main() {
	// get the flags from command line
	givenSearch := flag.String("s", "", "search item")
	givenDir := flag.String("d", "", "directory")
	flag.Parse()

	if *givenDir == "" {
		fmt.Println("Usage: main.exe -d <directory> -s <search item> ")
		return
	}

	nbt2json.UseJavaEncoding()
	//escape the blackslashes
	dirName := strings.Replace(*givenDir, "\\", "\\\\", -1) + "\\\\region"
	//adding minecraft:
	search := "minecraft:" + *givenSearch
	fmt.Println("Searching for: " + search)

	// channel for the total number of items
	ch := make(chan map[string]int)
	var wg sync.WaitGroup

	dir, _ := os.ReadDir(dirName)
	for _, file := range dir {
		wg.Add(1)
		file := file
		go func() {
			defer wg.Done()
			fileInfo, err := os.Stat(dirName + "\\" + file.Name())
			fatal(err)
			if fileInfo.Size() == 0 {
				return
			}
			if fileInfo.Size() != 0 && strings.Contains(file.Name(), ".mca") {
				ch <- ItemExtractor(dirName + "\\" + file.Name())
			}
		}()
	}
	go func() {
		wg.Wait()
		close(ch)
	}()
	combinedMap := make(map[string]int)
	for i := range ch {
		for key, value := range i {
			if _, exists := combinedMap[key]; exists {
				combinedMap[key] += value
			} else {
				combinedMap[key] = value
			}
		}
	}
	if search != "minecraft:" {
		fmt.Println(search + ": " + fmt.Sprint(combinedMap[search]))
	} else {
		var temp string
		for key, value := range combinedMap {
			temp += key + ": " + fmt.Sprint(value) + "\n"
		}
		fmt.Println(temp)
	}
}

func fatal(err error) {
	if err != nil {
		panic(err)
	}
}
