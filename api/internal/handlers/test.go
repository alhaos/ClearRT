package handlers

type InformationSystem struct {
	Name    string   `yaml:"name"`
	Code    string   `yaml:"code"`
	Servers []Server `yaml:"servers"`
	Persons []Person `yaml:"persons"`
	Notes   []string `yaml:"notes"`
}

type Server struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Notes       []string `yaml:"notes"`
}

type Person struct {
	Name        string   `yaml:"name"`
	LastName    string   `yaml:"lastName"`
	Phone       string   `yaml:"phone"`
	Description string   `yaml:"description"`
	Notes       []string `yaml:"notes"`
}
