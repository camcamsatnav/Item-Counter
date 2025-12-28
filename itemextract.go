package main

import (
	"fmt"
	"github.com/Tnze/go-mc/level"
	"github.com/Tnze/go-mc/save"
	"github.com/Tnze/go-mc/save/region"
	"github.com/buger/jsonparser"
	"github.com/midnightfreddie/nbt2json"
	"strings"
	"sync"
)

// ItemExtractor takes in a region file and a string to search for.
// Finds the count of that item in the chests, hoppers, and shulker boxes.
// Returns the count.
func ItemExtractor(file string) map[string]int {
	var chests [][]byte
	var hoppers [][]byte
	var boxes [][]byte

	var wg sync.WaitGroup
	var wg2 sync.WaitGroup
	ch := make(chan []byte)
	ch2 := make(chan []byte)
	ch3 := make(chan []byte)
	done := make(chan bool)

	mcRegion, err := region.Open(file)
	if err != nil {
		fmt.Println(file)
		panic(err)
	}
	wg2.Add(2)
	for i := 0; i < 32; i++ {
		for j := 0; j < 32; j++ {
			if !mcRegion.ExistSector(i, j) {
				continue
			}
			chunk, err := mcRegion.ReadSector(i, j)
			if err != nil {
				continue
			}
			wg.Add(1)
			go processChunk(chunk, ch, ch2, ch3, &wg)
		}
	}
	go func() {
		wg.Wait()
		close(ch)
		close(ch2)
		done <- true
	}()
	go func() {
		defer wg2.Done()
		for value := range ch {
			chests = append(chests, value)
		}
	}()
	go func() {
		defer wg2.Done()
		for value2 := range ch2 {
			hoppers = append(hoppers, value2)
		}
	}()
	go func() {
		defer wg2.Done()
		for value3 := range ch3 {
			boxes = append(boxes, value3)
		}
	}()

	wg2.Wait()
	_ = mcRegion.Close()
	<-done
	combinedMap := make(map[string]int)

	items, box := Chest(chests)
	for key, value := range items {
		if _, exists := combinedMap[key]; exists {
			combinedMap[key] += value
			continue
		}
		combinedMap[key] = value
	}
	boxes = append(boxes, box...)

	items, box = Hopper(hoppers)
	for key, value := range items {
		if _, exists := combinedMap[key]; exists {
			combinedMap[key] += value
			continue
		}
		combinedMap[key] = value
	}
	boxes = append(boxes, box...)

	items = ShulkerBox(boxes)
	for key, value := range items {
		if _, exists := combinedMap[key]; exists {
			combinedMap[key] += value
			continue
		}
		combinedMap[key] = value
	}
	return combinedMap
}

// processChunk takes in a chunk, a channel for each block entity type, and a waitgroup.
// Finds the block entities and sends them to the appropriate channel.
func processChunk(chunk []byte, ch chan []byte, ch2 chan []byte, ch3 chan []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	var c save.Chunk
	err := c.Load(chunk)
	if err != nil {
		return
	}
	levelChunk, err := level.ChunkFromSave(&c)
	if err != nil {
		return
	}
	data := levelChunk.BlockEntity
	for i := 0; i < len(data); i++ {
		if strings.Contains(data[i].Data.String(), "Items") {
			jsonOb, err := nbt2json.Nbt2Json(data[i].Data.Data, "")
			fatal(err)
			res, datatype, _, _ := jsonparser.Get(jsonOb, "nbt", "[2]", "value")
			res2, datatype2, _, _ := jsonparser.Get(jsonOb, "nbt", "[3]", "value")
			if datatype == jsonparser.String && string(res) == "minecraft:chest" {
				ch <- jsonOb
			}
			if datatype == jsonparser.String && strings.HasSuffix(string(res), "shulker_box") { //only works for normal shulker boxes for some reason
				ch3 <- jsonOb
			}

			if datatype2 == jsonparser.String && string(res2) == "minecraft:hopper" {
				ch2 <- jsonOb
			}
			//TODO add droppers and shulkers and barrelells
		}
	}
}
