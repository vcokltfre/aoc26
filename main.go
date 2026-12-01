package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/urfave/cli/v2"
	"github.com/vcokltfre/aoc26/src/cache"
	"github.com/vcokltfre/aoc26/src/compiler"
	"github.com/vcokltfre/aoc26/src/retriever"
)

var ret *retriever.Retriever

var app = &cli.App{
	Name:  "aoc26",
	Usage: "Advent of Code 2026",
	Commands: []*cli.Command{
		{
			Name:  "compile",
			Usage: "Compile the source code",
			Action: func(c *cli.Context) error {
				data, err := os.ReadFile(c.Args().First())
				if err != nil {
					return err
				}
				toks, err := compiler.Compile(string(data), ret)
				if err != nil {
					return err
				}
				md, err := json.Marshal(toks)
				if err != nil {
					return err
				}
				return os.WriteFile(c.Args().Get(1), md, os.ModePerm)
			},
		},
		{
			Name:  "run",
			Usage: "Run the compiled code",
			Action: func(c *cli.Context) error {
				data, err := os.ReadFile(c.Args().First())
				if err != nil {
					return err
				}
				toks := []retriever.TokenLocation{}
				err = json.Unmarshal(data, &toks)
				if err != nil {
					return err
				}
				code := ""
				for _, tok := range toks {
					t, err := ret.GetTokenAt(tok.Url, tok.Start, tok.End)
					if err != nil {
						return err
					}
					code += t
				}

				cmd := exec.Command("python3", "-c", code)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil {
					return err
				}

				return nil
			},
		},
	},
	Before: func(c *cli.Context) error {
		pc := cache.NewCache(os.Getenv("AOC26_CACHE"))
		if err := pc.Init(); err != nil {
			return err
		}

		ret = retriever.NewRetriever(pc)

		return nil
	},
}

func main() {
	if err := app.Run(os.Args); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
