// Command wirekratos generates Wire injectors in Go workspaces.
// wirekratos 在 Go 工作区生成 Wire 依赖注入代码。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/yylego/kratos-wire/internal/command"
)

func main() {
	const usage = "Usage: wirekratos gen [-tags tags] [packages...]"
	if len(os.Args) < 2 || os.Args[1] != "gen" {
		if len(os.Args) == 2 && (os.Args[1] == "-h" || os.Args[1] == "--help" || os.Args[1] == "help") {
			fmt.Println(usage)
			return
		}
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	flags := flag.NewFlagSet("wirekratos gen", flag.ExitOnError)
	tags := flags.String("tags", "", "additional build tags")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, usage)
		flags.PrintDefaults()
	}
	if err := flags.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	if err := command.Generate(context.Background(), ".", flags.Args(), *tags); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
