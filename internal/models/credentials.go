package models

import "github.com/docker/docker/api/types/registry"

type Credentials struct {
	Username string
	Password string
	Url      string
}

func (c *Credentials) Login() registry.AuthConfig {

	cred := &registry.AuthConfig{

		Username:      c.Username,
		Password:      c.Password,
		ServerAddress: c.Url,
	}
	return *cred

}
