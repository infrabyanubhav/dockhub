package models

type Repo struct {
	Project     string `bson:"project"`
	RepoName    string `bson:"repo_name"`
	Tag         string `bson:"tag"`
	FullName    string `bson:"full_name"`
	TriggerTime int64  `bson:"trigger_time"`
	ImageID     string `bson:"image_id"`
	ProjectType string `bson:"project_type"`
}

var DB_REPO *Repo = &Repo{}

type Containermodel struct {
	ContainerID   string   `bson:"container_id"`
	ContainerName string   `bson:"container_name"`
	Status        string   `bson:"status"`
	Health        string   `bson:"health"`
	CreatedAt     string   `bson:"created_at"`
	Ports         []string `bson:"ports"`
}

type ImageIDWithTime struct {
	ImageID string `bson:"image_id"`
	AddedAt string `bson:"added_at"` // Time when the image ID was added
}

type Logs struct {
	ErrorLogs      []string `bson:"errorlogs"`
	InfoLogs       []string `bson:"infologs"`
	Vulnerabilties []string `bson:"vulnerabilites"`
	Signature      bool     `bson:"vulnerabilities"`
}

type Imagemodel struct {
	ImageName  string            `bson:"image_name"`
	Repo       Repo              `bson:"repo"`
	ImageIDs   []ImageIDWithTime `bson:"image_ids"` // Updated to include timestamp
	Containers []Containermodel  `bson:"containers"`
}

// =====================================================
// Database Operations Section
// This section contains functions that deal with
// saving, updating, and managing image-related data
// in MongoDB. All database interactions related to
// Imagemodel should be handled here.
// =====================================================

// SaveInDB is a placeholder function for saving an image model to MongoDB.
// In the future, this function should implement the logic to store the Imagemodel struct
// into the appropriate database collection.

func (img *Imagemodel) SaveInDB() {
	// TODO: Implement database save logic
	return
}
