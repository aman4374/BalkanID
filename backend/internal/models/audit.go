package models

import (
    "time"
    "github.com/google/uuid"
    "database/sql/driver"
    "encoding/json"
)

type AuditLog struct {
    ID           uuid.UUID  `json:"id" db:"id"`
    UserID       uuid.UUID  `json:"user_id" db:"user_id"`
    Action       string     `json:"action" db:"action"`
    ResourceType string     `json:"resource_type" db:"resource_type"`
    ResourceID   *uuid.UUID `json:"resource_id,omitempty" db:"resource_id"`
    Details      JSONB      `json:"details" db:"details"`
    IPAddress    string     `json:"ip_address" db:"ip_address"`
    UserAgent    string     `json:"user_agent" db:"user_agent"`
    CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
    return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
    bytes, ok := value.([]byte)
    if !ok {
        return nil
    }
    return json.Unmarshal(bytes, j)
}