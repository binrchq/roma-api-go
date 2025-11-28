package roma_api_go

import (
	"time"
)

type LinuxConfig struct {
	ID          int64     `json:"ID"`
	Hostname    string    `json:"HOSTNAME"`
	Port        int       `json:"PORT"`
	IPv4Pub     string    `json:"IPV4_PUB"`
	PortActual  int       `json:"PORT_ACTUAL"`
	IPv4Priv    string    `json:"IPV4_PRIV"`
	IPv6        string    `json:"IPV6"`
	PortIPv6    int       `json:"PORT_IPV6"`
	Password    string    `json:"PASSWORD"`
	Username    string    `json:"USERNAME"`
	PrivateKey  string    `json:"PRIVATE_KEY"`
	Description string    `json:"DESCRIPTION"`
	CreatedAt   time.Time `json:"CREATED_AT"`
	UpdatedAt   time.Time `json:"UPDATED_AT"`
}

type RouterConfig struct {
	ID          int64     `json:"ID"`
	RouterName  string    `json:"ROUTER_NAME"`
	WebPort     int       `json:"WEB_PORT"`
	WebUsername string    `json:"WEB_USERNAME"`
	WebPassword string    `json:"WEB_PASSWORD"`
	Port        int       `json:"PORT"`
	IPv4Pub     string    `json:"IPV4_PUB"`
	IPv4Priv    string    `json:"IPV4_PRIV"`
	IPv6        string    `json:"IPV6"`
	Password    string    `json:"PASSWORD"`
	Username    string    `json:"USERNAME"`
	PrivateKey  string    `json:"PRIVATE_KEY"`
	Description string    `json:"DESCRIPTION"`
	CreatedAt   time.Time `json:"CREATED_AT"`
	UpdatedAt   time.Time `json:"UPDATED_AT"`
}

type DatabaseConfig struct {
	ID           int64     `json:"ID"`
	DatabaseNick string    `json:"DATABASE_NICK"`
	DatabaseName string    `json:"DATABASE_NAME"`
	DatabaseType string    `json:"DATABASE_TYPE"`
	Port         int       `json:"PORT"`
	IPv4Pub      string    `json:"IPV4_PUB"`
	IPv4Priv     string    `json:"IPV4_PRIV"`
	IPv6         string    `json:"IPV6"`
	Password     string    `json:"PASSWORD"`
	Username     string    `json:"USERNAME"`
	PrivateKey   string    `json:"PRIVATE_KEY"`
	Description  string    `json:"DESCRIPTION"`
	CreatedAt    time.Time `json:"CREATED_AT"`
	UpdatedAt    time.Time `json:"UPDATED_AT"`
}

type WindowsConfig struct {
	ID          int64     `json:"ID"`
	Hostname    string    `json:"HOSTNAME"`
	Port        int       `json:"PORT"`
	IPv4Pub     string    `json:"IPV4_PUB"`
	IPv4Priv    string    `json:"IPV4_PRIV"`
	IPv6        string    `json:"IPV6"`
	PortIPv6    int       `json:"PORT_IPV6"`
	Password    string    `json:"PASSWORD"`
	Username    string    `json:"USERNAME"`
	Description string    `json:"DESCRIPTION"`
	CreatedAt   time.Time `json:"CREATED_AT"`
	UpdatedAt   time.Time `json:"UPDATED_AT"`
}

type DockerConfig struct {
	ID            int64     `json:"ID"`
	ContainerName string    `json:"CONTAINER_NAME"`
	Port          int       `json:"PORT"`
	IPv4Priv      string    `json:"IPV4_PRIV"`
	IPv6          string    `json:"IPV6"`
	PortIPv6      int       `json:"PORT_IPV6"`
	Password      string    `json:"PASSWORD"`
	Username      string    `json:"USERNAME"`
	PrivateKey    string    `json:"PRIVATE_KEY"`
	Description   string    `json:"DESCRIPTION"`
	CreatedAt     time.Time `json:"CREATED_AT"`
	UpdatedAt     time.Time `json:"UPDATED_AT"`
}

type SwitchConfig struct {
	ID          int64     `json:"ID"`
	SwitchName  string    `json:"SWITCH_NAME"`
	Port        int       `json:"PORT"`
	IPv4Pub     string    `json:"IPV4_PUB"`
	PortActual  int       `json:"PORT_ACTUAL"`
	IPv4Priv    string    `json:"IPV4_PRIV"`
	IPv6        string    `json:"IPV6"`
	PortIPv6    int       `json:"PORT_IPV6"`
	Password    string    `json:"PASSWORD"`
	Username    string    `json:"USERNAME"`
	Description string    `json:"DESCRIPTION"`
	CreatedAt   time.Time `json:"CREATED_AT"`
	UpdatedAt   time.Time `json:"UPDATED_AT"`
}

type User struct {
	ID        uint      `json:"ID"`
	Username  string    `json:"USERNAME"`
	Name      string    `json:"NAME"`
	Nickname  string    `json:"NICKNAME"`
	Email     string    `json:"EMAIL"`
	PublicKey string    `json:"PUBLIC_KEY"`
	CreatedAt time.Time `json:"CREATED_AT"`
	UpdatedAt time.Time `json:"UPDATED_AT"`
}

type Role struct {
	ID        uint   `json:"ID"`
	Name      string `json:"NAME"`
	Desc      string `json:"DESC"`
	CreatedAt int64  `json:"CREATED_AT"`
	UpdatedAt int64  `json:"UPDATED_AT"`
}

type CreateUserRequest struct {
	Username  string   `json:"USERNAME"`
	Name      string   `json:"NAME"`
	Nickname  string   `json:"NICKNAME"`
	Password  string   `json:"PASSWORD"`
	PublicKey string   `json:"PUBLIC_KEY"`
	Email     string   `json:"EMAIL"`
	RoleIDs   []uint64 `json:"ROLE_IDS"`
}

type Apikey struct {
	ID          uint      `json:"ID"`
	Apikey      string    `json:"API_KEY"`
	Description string    `json:"DESCRIPTION"`
	ExpiresAt   time.Time `json:"EXPIRES_AT"`
	CreatedAt   time.Time `json:"CREATED_AT"`
	UpdatedAt   time.Time `json:"UPDATED_AT"`
}

type CreateApikeyRequest struct {
	Description string `json:"DESCRIPTION"`
	ExpiresDays int    `json:"EXPIRES_DAYS"`
}

type Space struct {
	ID          uint      `json:"ID"`
	Name        string    `json:"NAME"`
	Description string    `json:"DESCRIPTION"`
	IsActive    bool      `json:"IS_ACTIVE"`
	CreatedBy   uint      `json:"CREATED_BY"`
	CreatedAt   time.Time `json:"CREATED_AT"`
	UpdatedAt   time.Time `json:"UPDATED_AT"`
}

type CreateSpaceRequest struct {
	Name        string `json:"NAME"`
	Description string `json:"DESCRIPTION"`
}

type SystemInfo struct {
	System     map[string]interface{} `json:"SYSTEM"`
	Statistics map[string]interface{} `json:"STATISTICS"`
	SSHService map[string]interface{} `json:"SSH_SERVICE"`
	Roles      []Role                 `json:"ROLES"`
}
