package metadata

type Example struct {
	Command     string `json:"command,omitempty"`
	Description string `json:"description,omitempty"`
}

type Option struct {
	Short       string   `json:"short,omitempty"`
	Long        string   `json:"long,omitempty"`
	Description string   `json:"description,omitempty"`
	Argument    string   `json:"argument,omitempty"`
	Examples    []string `json:"examples,omitempty"`
	Warning     string   `json:"warning,omitempty"`
	Related     []string `json:"related,omitempty"`
}

type Command struct {
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Options     []Option  `json:"options"`
	Examples    []Example `json:"examples,omitempty"`
}

func (o Option) Label() string {
	if o.Short != "" && o.Long != "" {
		return o.Short + ", " + o.Long
	}
	if o.Long != "" {
		return o.Long
	}
	return o.Short
}

func (o Option) Primary() string {
	if o.Short != "" {
		return o.Short
	}
	return o.Long
}

func (o Option) MatchesName(name string) bool {
	return name != "" && (name == o.Short || name == o.Long)
}
