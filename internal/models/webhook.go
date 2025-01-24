package models

type Webhook struct {
	Event  string `json:"event_type"`
	Events []struct {
		Project     string `json:"project"`
		RepoName    string `json:"repo_name"`
		Tag         string `json:"tag"`
		FullName    string `json:"full_name"`
		TriggerTime int64  `json:"trigger_time"`
		ImageID     string `json:"image_id"`
		ProjectType string `json:"project_type"`
	} `json:"events"`
}

// Initialize Hooklist as an empty slice
var Hooklist []Webhook

func (c *Webhook) Save() {
	// Check if Hooklist is nil and initialize it if needed

	Hooklist = append(Hooklist, *c)

	// Append the new Webhook to the Hooklist

}
