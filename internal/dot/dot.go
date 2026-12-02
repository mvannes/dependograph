package dot

import (
	"bufio"
	"fmt"
	"os"

	"github.com/mvannes/dependograph/internal/service"
)

func NewWriter(outPath string) service.Writer {
	return DotWriter{outPath: outPath}
}

type DotWriter struct {
	outPath string
}

func (d DotWriter) Write(services []service.Service) error {
	// Make with at least length of services. This will be the minimum we have.
	nodes := make([]string, 0)
	foundNodes := make(map[string]bool)
	for _, svc := range services {
		// Already found, we must override, because
		if _, ok := foundNodes[svc.Name]; ok {

		}
		//nodes = append(nodes, fmt.Sprintf("\"%s\" [tooltip=\"%s\"]", svc.Name, svc.Description))
		nodes = append(nodes, fmt.Sprintf("\"%s\"", svc.Name))
		foundNodes[svc.Name] = true
	}

	// After capturing all base services, we iterate to capture their dependencies.
	// Do this iterate, because we might encounter new services that are not explicitly defined
	// But instead are found only as a dependency.

	edges := make([]string, 0)
	for _, svc := range services {
		for _, dep := range svc.Dependencies {
			// Find a dependency that is not already a node? Add it!
			if _, ok := foundNodes[dep.ServiceName]; !ok {
				nodes = append(nodes, fmt.Sprintf("\"%s\"", dep.ServiceName))
				foundNodes[dep.ServiceName] = true
			}

			edges = append(edges, fmt.Sprintf("\"%s\" -> \"%s\" [label=\"%s\"]", svc.Name, dep.ServiceName, dep.Reason))
		}
	}

	f, err := os.Create(d.outPath)
	if err != nil {
		return fmt.Errorf("could not open output file: %w", err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	w.WriteString("digraph {\n")

	for _, node := range nodes {
		w.WriteString(node)
		w.WriteString("\n")
	}
	w.WriteString("\n")
	w.Flush()
	for _, edge := range edges {
		w.WriteString(edge)
		w.WriteString("\n")
	}
	w.WriteString("\n")

	w.WriteString(fmt.Sprintf("}\n"))
	return w.Flush()
}
