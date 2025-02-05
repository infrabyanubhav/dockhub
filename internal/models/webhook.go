package models

import (
	"strings"
)

type Webhook struct {
	Type      string `json:"type"`
	OccurAt   int64  `json:"occur_at"`
	Operator  string `json:"operator"`
	EventData struct {
		Resources []struct {
			Digest      string `json:"digest"`
			Tag         string `json:"tag"`
			ResourceURL string `json:"resource_url"`
		} `json:"resources"`
		Repository struct {
			DateCreated  int64  `json:"date_created"`
			Name         string `json:"name"`
			Namespace    string `json:"namespace"`
			RepoFullName string `json:"repo_full_name"`
			RepoType     string `json:"repo_type"`
		} `json:"repository"`
	} `json:"event_data"`
}

// Task is a global Webhook instance
var Task *Webhook = &Webhook{}

// Event struct to hold adapted data
type Event struct {
	ResourceURL  string
	Name         string
	RepoFullName string
	Tag          string
}

// Adapter function to convert Webhook to Event
func (w *Webhook) Adapter() *Event {
	// Ensure we have at least one resource before accessing it
	if len(w.EventData.Resources) == 0 {
		return nil
	}

	// Extract the ResourceURL
	resourceURL := w.EventData.Resources[0].ResourceURL

	// Split the URL at @ and take the first part (without the sha256 digest)
	parts := strings.Split(resourceURL, "@")
	// The image URL should have the format: registry/repository:tag
	// Example: registry.cybersolindev.com/library/website:latest
	imageURL := parts[0]

	// Create the Event struct with adapted data
	event := &Event{
		ResourceURL:  imageURL, // Use the image URL without the sha256 digest
		Name:         w.EventData.Repository.Name,
		RepoFullName: w.EventData.Repository.RepoFullName,
		Tag:          w.EventData.Resources[0].Tag,
	}

	return event
}
