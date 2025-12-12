package main

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	Items map[string]func(*State, Command) error
}

func (c *Commands) run(s *State, cmd Command) error {
	handler := c.Items[cmd.Name]
	
	err := handler(s, cmd)

	if err != nil {
		return err
	}

	return nil
}

func (c *Commands) register(name string, f func(*State, Command) error) {
	c.Items[name] = f
}
