package main
import ("encoding/base64";"fmt";"os")
func main() {
	if len(os.Args) < 3 { fmt.Fprintln(os.Stderr,"Usage: base64cli encode|decode <text>"); os.Exit(1) }
	cmd, input := os.Args[1], os.Args[2]
	switch cmd {
	case "encode":
		fmt.Println(base64.StdEncoding.EncodeToString([]byte(input)))
	case "decode":
		d, err := base64.StdEncoding.DecodeString(input)
		if err != nil { fmt.Fprintln(os.Stderr,"Error:",err); os.Exit(1) }
		fmt.Println(string(d))
	default:
		fmt.Fprintln(os.Stderr,"Unknown command:",cmd); os.Exit(1)
	}
}
