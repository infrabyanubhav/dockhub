package auth

import (
	"automation/v/internal/models"
	"context"
	"fmt"
	"os"

	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
)

func Auth(cli client.Client, ctx context.Context) (registry.AuthConfig, error) {

	// Get credentials from environment variables
	username := os.Getenv("DOCKER_REGISTRY_USERNAME")
	password := os.Getenv("DOCKER_REGISTRY_PASSWORD")
	url := os.Getenv("DOCKER_REGISTRY_URL")

	// Validate that all required environment variables are set
	if username == "" || password == "" || url == "" {
		return registry.AuthConfig{}, fmt.Errorf("missing required environment variables: DOCKER_REGISTRY_USERNAME, DOCKER_REGISTRY_PASSWORD, or DOCKER_REGISTRY_URL")
	}

	c := &models.Credentials{
		Username: username,
		Password: password,
		Url:      url,
	}

	clientlogindetails := c.Login()

	_, err := cli.RegistryLogin(ctx, clientlogindetails)
	if err != nil {

		return registry.AuthConfig{}, fmt.Errorf("Error in Authenticating")

	}

	return clientlogindetails, nil

}
