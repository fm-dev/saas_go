package configuration

import (
	"reflect"
	"strings"
)

func createTableSQL(model interface{ TableName() string }, indexes ...string) string {
	mapping := reflect.TypeOf(model)
	definitions := make([]string, 0, mapping.NumField()+len(indexes))
	for i := range mapping.NumField() {
		field := mapping.Field(i)
		definitions = append(definitions, "`"+field.Tag.Get("db")+"` "+field.Tag.Get("ddl"))
	}
	definitions = append(definitions, indexes...)

	return "CREATE TABLE IF NOT EXISTS `" + model.TableName() + "` (\n    " +
		strings.Join(definitions, ",\n    ") +
		"\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;"
}
