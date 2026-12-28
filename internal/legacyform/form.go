// Package legacyform downgrades current Dragonfly form documents to the JSON
// schema used before menu elements and custom-form tooltips were introduced.
package legacyform

import (
	"bytes"
	"encoding/json"
)

// Keys of a form document and of its elements.
const (
	keyType    = "type"
	keyContent = "content"
	keyText    = "text"
	// keyElements lists what a current menu form shows: buttons, headers, labels and dividers.
	keyElements = "elements"
	// keyButtons lists the buttons of a menu form for clients without keyElements.
	keyButtons = "buttons"
	// keyTooltip is an element's tooltip, which old clients do not know.
	keyTooltip = "tooltip"
)

// Values of keyType: the kinds of form, and the kinds of element that are changed.
const (
	typeMenu    = "form"
	typeCustom  = "custom_form"
	typeButton  = "button"
	typeLabel   = "label"
	typeHeader  = "header"
	typeDivider = "divider"
)

// Closed is the response of a client whose player closed the form without an answer.
const Closed = "null"

// Downgrade returns an independent form document accepted by legacy clients.
// Malformed, unknown, modal, and already-compatible documents are cloned and
// returned unchanged.
func Downgrade(data []byte) []byte {
	cloned := bytes.Clone(data)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var form map[string]any
	if err := decoder.Decode(&form); err != nil {
		return cloned
	}

	switch form[keyType] {
	case typeMenu:
		elements, ok := form[keyElements].([]any)
		if !ok {
			return cloned
		}
		buttons := make([]any, 0, len(elements))
		body, _ := form[keyContent].(string)
		for _, raw := range elements {
			element, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			switch element[keyType] {
			case typeButton:
				delete(element, keyType)
				delete(element, keyTooltip)
				buttons = append(buttons, element)
			case typeHeader, typeLabel:
				if text, ok := element[keyText].(string); ok && text != "" {
					if body != "" {
						body += "\n"
					}
					body += text
				}
			}
		}
		form[keyContent] = body
		form[keyButtons] = buttons
		delete(form, keyElements)
	case typeCustom:
		content, ok := form[keyContent].([]any)
		if !ok {
			return cloned
		}
		for index, raw := range content {
			element, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			delete(element, keyTooltip)
			switch element[keyType] {
			case typeDivider:
				content[index] = map[string]any{keyType: typeLabel, keyText: ""}
			case typeHeader:
				element[keyType] = typeLabel
			}
		}
		form[keyContent] = content
	default:
		return cloned
	}

	encoded, err := json.Marshal(form)
	if err != nil {
		return cloned
	}
	return encoded
}
