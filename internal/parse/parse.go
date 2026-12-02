package parse

import (
	"fmt"
	"os"
	"path"

	"github.com/mvannes/dependograph/internal/service"
	"gopkg.in/yaml.v3"
)

func NewServiceResolver(parseDir string) service.Resolver {
	return serviceResolver{
		dirName: parseDir,
	}
}

type serviceDefinition struct {
	Name         string                 `yaml:"name"`
	Description  string                 `yaml:"description"`
	Dependencies []dependencyDefinition `yaml:"dependencies"`
}

type dependencyDefinition struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

type serviceResolver struct {
	dirName string
}

func (r serviceResolver) Resolve() ([]service.Service, error) {
	dir, err := os.ReadDir(r.dirName)
	if err != nil {
		return nil, fmt.Errorf("parse failed, failed to read directory %s: %w", r.dirName, err)
	}
	services := make([]service.Service, 0)

	for _, entry := range dir {
		if entry.IsDir() {
			return nil, fmt.Errorf("parse failed, %s is a directory", entry.Name())
		}
		entryPath := path.Join(r.dirName, entry.Name())
		serviceDef, err := readYamlIntoDefinition(entryPath)
		if err != nil {
			return nil, fmt.Errorf("parse failed, failed to read yaml from %s: %w", entryPath, err)
		}

		dependencies := make([]service.Dependency, 0)

		for _, dependency := range serviceDef.Dependencies {
			dependencies = append(dependencies, service.Dependency{
				ServiceName: dependency.Name,
				Reason:      dependency.Description,
			})
		}

		services = append(services, service.Service{
			Name:         serviceDef.Name,
			Description:  serviceDef.Description,
			Dependencies: dependencies,
		})
	}
	return services, nil
}

func readYamlIntoDefinition(filePath string) (serviceDefinition, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return serviceDefinition{}, fmt.Errorf("failed to open: %w", err)
	}
	defer f.Close()
	decoder := yaml.NewDecoder(f)
	var serviceDef serviceDefinition
	if err := decoder.Decode(&serviceDef); err != nil {
		return serviceDefinition{}, fmt.Errorf("failed to parse yaml: %w", err)
	}
	return serviceDef, nil
}
