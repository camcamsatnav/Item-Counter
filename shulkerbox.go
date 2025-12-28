package main

import (
	"github.com/buger/jsonparser"
	"strconv"
)

// ShulkerBox takes in a 2D slice of shulkerboxes.
// Finds the count of all items in the boxes.
// Returns a map of items and counts.
func ShulkerBox(boxes [][]byte) map[string]int {
	test := make(map[string]int)
	for i := 0; i < len(boxes); i++ {
		_, _ = jsonparser.ArrayEach(boxes[i], func(value []byte, dataType jsonparser.ValueType, offset int, err error) {
			res, _, _, _ := jsonparser.Get(value, "[2]", "value")  //gets item name
			res2, _, _, _ := jsonparser.Get(value, "[1]", "value") //gets item count
			temp, _ := strconv.Atoi(string(res2))
			if _, exists := test[string(res)]; exists {
				test[string(res)] += temp
			} else {
				test[string(res)] = temp
			}
		}, "[2]", "value", "[0]", "value", "[1]", "value", "list")
	}
	return test
}
