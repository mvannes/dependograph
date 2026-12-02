package main

import (
	"context"
	"log"
	"os"

	"github.com/mvannes/dependograph/internal/dot"
	"github.com/mvannes/dependograph/internal/parse"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "dot",
		Usage: "Create Graphviz dotfiles from directory with yaml files",
		Arguments: []cli.Argument{
			&cli.StringArg{
				Name:      "inputDir",
				Value:     "input",
				UsageText: "Directory containing .yaml files with services for dependency resolving",
				Config: cli.StringConfig{
					TrimSpace: true,
				},
			},
			&cli.StringArg{
				Name:      "outputPath",
				Value:     "output.dot",
				UsageText: "path to place outputted dot file",
				Config: cli.StringConfig{
					TrimSpace: true,
				},
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			inputDir := cmd.StringArg("inputDir")
			outputPath := cmd.StringArg("outputPath")

			resolver := parse.NewServiceResolver(inputDir)

			services, err := resolver.Resolve()
			if err != nil {
				return err
			}

			writer := dot.NewWriter(outputPath)
			return writer.Write(services)
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
