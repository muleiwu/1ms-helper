package Dto

type RegistrieDto struct {
	EnableRegistryMirror bool     `json:"enable_registry_mirror,omitempty"`
	EnableTrustSSC       bool     `json:"enable_trust_SSC,omitempty"`
	MirrorUrls           []string `json:"mirror_urls,omitempty"`
	Username             string   `json:"username,omitempty"`
	Password             *string  `json:"password,omitempty"`
	Name                 string   `json:"name"`
	Syno                 bool     `json:"syno"`
	Url                  string   `json:"url"`
}

type Synology72Dto struct {
	Registries []RegistrieDto `json:"registries"`
	Using      string         `json:"using"`
	Version    int            `json:"version"`
}
