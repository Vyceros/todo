package main

import(

"fmt"
"os"
)


const dataFile = "tasks.json"


func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	l, err := Load(dataFile)

	if err != nil{
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	switch os.Args[1]{
	
	case "add"
	
	}


}

func usage(){
	fmt.Fprintln(os.Stderr, "usage: todo <add|list|done|rm> [args]")
}
