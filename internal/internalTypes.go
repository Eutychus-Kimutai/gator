package internal

type Config struct {
	DbUrl             string `json:"db_url"`
	Current_user_name string
}

func (c *Config) SetUser(name string) {
	c.Current_user_name = name
}
