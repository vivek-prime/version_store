package main

func main() {
	store := Initialise(&DataRetrivalMonotonicStrategy{})

	store.Put("A", "Apple", 100)
	store.Put("B", "Banana", 200)
	store.Put("C", "Cherry", 300)

	store.Get("A", 250) // "Apple"
	store.Get("B", 250) // "Banana"
	store.Get("C", 250) // Error
}
