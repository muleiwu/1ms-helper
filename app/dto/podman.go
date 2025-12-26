package Dto

// RegistriesConfig Podman registries.conf 配置结构
// 用于解析和序列化 Podman 的镜像仓库配置文件
type RegistriesConfig struct {
	UnqualifiedSearchRegistries []string   `toml:"unqualified-search-registries,omitempty"`
	Registries                  []Registry `toml:"registry,omitempty"`
}

// Registry 单个 registry 配置
// 表示一个镜像仓库的配置，包括前缀、位置和镜像列表
type Registry struct {
	Prefix         string   `toml:"prefix,omitempty"`
	Location       string   `toml:"location,omitempty"`
	Insecure       bool     `toml:"insecure,omitempty"`
	Blocked        bool     `toml:"blocked,omitempty"`
	MirrorByDigest bool     `toml:"mirror-by-digest-only,omitempty"`
	Mirrors        []Mirror `toml:"mirror,omitempty"`
}

// Mirror 镜像加速配置
// 表示一个镜像加速服务的配置
type Mirror struct {
	Location string `toml:"location"`
	Insecure bool   `toml:"insecure,omitempty"`
}
