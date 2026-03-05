package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"example.com/greetings"
)

func main() {
	// Set properties of the predefined Logger, including
	// the log entry prefix and a flag to disable printing
	// the time, source file, and line number.
	log.SetPrefix("greetings: ")
	log.SetFlags(0) //date not diplayed

	// parameters:
	//   Destination (os.Stdout),
	//   Prefijo,
	//   Flags (date, hora, etc) LstdFlags => standar flags, Lshortfile => code line
	authLog := log.New(os.Stdout, "[AUTH] ", log.LstdFlags|log.Lshortfile)
	dbLog := log.New(os.Stdout, "[DB] ", log.LstdFlags)
	authLog.Println("User Diego sing up.")
	dbLog.Println("Query ejected in Oracle.")

	logger := slog.Default().With("module", "AUTH", "user_id", 123)

	logger.Info("Succesfully Login")

	// Get a greeting message and print it.
	message, err := greetings.Hello("Diego")
	// If an error was returned, print it to the console and
	// exit the program.
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)

	// A slice of names.
	names := []string{"Gladys", "Samantha", "Darrin"}

	// Request greeting messages for the names.
	messages, err := greetings.Hellos(names)
	if err != nil {
		log.Fatal(err)
	}
	// If no error was returned, print the returned map of
	// messages to the console.
	fmt.Println(messages)

	message, err = greetings.Hello("")
	// If an error was returned, print it to the console and
	// exit the program.
	if err != nil {
		log.Fatal(err)
	}

	// If no error was returned, print the returned message
	// to the console.
	fmt.Println(message)
}
