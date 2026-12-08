# go-basics

## The shared-backing-array trap
A slice does not own its data. It is a small view (pointer, length, capacity) onto an array underneath, called the backing array. Slicing `original[1:3]` makes a new view onto the **same** array. So writing through one slice changes the other.

```go
package main

import "fmt"

func main() {
	original := []int{1, 2, 3, 4, 5}
	part := original[1:3]

	fmt.Println("before:   original =", original, "part =", part)

	part[0] = 99
	fmt.Println("write:    original =", original, "part =", part)

	part = append(part, 100)
	fmt.Println("append:   original =", original, "part =", part)

	safe := make([]int, len(original[1:3]))
	copy(safe, original[1:3])
	safe[0] = -1
	fmt.Println("copy:     original =", original, "safe =", safe)
}
```

Output:
```
before:   original = [1 2 3 4 5] part = [2 3]
write:    original = [1 99 3 4 5] part = [99 3]
append:   original = [1 99 3 100 5] part = [99 3 100]
copy:     original = [1 99 3 100 5] safe = [-1 3]
```

What happened:
1. `part[0] = 99` changed `original[1]` too, because both point at the same array.
2. `append(part, 100)` did not make a new array. `part` has length 2 but capacity 4 (room up to the end of `original`), so append wrote `100` into the spare slot, which is `original[3]`. The `4` was silently overwritten.
3. `make` + `copy` gives `safe` its own array, so changing it leaves `original` alone.

This is why `RotateLeft` builds its result with `make` and `append` into a new slice instead of slicing and returning the input.
