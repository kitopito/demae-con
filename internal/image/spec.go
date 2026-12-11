package image

type ImageConfig struct {
	Name string `json:"name"`
	Tag  string `json:"tag"`
	CreatedAt string `json:"created_at"`
	Command []string `json:"command"`
}