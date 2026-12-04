package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/nsymx/scoopbucket/termenv"
)

// Header info
var (
	Name    = "nsay"
	Version = "v0.1.0"
)

// Greeter and ascii text styles and colors
var (
	greeterBorderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground((termenv.ColorText)).
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground((termenv.ColorAlpha)).
				MarginLeft(1)

	tobbyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground((termenv.ColorText))
)

// Bring Tobby to life
var tobby = `
	  \     /         
	   \
	      / 
       /\_____/\
      /         \
      ] |X   X| [
     <     -     >
     (           )
      \/-vvvv-\/
       )      (
       {######}
        \____/
`

func main() {
	termenv.DetectOS()
	termenv.ClearScreen()

	versionFlag := flag.Bool("v", false, "Print current version")
	flag.Parse()

	if *versionFlag {
		fmt.Println()
		fmt.Println(termenv.BasicTextStyle.Render(
			"", Name, "-", strings.TrimSpace(Version)))

		os.Exit(0)
	}

	message := "Hello, world!"
	if len(os.Args) > 1 {
		message = strings.Join(os.Args[1:], " ")
	}

	fmt.Println()
	fmt.Println(greeterBorderStyle.Render("", message, ""))
	fmt.Println(tobbyStyle.Render(tobby))
}
