package extension

type InstallRequest struct {
	Key     string `json:"key" binding:"required" validate:"required,min=1,max=64"`
	Name    string `json:"name" binding:"required" validate:"required,min=1,max=128"`
	Version string `json:"version"`
	Source  string `json:"source"`
	Type    string `json:"type" binding:"required"`
}
