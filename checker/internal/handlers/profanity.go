package handlers

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"strings"
)

type profanityRule struct {
	category string
	stems    []string
}

var profanityRules = []profanityRule{
	{
		category: "obscene",
		stems:    []string{"бля", "бляд", "пизд", "еба", "ебл", "ебн"},
	},
	{
		category: "sexual",
		stems:    []string{"хуй", "хуе", "охуе"},
	},
	{
		category: "insult",
		stems:    []string{"сука", "мудак", "урод", "мраз", "дебил"},
	},
	{
		category: "aggressive",
		stems:    []string{"пошел", "сдох", "твар", "ублюд"},
	},
}

var categoryLabels = map[string]string{
	"obscene":    "обсценная лексика",
	"sexual":     "сексуализированная брань",
	"insult":     "оскорбительная лексика",
	"aggressive": "агрессивная риторика",
}

var responsePrefixes = []string{
	"Сообщение отклонено:",
	"Проверка не пройдена:",
	"Валидация сообщения завершилась отказом:",
	"Передача сообщения заблокирована:",
}

var responseReasons = []string{
	"обнаружены признаки %s.",
	"зафиксированы категории: %s.",
	"текст содержит %s.",
	"в содержимом выявлены элементы типа %s.",
}

var responseActions = []string{
	"Скорректируйте формулировку и повторите отправку.",
	"Удалите проблемные фрагменты и отправьте сообщение снова.",
	"Исправьте тон сообщения перед повторной проверкой.",
	"Переформулируйте текст без конфликтной лексики.",
}

func containsProfanity(text string) bool {
	return len(detectProfanityCategories(text)) > 0
}

func detectProfanityCategories(text string) []string {
	normalized := strings.ToLower(text)
	categories := make([]string, 0, len(profanityRules))

	for _, rule := range profanityRules {
		for _, stem := range rule.stems {
			if strings.Contains(normalized, stem) {
				categories = append(categories, rule.category)
				break
			}
		}
	}

	return categories
}

func buildProfanityComment(text string, categories []string) string {
	labels := make([]string, 0, len(categories))
	for _, category := range categories {
		if label, ok := categoryLabels[category]; ok {
			labels = append(labels, label)
		}
	}

	seed := stableTextSeed(text)
	prefix := responsePrefixes[seed%uint64(len(responsePrefixes))]
	reason := responseReasons[(seed/7)%uint64(len(responseReasons))]
	action := responseActions[(seed/13)%uint64(len(responseActions))]

	return fmt.Sprintf(
		"%s %s %s",
		prefix,
		fmt.Sprintf(reason, strings.Join(labels, ", ")),
		action,
	)
}

func stableTextSeed(text string) uint64 {
	sum := sha1.Sum([]byte(text))
	return binary.BigEndian.Uint64(sum[:8])
}
