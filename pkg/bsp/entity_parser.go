package bsp

import "fmt"

func newEntityParser(data []byte) *entityParser {
	return &entityParser{data: data}
}

// entityParser reads the entity lump: blocks of quoted key/value pairs.
type entityParser struct {
	data []byte
}

// parse returns the blocks in file order.
func (p *entityParser) parse() ([]Entity, error) {
	var entities []Entity
	var current *Entity
	var key string
	haveKey := false

	data := p.data
	for i := 0; i < len(data); i++ {
		switch c := data[i]; c {
		case 0:
			// The lump is a C string. Anything after the terminator is padding.
			i = len(data)
		case ' ', '\t', '\r', '\n':
		case '{':
			if current != nil {
				return nil, fmt.Errorf("entity lump: nested block at byte %d", i)
			}
			block := newEntity(nil)
			current = &block
		case '}':
			if current == nil || haveKey {
				return nil, fmt.Errorf("entity lump: unexpected end of block at byte %d", i)
			}
			entities = append(entities, *current)
			current = nil
		case '"':
			end := i + 1
			for end < len(data) && data[end] != '"' {
				end++
			}
			if end == len(data) {
				return nil, fmt.Errorf("entity lump: unterminated string at byte %d", i)
			}
			if current == nil {
				return nil, fmt.Errorf("entity lump: string outside a block at byte %d", i)
			}
			text := string(data[i+1 : end])
			if haveKey {
				current.Keys = append(current.Keys, newKeyValue(key, text))
			} else {
				key = text
			}
			haveKey = !haveKey
			i = end
		default:
			return nil, fmt.Errorf("entity lump: unexpected byte 0x%02x at %d", c, i)
		}
	}
	if current != nil {
		return nil, fmt.Errorf("entity lump: unterminated block")
	}

	return entities, nil
}
