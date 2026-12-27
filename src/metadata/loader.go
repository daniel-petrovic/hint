package metadata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Store struct {
	Commands map[string]*Command
}

func LoadDir(dir string) (*Store, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{Commands: map[string]*Command{}}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		var cmd Command
		if err := json.Unmarshal(b, &cmd); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if cmd.Name == "" {
			cmd.Name = strings.TrimSuffix(name, ".json")
		}
		if err := validate(cmd); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		c := cmd
		s.Commands[cmd.Name] = &c
	}
	return s, nil
}

func validate(cmd Command) error {
	seen := map[string]bool{}
	for i, o := range cmd.Options {
		if o.Short == "" && o.Long == "" {
			return fmt.Errorf("option %d: missing short/long", i)
		}
		for _, n := range []string{o.Short, o.Long} {
			if n == "" {
				continue
			}
			if seen[n] {
				return fmt.Errorf("duplicate option %q", n)
			}
			seen[n] = true
		}
	}
	return nil
}

func (s *Store) Get(name string) (*Command, bool) {
	c, ok := s.Commands[name]
	return c, ok
}
