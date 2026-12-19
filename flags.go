package main

import (
	"flag"
)

func loadFlags() map[string]any {
	flags := make(map[string]any)
	var userAgent string

 flag.StringVar(&userAgent, "user-agent", "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/80.0.3987.100 Safari/537.36", "Set User Agent For Each Request\n-- use the long flag format '\033[1;92m--user-agent\033[0m'")
 flag.StringVar(&userAgent, "u", "User-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/80.0.3987.100 Safari/537.36", "Set User Agent For Each Request")

	verbose := flag.Bool("v", false, "Verbose Output\n-- Will Show you unfiltered xss characters in output body") 
	flag.Parse()

	flags["userAgent"] = userAgent
	flags["verbose"] = *verbose

	return flags
}

