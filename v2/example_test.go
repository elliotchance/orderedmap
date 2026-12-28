package orderedmap_test

import (
	"fmt"

	"github.com/elliotchance/orderedmap/v2"
)

func ExampleNewOrderedMap() {
	stock := orderedmap.NewOrderedMap[string, int]()
	stock.Set("pears", 2)
	stock.Set("apples", 5)
	stock.Set("pears", 3) // Updating a key preserves its position.

	for el := stock.Front(); el != nil; el = el.Next() {
		fmt.Println(el.Key, el.Value)
	}
	// Output:
	// pears 3
	// apples 5
}
