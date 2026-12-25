package sqlschema

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// The databases a diagram's tables can be written for
const (
	PostgreSQL = "postgresql"
	MySQL      = "mysql"
)

// Conversion is a column written with another type than drawn, the database not having that one
type Conversion struct {
	Column string `json:"column"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// writtenType is a drawn type as a database takes it
type writtenType struct {
	name string
	// auto is a type that numbers its own rows, and unkeyable one no key can be made of
	auto, unkeyable bool
}

type dialect struct {
	title string
	mark  string
	read  func(kind string) (writtenType, bool)
}

var dialects = map[string]dialect{
	PostgreSQL: {title: "PostgreSQL", mark: `"`, read: postgresType},
	MySQL:      {title: "MySQL", mark: "`", read: mysqlType},
}

// IsDialect reports whether tables can be written for the database
func IsDialect(name string) bool {
	_, ok := dialects[name]

	return ok
}

// a type can't be quoted, so only what reads as one is written
var (
	postgresPattern = regexp.MustCompile(`(?i)^(double precision|character varying|bit varying|national character varying|national character|[a-z_][a-z0-9_]*)( ?\( ?\d+( ?, ?-?\d+)?\))?( (with|without) time zone)?( ?\[\d*\])*$`)
	mysqlPattern    = regexp.MustCompile(`(?i)^([a-z_][a-z0-9_]*(?: [a-z]+)*?)( ?\( ?\d+(?: ?, ?\d+)?\))?((?: (?:unsigned|signed|zerofill))*)( (?:with|without) time zone)?$`)
	// nothing in a listed value can end its quotes
	mysqlList = regexp.MustCompile(`(?i)^(enum|set) ?\('[^'\\]*'( ?, ?'[^'\\]*')*\)$`)
)

var (
	mysqlTypes = []string{
		"tinyint", "smallint", "mediumint", "int", "integer", "bigint", "int2", "int4", "int8", "decimal", "numeric",
		"float", "float4", "float8", "double", "double precision", "real", "bit", "bool", "boolean", "date", "datetime",
		"timestamp", "time", "year", "char", "character", "nchar", "binary",
	}
	// these need a length
	mysqlSized = []string{"varchar", "nvarchar", "varbinary", "character varying", "national character varying"}
	// MySQL keys these only by a length, which the drawing doesn't say
	mysqlUnkeyable = []string{
		"tinyblob", "blob", "mediumblob", "longblob", "tinytext", "text", "mediumtext", "longtext", "json", "geometry",
		"point", "linestring", "polygon",
	}
	mysqlSerials = map[string]string{
		"smallserial": "smallint", "serial2": "smallint", "serial": "int", "serial4": "int", "bigserial": "bigint",
		"serial8": "bigint",
	}
	// PostgreSQL types with one plain counterpart
	mysqlNames = map[string]string{"uuid": "char(36)", "jsonb": "json", "bytea": "longblob"}
)

func postgresType(kind string) (writtenType, bool) {
	return writtenType{name: kind}, postgresPattern.MatchString(kind)
}

func mysqlType(kind string) (writtenType, bool) {
	if mysqlList.MatchString(kind) {
		return writtenType{name: kind}, true
	}
	m := mysqlPattern.FindStringSubmatch(kind)
	if m == nil {
		return writtenType{}, false
	}
	base, size, attributes, zone := strings.ToLower(m[1]), m[2], m[3], strings.ToLower(m[4])
	// PostgreSQL keeps microseconds unless told otherwise, MySQL none
	precise := cmp.Or(size, "(6)")
	plain := attributes == "" && zone == ""
	switch {
	case base == "timestamp" && zone == " with time zone", base == "timestamptz" && plain:
		return writtenType{name: "timestamp" + precise}, true
	case base == "timestamp" && zone != "":
		return writtenType{name: "datetime" + precise}, true
	case base == "time" && zone == " without time zone":
		return writtenType{name: "time" + precise}, true
	case zone != "":
		return writtenType{}, false
	case mysqlSerials[base] != "" && plain && size == "":
		return writtenType{name: mysqlSerials[base], auto: true}, true
	case mysqlNames[base] != "" && plain && size == "":
		name := mysqlNames[base]

		return writtenType{name: name, unkeyable: slices.Contains(mysqlUnkeyable, name)}, true
	case slices.Contains(mysqlTypes, base):
		return writtenType{name: kind}, true
	case slices.Contains(mysqlSized, base) && size != "":
		return writtenType{name: kind}, true
	case slices.Contains(mysqlUnkeyable, base):
		return writtenType{name: kind, unkeyable: true}, true
	}

	return writtenType{}, false
}

func (d dialect) quote(name string) string {
	name = strings.Map(printable, name)

	return d.mark + strings.ReplaceAll(name, d.mark, d.mark+d.mark) + d.mark
}

func (d dialect) qualified(name string) string {
	if schema, table, ok := strings.Cut(name, "."); ok && schema != "" && table != "" {
		return d.quote(schema) + "." + d.quote(table)
	}

	return d.quote(name)
}

func (d dialect) list(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = d.quote(n)
	}

	return strings.Join(quoted, ", ")
}
