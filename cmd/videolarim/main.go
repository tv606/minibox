// Command videolarim is the whole interface of the netbook: the child's menu,
// the player, the adult settings and the small root helper.
package main

import (
	"fmt"
	"log"
	"os"
)

// Yapi is the build number, set with -ldflags "-X main.Yapi=7".
var Yapi = "1"

func main() {
	log.SetFlags(log.LstdFlags)
	k := "menu"
	if len(os.Args) > 1 {
		k = os.Args[1]
	}
	switch k {
	case "menu":
		os.Exit(menu())
	case "root":
		if err := kokIsi(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "surum":
		fmt.Println(Yapi)
	default:
		fmt.Fprintln(os.Stderr, "kullanım: videolarim [menu|surum]")
		os.Exit(2)
	}
}
