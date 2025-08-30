package models

import (
	"time"
)

// KeycloakEvent representa um evento da tabela event_entity do Keycloak
type KeycloakEvent struct {
	ID        string `db:"id" json:"id"`
	ClientID  string `db:"client_id" json:"client_id"`
	Error     string `db:"error" json:"error"`
	IPAddress string `db:"ip_address" json:"ip_address"`
	RealmID   string `db:"realm_id" json:"realm_id"`
	SessionID string `db:"session_id" json:"session_id"`
	EventTime int64  `db:"event_time" json:"event_time"`
	Type      string `db:"type" json:"type"`
	UserID    string `db:"user_id" json:"user_id"`
	Username  string `db:"username" json:"username"`
	Email     string `db:"email" json:"email"`
}

// RunRevealEvent representa um evento no formato do RunReveal
type RunRevealEvent struct {
	EventTime   time.Time         `json:"eventTime"`
	EventName   string            `json:"eventName"`
	EventID     string            `json:"eventID"`
	SrcIP       string            `json:"srcIP"`
	Actor       map[string]string `json:"actor"`
	ServiceName string            `json:"serviceName"`
	ReadOnly    bool              `json:"readOnly"`
	Keycloak    *KeycloakEvent    `json:"keycloak"`
}

// Enrichment representa um enriquecimento no formato RunReveal
type Enrichment struct {
	Data     map[string]string `json:"data"`
	Name     string            `json:"name"`
	Provider string            `json:"provider"`
	Type     string            `json:"type"`
	Value    string            `json:"value"`
}

// ConvertToRunReveal converte um evento do Keycloak para o formato RunReveal
func (ke *KeycloakEvent) ConvertToRunReveal() (*RunRevealEvent, error) {
	// Converte o timestamp do Keycloak (milissegundos) para time.Time
	eventTime := time.Unix(ke.EventTime/1000, (ke.EventTime%1000)*1000000)

	// Pre-aloca maps com capacidade estimada para reduzir realocações
	actor := make(map[string]string, 5) // Capacidade para 5 campos típicos
	tags := make(map[string]string, 8)  // Capacidade para 8 campos típicos

	// Preenche o actor com informações do usuário e cliente
	if ke.UserID != "" {
		actor["id"] = ke.UserID
	}
	if ke.Email != "" {
		actor["email"] = ke.Email
	}
	if ke.Username != "" {
		actor["username"] = ke.Username
	}
	if ke.ClientID != "" {
		actor["client_id"] = ke.ClientID
	}
	if ke.SessionID != "" {
		actor["session_id"] = ke.SessionID
	}

	// Preenche tags com informações adicionais
	tags["realm_id"] = ke.RealmID
	tags["event_type"] = ke.Type
	if ke.Error != "" {
		tags["error"] = ke.Error
	}

	// Pre-aloca slice de recursos com capacidade estimada
	resources := make([]string, 0, 2)
	if ke.ClientID != "" {
		resources = append(resources, "client:"+ke.ClientID)
	}
	if ke.RealmID != "" {
		resources = append(resources, "realm:"+ke.RealmID)
	}

	return &RunRevealEvent{
		EventTime:   eventTime,
		EventName:   ke.Type,
		EventID:     ke.ID,
		SrcIP:       ke.IPAddress,
		Actor:       actor,
		ServiceName: "keycloak",
		Keycloak:    ke,
		ReadOnly:    true,
	}, nil
}
