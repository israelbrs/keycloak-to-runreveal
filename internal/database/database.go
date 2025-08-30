package database

import (
	"database/sql"
	"fmt"
	"time"

	"run-reveal-logging-worker/internal/config"
	"run-reveal-logging-worker/internal/models"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

// DB representa a conexão com o banco de dados
type DB struct {
	conn *sql.DB
}

// New cria uma nova conexão com o banco de dados
func New(cfg *config.Config) (*DB, error) {
	conn, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar com o banco de dados: %w", err)
	}

	// Testa a conexão
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("erro ao testar conexão com o banco de dados: %w", err)
	}

	// Configurações de pool de conexões
	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)

	logrus.Info("Conexão com o banco de dados estabelecida")

	return &DB{conn: conn}, nil
}

// Close fecha a conexão com o banco de dados
func (db *DB) Close() error {
	return db.conn.Close()
}

// GetEventsByDateRange busca eventos por intervalo de datas
func (db *DB) GetEventsByDateRange(startTime, endTime int64, limit, offset int) ([]*models.KeycloakEvent, error) {
	query := `
		SELECT ee.id,
			   COALESCE(client_id, '') as client_id,
			   COALESCE(details_json, '') as details_json,
			   COALESCE(error, '') as error,
			   COALESCE(ip_address, '') as ip_address,
			   COALESCE(ee.realm_id, '') as realm_id,
			   COALESCE(session_id, '') as session_id,
			   event_time,
			   COALESCE(type, '') as type,
			   COALESCE(user_id, '') as user_id,
			    COALESCE(ue.username, '') as username,
			    COALESCE(ue.email, '')    as email
		FROM event_entity ee
			LEFT JOIN user_entity ue ON ee.user_id = ue.id
		WHERE event_time >= $1 AND event_time < $2
		ORDER BY event_time ASC
		LIMIT $3 OFFSET $4
	`

	logrus.Debugf("Executando query: startTime=%d, endTime=%d, limit=%d, offset=%d", startTime, endTime, limit, offset)

	start := time.Now()
	rows, err := db.conn.Query(query, startTime, endTime, limit, offset)
	queryDuration := time.Since(start)

	logrus.Debugf("Query executada em %v", queryDuration)

	if err != nil {
		return nil, fmt.Errorf("erro ao executar query: %w", err)
	}
	defer rows.Close()

	var events []*models.KeycloakEvent
	for rows.Next() {
		event := &models.KeycloakEvent{}
		var clientID, detailsJSON, errorMsg, ipAddress, realmID, sessionID, eventType, username, userID, email sql.NullString

		err := rows.Scan(
			&event.ID,
			&clientID,
			&detailsJSON,
			&errorMsg,
			&ipAddress,
			&realmID,
			&sessionID,
			&event.EventTime,
			&eventType,
			&userID,
			&username,
			&email,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao fazer scan do resultado: %w", err)
		}

		// Converte sql.NullString para string
		event.ClientID = clientID.String
		event.Error = errorMsg.String
		event.IPAddress = ipAddress.String
		event.RealmID = realmID.String
		event.SessionID = sessionID.String
		event.Type = eventType.String
		event.UserID = userID.String
		event.Username = username.String
		event.Email = email.String

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar sobre os resultados: %w", err)
	}

	return events, nil
}

// CountEventsByDateRange conta eventos por intervalo de datas
func (db *DB) CountEventsByDateRange(startTime, endTime int64) (int, error) {
	query := `
		SELECT COUNT(1)
		FROM event_entity
		WHERE event_time >= $1 AND event_time < $2
	`

	var count int
	err := db.conn.QueryRow(query, startTime, endTime).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("erro ao contar eventos: %w", err)
	}

	return count, nil
}

// GetLatestEventTime retorna o timestamp do evento mais recente
func (db *DB) GetLatestEventTime() (int64, error) {
	query := `
		SELECT COALESCE(MAX(event_time), 0)
		FROM event_entity
	`

	var latestTime int64
	err := db.conn.QueryRow(query).Scan(&latestTime)
	if err != nil {
		return 0, fmt.Errorf("erro ao buscar último evento: %w", err)
	}

	return latestTime, nil
}

// GetOldestEventTime retorna o timestamp do evento mais antigo, mas nunca anterior a 2025
func (db *DB) GetOldestEventTime() (int64, error) {
	query := `
		SELECT COALESCE(MIN(event_time), 0)
		FROM event_entity
	`

	var oldestTime int64
	err := db.conn.QueryRow(query).Scan(&oldestTime)
	if err != nil {
		return 0, fmt.Errorf("erro ao buscar primeiro evento: %w", err)
	}

	// Timestamp para 1º de janeiro de 2025 00:00:00 UTC em milissegundos
	// 2025-01-01 00:00:00 UTC = 1735689600 segundos * 1000 = 1735689600000 ms
	minTime2025 := int64(1754006400000)

	// Retorna o maior valor entre o evento mais antigo e 1º de janeiro de 2025
	if oldestTime == 0 || oldestTime < minTime2025 {
		return minTime2025, nil
	}

	return oldestTime, nil
}
