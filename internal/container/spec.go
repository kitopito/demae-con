package container

import "time"

type ContainerConfig struct {
	ID        string `json:"id"`
	ImageName string `json:"image_name"`
	Command   []string `json:"command"`
	CreatedAt time.Time `json:"created_at"`
}