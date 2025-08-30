package models

import (
	"testing"
	"time"
)

func TestKeycloakEvent_ConvertToRunReveal(t *testing.T) {
	// Dados de teste baseados no exemplo fornecido
	keycloakEvent := &KeycloakEvent{
		ID:          "ed6811d2-b6f6-4901-8779-135daef53d59",
		ClientID:    "agilize-legacy-client",
		DetailsJSON: `{"auth_method":"openid-connect","auth_type":"code","response_type":"code","redirect_uri":"https://app.agilize.com.br/#/impostos","consent":"no_consent_required","code_id":"72210ec2-ca85-445d-84db-5d3792f09bb4","response_mode":"fragment","username":"39405315000154"}`,
		Error:       "",
		IPAddress:   "177.50.195.217",
		RealmID:     "AgilizeAPPs",
		SessionID:   "72210ec2-ca85-445d-84db-5d3792f09bb4",
		EventTime:   1739877210958,
		Type:        "LOGIN",
		UserID:      "4154e442-3f1e-4384-8b02-0f72409da6a9",
	}

	// Converte para RunReveal
	runRevealEvent, err := keycloakEvent.ConvertToRunReveal()
	if err != nil {
		t.Fatalf("Erro ao converter evento: %v", err)
	}

	// Testa campos básicos
	if runRevealEvent.EventID != keycloakEvent.ID {
		t.Errorf("EventID esperado %s, obtido %s", keycloakEvent.ID, runRevealEvent.EventID)
	}

	if runRevealEvent.EventName != keycloakEvent.Type {
		t.Errorf("EventName esperado %s, obtido %s", keycloakEvent.Type, runRevealEvent.EventName)
	}

	if runRevealEvent.SrcIP != keycloakEvent.IPAddress {
		t.Errorf("SrcIP esperado %s, obtido %s", keycloakEvent.IPAddress, runRevealEvent.SrcIP)
	}

	if runRevealEvent.ServiceName != "keycloak" {
		t.Errorf("ServiceName esperado keycloak, obtido %s", runRevealEvent.ServiceName)
	}

	if !runRevealEvent.ReadOnly {
		t.Error("ReadOnly deveria ser true")
	}

	// Testa conversão de timestamp
	expectedTime := time.Unix(keycloakEvent.EventTime/1000, (keycloakEvent.EventTime%1000)*1000000)
	if !runRevealEvent.EventTime.Equal(expectedTime) {
		t.Errorf("EventTime esperado %v, obtido %v", expectedTime, runRevealEvent.EventTime)
	}

	// Testa actor
	if runRevealEvent.Actor["id"] != keycloakEvent.UserID {
		t.Errorf("Actor id esperado %s, obtido %s", keycloakEvent.UserID, runRevealEvent.Actor["user_id"])
	}

	if runRevealEvent.Actor["client_id"] != keycloakEvent.ClientID {
		t.Errorf("Actor client_id esperado %s, obtido %s", keycloakEvent.ClientID, runRevealEvent.Actor["client_id"])
	}

	if runRevealEvent.Actor["session_id"] != keycloakEvent.SessionID {
		t.Errorf("Actor session_id esperado %s, obtido %s", keycloakEvent.SessionID, runRevealEvent.Actor["session_id"])
	}

	// Testa tags
	if runRevealEvent.Tags["realm_id"] != keycloakEvent.RealmID {
		t.Errorf("Tags realm_id esperado %s, obtido %s", keycloakEvent.RealmID, runRevealEvent.Tags["realm_id"])
	}

	if runRevealEvent.Tags["event_type"] != keycloakEvent.Type {
		t.Errorf("Tags event_type esperado %s, obtido %s", keycloakEvent.Type, runRevealEvent.Tags["event_type"])
	}

	// Testa se detalhes JSON foram parseados para tags
	if runRevealEvent.Tags["auth_method"] != "openid-connect" {
		t.Errorf("Tags auth_method esperado openid-connect, obtido %s", runRevealEvent.Tags["auth_method"])
	}

	if runRevealEvent.Tags["username"] != "39405315000154" {
		t.Errorf("Tags username esperado 39405315000154, obtido %s", runRevealEvent.Tags["username"])
	}

	// Testa resources
	expectedResources := []string{"client:agilize-legacy-client", "realm:AgilizeAPPs"}
	if len(runRevealEvent.Resources) != len(expectedResources) {
		t.Errorf("Resources esperado %d itens, obtido %d", len(expectedResources), len(runRevealEvent.Resources))
	}

	// Testa rawLog
	var rawLogEvent KeycloakEvent
	if rawLogEvent.ID != keycloakEvent.ID {
		t.Errorf("RawLog ID esperado %s, obtido %s", keycloakEvent.ID, rawLogEvent.ID)
	}
}

func TestKeycloakEvent_ConvertToRunReveal_WithError(t *testing.T) {
	// Testa evento com erro
	keycloakEvent := &KeycloakEvent{
		ID:          "53add2d5-0350-46c7-8298-c7034dc62195",
		ClientID:    "",
		DetailsJSON: "",
		Error:       "invalid_code",
		IPAddress:   "179.131.207.72",
		RealmID:     "AgilizeAPPs",
		SessionID:   "",
		EventTime:   1739877285673,
		Type:        "LOGIN_ERROR",
		UserID:      "",
	}

	runRevealEvent, err := keycloakEvent.ConvertToRunReveal()
	if err != nil {
		t.Fatalf("Erro ao converter evento com erro: %v", err)
	}

	// Testa se o erro foi incluído nas tags
	if runRevealEvent.Tags["error"] != "invalid_code" {
		t.Errorf("Tags error esperado invalid_code, obtido %s", runRevealEvent.Tags["error"])
	}

	if runRevealEvent.EventName != "LOGIN_ERROR" {
		t.Errorf("EventName esperado LOGIN_ERROR, obtido %s", runRevealEvent.EventName)
	}
}
