package parser

type IParser interface {
	Parse(data []byte) (map[string]any, error)
	Name() string
}
