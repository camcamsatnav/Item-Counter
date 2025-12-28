package main

import (
	"github.com/buger/jsonparser"
	"strconv"
	"strings"
)

// Hopper takes in a 2D slice of hoppers.
// Finds the count of all items in the hoppers.
// Returns a map of items and counts and shulker boxes.
func Hopper(hoppers [][]byte) (map[string]int, [][]byte) {

	test := make(map[string]int)

	var boxes [][]byte
	for i := 0; i < len(hoppers); i++ {
		_, _ = jsonparser.ArrayEach(hoppers[i], func(value []byte, dataType jsonparser.ValueType, offset int, err error) {
			res, _, _, _ := jsonparser.Get(value, "[1]", "value")  //gets item name
			res2, _, _, _ := jsonparser.Get(value, "[2]", "value") //gets item count
			temp, _ := strconv.Atoi(string(res2))

			if _, exists := test[string(res)]; exists {
				test[string(res)] += temp
			} else {
				test[string(res)] = temp
			}
			if strings.HasSuffix(string(res), "shulker_box") { //checks if has a box eg. minecraft:white_shulker_box
				boxes = append(boxes, value)
			}
		}, "nbt", "[5]", "value", "list")
	}
	return test, boxes
}
