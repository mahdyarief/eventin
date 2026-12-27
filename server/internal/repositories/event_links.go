package repositories

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"eventin/internal/models"
)

type jsonbEventLinks []models.EventLink

func (l *jsonbEventLinks) Scan(value any) error {
	if value == nil {
		*l = []models.EventLink{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("unsupported extra_links type %T", value)
	}
	if len(raw) == 0 {
		*l = []models.EventLink{}
		return nil
	}
	var links []models.EventLink
	if err := json.Unmarshal(raw, &links); err != nil {
		return err
	}
	if links == nil {
		links = []models.EventLink{}
	}
	*l = links
	return nil
}

func (l jsonbEventLinks) Value() (driver.Value, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(l)
}
