package libsppkg

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	path := "sp/example/exampleif1"
	path2 := "sp/example/exampleif2"
	path3 := "sp/example/shapt"
	Mkf("sp/example/", "example_completed", ".usp", []byte{0x01}, path, path2, path3) 
	Mkf("sp/silver/", "shapt", ".usp", []byte{0x01}, "sp/silver/readme.md", "sp/silver/license", "sp/silver/shapt")
}

// func Idt(fp string) bool {
// 	// 
// 	// Purpose: identify if a file is a .usp or .csp (or any other sp pkg sys file format)
// 	// Returns true if its a valid SP packaging system file, false is invalid
// }

// func Ins(fp string) string {
// 	// 
// 	// Purpose: inspect a .usp or .csp (or any other sp pkg sys file format)
// 	// Returns a string listing contents as well as types (only std[01] for usp but 01-07 for csp)
//	// 
// }

func Mkf(opath string, name string, ft string, fts []byte, path1 string, path2 string, path3 string) /*[]byte*/ {
	//if1 is input file 1.
	if1, err1 := os.ReadFile(path1)		
	if err1 != nil {						
        fmt.Println("File reading error", err1)
        os.Exit(1);							
    }										
	fmt.Printf("Read %s\n", path1)

	if2, err2 := os.ReadFile(path2)
	if err2 != nil {
        fmt.Println("File reading error", err2)
        os.Exit(1);
    }
	fmt.Printf("Read %s\n", path2)

	if3, err3 := os.ReadFile(path3)
	if err3 != nil {
        fmt.Println("File reading error", err3)
        os.Exit(1);
    }
	fmt.Printf("Read %s\n", path3)

	completefile, err := os.Create(fmt.Sprintf("%s%s", opath, fmt.Sprintf("%s%s", name, ft)))
	if err != nil {
		log.Fatal(err)
	}
	defer completefile.Close()
	fmt.Println("Created empty file")

	var head []byte
	switch ft {
	case ".csp":
		head = []byte{0x43, 0x53, 0x50, fts[0], 0xFF, 0xFF, 0xFF, 0xFF}
	case ".uscp":
		head = []byte{0x55, 0x53, 0x43, 0x50, fts[0], 0xFF, 0xFF, 0xFF, 0xFF}
	case ".usdp":
		head = []byte{0x55, 0x53, 0x44, 0x50, fts[0], 0xFF, 0xFF, 0xFF, 0xFF}
	case ".usp":
		head = []byte{0x55, 0x53, 0x50, fts[0], 0xFF, 0xFF, 0xFF, 0xFF}
	default:
		//Default to USP
		head = []byte{0x55, 0x53, 0x50, fts[0], 0xFF, 0xFF, 0xFF, 0xFF}
	}
	if _, err := completefile.Write(head); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Inserted header bytes\n")

	name1 := append([]byte(filepath.Base(path1)), 0xFF, 0xFF)
	// The 2 0xFF are spacers
	if _, err := completefile.Write(name1); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted file 1 name")

	//Since the file.open gave us raw '[]byte's, we dont have to do anything to convert it
	//Also, since we dont need the output that completefile.Write() might give, we give it _
	//We dont need the output because we just want it to write to the file
	if _, err := completefile.Write(if1); err != nil {
		log.Fatal(err)
	}
	//Add the 3 spacer bytes
	if _, err := completefile.Write([]byte{0xFF, 0xFF, 0xFF}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted file 1 data")

	name2 := append([]byte(filepath.Base(path2)), 0xFF, 0xFF)
	if _, err := completefile.Write(name2); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted file 2 name")

	if _, err := completefile.Write(if2); err != nil {
		log.Fatal(err)
	}
	if _, err := completefile.Write([]byte{0xFF, 0xFF, 0xFF}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted file 2 data")

	name3 := append([]byte(filepath.Base(path3)), 0xFF, 0xFF)
	if _, err := completefile.Write(name3); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted file 3 name")

	if _, err := completefile.Write(if3); err != nil {
		log.Fatal(err)
	}
	if _, err := completefile.Write([]byte{0xFF, 0xFF, 0xFF}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted file 3 data")

	if _, err := completefile.Write([]byte("END")); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted END marker")

	fmt.Println("!!! DONE WRITING FILE !!!")
}