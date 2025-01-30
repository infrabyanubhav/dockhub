package models

type Repo struct {
	Project     string `json:"project"`
	RepoName    string `json:"repo_name"`
	Tag         string `json:"tag"`
	FullName    string `json:"full_name"`
	TriggerTime int64  `json:"trigger_time"`
	ImageID     string `json:"image_id"`
	ProjectType string `json:"project_type"`
}

var DB_REPO *Repo = &Repo{}
