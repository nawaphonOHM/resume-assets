package handler

import "strings"

type assetEntityTag struct {
	opaque string
	star   bool
}

func matchAssetEntityTagList(value string, responseTag assetEntityTag) bool {
	for _, member := range splitAssetEntityTagList(value) {
		if matchAssetEntityTag(member, responseTag) {
			return true
		}
	}
	return false
}

func matchAssetEntityTag(value string, responseTag assetEntityTag) bool {
	tag, valid := parseAssetEntityTag(value)
	return valid && !tag.star && tag.opaque == responseTag.opaque
}

func splitAssetEntityTagList(value string) []string {
	var members []string
	var splitter assetEntityTagSplitter
	start := 0
	for index := 0; index < len(value); index++ {
		if splitter.delimiter(value[index]) {
			members = append(members, value[start:index])
			start = index + 1
		}
	}
	return append(members, value[start:])
}

type assetEntityTagSplitter struct {
	inQuotes bool
}

func (s *assetEntityTagSplitter) delimiter(character byte) bool {
	if character == '"' {
		s.inQuotes = !s.inQuotes
	}
	return character == ',' && !s.inQuotes
}

func parseAssetEntityTag(value string) (assetEntityTag, bool) {
	trimmed := strings.Trim(value, " \t")
	if trimmed == "*" {
		return assetEntityTag{star: true}, true
	}
	return parseQuotedAssetEntityTag(strings.TrimPrefix(trimmed, "W/"))
}

func parseQuotedAssetEntityTag(value string) (assetEntityTag, bool) {
	if !hasAssetEntityTagQuotes(value) {
		return assetEntityTag{}, false
	}
	opaque := value[1 : len(value)-1]
	return assetEntityTag{opaque: opaque}, validAssetEntityTagOpaque(opaque)
}

func hasAssetEntityTagQuotes(value string) bool {
	return len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"'
}

func validAssetEntityTagOpaque(opaque string) bool {
	for index := 0; index < len(opaque); index++ {
		if !validAssetEntityTagCharacter(opaque[index]) {
			return false
		}
	}
	return true
}

func validAssetEntityTagCharacter(character byte) bool {
	return character == '!' || character >= '#' && character != '\x7f'
}
