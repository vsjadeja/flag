package main

import (
	"fmt"
	"log"

	"github.com/spf13/pflag"
	"github.com/vsjadeja/flag"
)

func main() {
	flags := struct {
		flag.CommonSet
		flag.DatabaseSet
		flag.KafkaSet

		// custom flags
		CustomStrings []string
	}{}
	if err := flag.Bind(&flags); err != nil {
		log.Fatalln(err)
	}
	flag.Declare(&flags.CustomStrings, []string{}, `custom-strings`, ``, `Comma-separated list of strings.`)

	flag.Parse()

	fmt.Println("Flags:")

	pflag.VisitAll(func(f *pflag.Flag) {
		fmt.Printf("%16s: %s\n", f.Name, f.Value.String())
	})
}
