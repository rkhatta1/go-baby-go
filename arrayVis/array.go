package main

import (
	"fmt"
	"unsafe"
)

type MemoryLayout struct {
	A bool
	B int16
	C float64
}

func main() {
	var b bool
	var i int16
	var f float64

	fmt.Println("Enter values (bool, int16, float64) e.g., 'true 500 3.14':")
	_, err := fmt.Scan(&b, &i, &f)
	if err != nil {
		fmt.Println("Error reading input. Make sure they are in order: bool, int16, float64")
		return
	}

	data := MemoryLayout{A: b, B: i, C: f}
	size := int(unsafe.Sizeof(data))
	
	// Convert the struct's memory into a slice of bytes so we can iterate through it
	ptr := unsafe.Pointer(&data)
	byteSlice := (*[1 << 10]byte)(ptr)[:size:size]

	fmt.Printf("\nTotal Memory Allocated: %d bytes\n", size)
	
	for j := 0; j < size; j++ {
		fmt.Print("---------")
	}
	fmt.Println("-")

	// Print Content Cells
	fmt.Print("|")
	for j := 0; j < size; j++ {
		field := " padd "
		offset := uintptr(j)
		if offset >= unsafe.Offsetof(data.A) && offset < unsafe.Offsetof(data.A)+unsafe.Sizeof(data.A) {
			field = fmt.Sprintf(" bool ")
		} else if offset >= unsafe.Offsetof(data.B) && offset < unsafe.Offsetof(data.B)+unsafe.Sizeof(data.B) {
			field = fmt.Sprintf(" in16 ")
		} else if offset >= unsafe.Offsetof(data.C) && offset < unsafe.Offsetof(data.C)+unsafe.Sizeof(data.C) {
			field = fmt.Sprintf(" fl64 ")
		}
		fmt.Printf(" %s |", field)
	}
	fmt.Println()

	// Print Byte Values (in Hex)
	fmt.Print("|")
	for j := 0; j < size; j++ {
		fmt.Printf("  0x%02x  |", byteSlice[j])
	}
	fmt.Println()

	for j := 0; j < size; j++ {
		fmt.Print("---------")
	}
	fmt.Println("-")
}
