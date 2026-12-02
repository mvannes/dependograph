package service

type Service struct {
	Name         string
	Description  string
	Dependencies []Dependency
}

type Dependency struct {
	ServiceName string
	Reason      string
}

type Resolver interface {
	Resolve() ([]Service, error)
}

type Writer interface {
	Write(services []Service) error
}
