package main

import "fmt"

func unlock(room string) { fmt.Println("Unlock the", room) }
func lock(room string)   { fmt.Println("Lock the", room) }

// clean always locks the room again, whatever happens inside.
func clean(room string, windows []string) {
	unlock(room)
	defer lock(room)

	if len(windows) == 0 {
		fmt.Println("Nothing to clean")
		return
	}
	fmt.Println("Clean the", windows[0], "window")
}

// safely turns a panic in a job into an error.
func safely(job func()) (err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("the job crashed: %v", problem)
		}
	}()
	job()
	return nil
}

func main() {
	clean("kitchen", []string{"north"})
	clean("cellar", nil)

	err := safely(func() {
		unlock("attic")
		defer lock("attic")
		panic("a bat")
	})
	fmt.Println("Error:", err)
	fmt.Println("Done for today")
}
