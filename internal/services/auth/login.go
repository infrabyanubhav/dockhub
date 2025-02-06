package auth

import (
	"automation/v/internal/models"
	"context"
	"fmt"

	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
)

func Auth(cli client.Client, ctx context.Context) (registry.AuthConfig, error) {

	c := &models.Credentials{

		Username: "admin",

		Password: "cysi@2905",

		Url: "https://registry.cybersolindev.com",
	}

	clientlogindetails := c.Login()

	_, err := cli.RegistryLogin(ctx, clientlogindetails)
	if err != nil {

		return registry.AuthConfig{}, fmt.Errorf("Error in Authenticating")

	}

	return clientlogindetails, nil

}
