package Dto

type DockerDaemonConfig struct {
	AllowNondistributableArtifacts []string          `json:"allow-nondistributable-artifacts,omitempty"`
	APICorsHeader                  string            `json:"api-cors-header,omitempty"`
	AuthorizationPlugins           []string          `json:"authorization-plugins,omitempty"`
	Bip                            string            `json:"bip,omitempty"`
	Bridge                         string            `json:"bridge,omitempty"`
	CgroupParent                   string            `json:"cgroup-parent,omitempty"`
	ClusterStore                   string            `json:"cluster-store,omitempty"`
	ClusterStoreOpts               map[string]string `json:"cluster-store-opts,omitempty"`
	ClusterAdvertise               string            `json:"cluster-advertise,omitempty"`
	Debug                          bool              `json:"debug,omitempty"`
	DefaultCgroupnsMode            string            `json:"default-cgroupns-mode,omitempty"`
	DefaultUlimits                 map[string]struct {
		Name string `json:"name,omitempty"`
		Soft int    `json:"soft,omitempty"`
		Hard int    `json:"hard,omitempty"`
	} `json:"default-ulimits,omitempty"`
	DNS                       []string          `json:"dns,omitempty"`
	DNSOpts                   []string          `json:"dns-opts,omitempty"`
	DNSSearch                 []string          `json:"dns-search,omitempty"`
	ExecOpts                  []string          `json:"exec-opts,omitempty"`
	ExecRoot                  string            `json:"exec-root,omitempty"`
	Experimental              bool              `json:"experimental,omitempty"`
	Features                  map[string]bool   `json:"features,omitempty"`
	FixedCIDR                 string            `json:"fixed-cidr,omitempty"`
	FixedCIDRv6               string            `json:"fixed-cidr-v6,omitempty"`
	Group                     string            `json:"group,omitempty"`
	Hosts                     []string          `json:"hosts,omitempty"`
	Icc                       bool              `json:"icc,omitempty"`
	Init                      bool              `json:"init,omitempty"`
	InitPath                  string            `json:"init-path,omitempty"`
	InsecureRegistries        []string          `json:"insecure-registries,omitempty"`
	IP                        string            `json:"ip,omitempty"`
	IPForward                 bool              `json:"ip-forward,omitempty"`
	IPMasq                    bool              `json:"ip-masq,omitempty"`
	Iptables                  bool              `json:"iptables,omitempty"`
	Ip6tables                 bool              `json:"ip6tables,omitempty"`
	IPv6                      bool              `json:"ipv6,omitempty"`
	Labels                    []string          `json:"labels,omitempty"`
	LiveRestore               bool              `json:"live-restore,omitempty"`
	LogDriver                 string            `json:"log-driver,omitempty"`
	LogLevel                  string            `json:"log-level,omitempty"`
	LogOpts                   map[string]string `json:"log-opts,omitempty"`
	MaxConcurrentDownloads    int               `json:"max-concurrent-downloads,omitempty"`
	MaxConcurrentUploads      int               `json:"max-concurrent-uploads,omitempty"`
	MaxDownloadAttempts       int               `json:"max-download-attempts,omitempty"`
	Mtu                       int               `json:"mtu,omitempty"`
	NoNewPrivileges           bool              `json:"no-new-privileges,omitempty"`
	NodeGenericResources      []string          `json:"node-generic-resources,omitempty"`
	OOMScoreAdjust            int               `json:"oom-score-adjust,omitempty"`
	Pidfile                   string            `json:"pidfile,omitempty"`
	RawLogs                   bool              `json:"raw-logs,omitempty"`
	RegistryMirrors           []string          `json:"registry-mirrors,omitempty"`
	SeccompProfile            string            `json:"seccomp-profile,omitempty"`
	SelinuxEnabled            bool              `json:"selinux-enabled,omitempty"`
	ShutdownTimeout           int               `json:"shutdown-timeout,omitempty"`
	StorageDriver             string            `json:"storage-driver,omitempty"`
	StorageOpts               []string          `json:"storage-opts,omitempty"`
	SwarmDefaultAdvertiseAddr string            `json:"swarm-default-advertise-addr,omitempty"`
	TLS                       bool              `json:"tls,omitempty"`
	TLSCACert                 string            `json:"tlscacert,omitempty"`
	TLSCert                   string            `json:"tlscert,omitempty"`
	TLSKey                    string            `json:"tlskey,omitempty"`
	TLSVerify                 bool              `json:"tlsverify,omitempty"`
	UserlandProxy             bool              `json:"userland-proxy,omitempty"`
	UserlandProxyPath         string            `json:"userland-proxy-path,omitempty"`
	UsernsRemap               string            `json:"userns-remap,omitempty"`
}

type DockerConfig struct {
	Auths             map[string]AuthConfig `json:"auths,omitempty"`
	CredsStore        string                `json:"credsStore,omitempty"`
	CredHelpers       map[string]string     `json:"credHelpers,omitempty"`
	CurrentContext    string                `json:"currentContext,omitempty"`
	DetachKeys        string                `json:"detachKeys,omitempty"`
	Experimental      string                `json:"experimental,omitempty"`
	StackOrchestrator string                `json:"stackOrchestrator,omitempty"`
	PsFormat          string                `json:"psFormat,omitempty"`
	ImagesFormat      string                `json:"imagesFormat,omitempty"`
	Plugins           PluginsConfig         `json:"plugins,omitempty"`
	Proxies           ProxiesConfig         `json:"proxies,omitempty"`
	HttpHeaders       map[string]string     `json:"HttpHeaders,omitempty"`
}

type AuthConfig struct {
	Auth  string `json:"auth,omitempty"`
	Email string `json:"email,omitempty"`
}

type PluginsConfig struct {
	Volume        []string `json:"volume,omitempty"`
	Network       []string `json:"network,omitempty"`
	Authorization []string `json:"authorization,omitempty"`
}

type ProxiesConfig struct {
	Default ProxyConfig `json:"default,omitempty"`
}

type ProxyConfig struct {
	HTTPProxy  string `json:"httpProxy,omitempty"`
	HTTPSProxy string `json:"httpsProxy,omitempty"`
	NoProxy    string `json:"noProxy,omitempty"`
}
