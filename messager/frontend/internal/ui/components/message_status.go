package components

import (
	"fmt"
	"image/color"

	"messager/frontend/internal/domain"
)

var (
	ColorCheckerPassed = color.NRGBA{R: 245, G: 158, B: 11, A: 255}
	ColorDeliveryRead  = color.NRGBA{R: 22, G: 163, B: 74, A: 255}
	ColorNeutral       = color.NRGBA{R: 120, G: 120, B: 120, A: 255}
	ColorFailed        = color.NRGBA{R: 220, G: 38, B: 38, A: 255}
)

func CheckerVisual(status domain.CheckerStatus) (string, color.Color) {
	switch status {
	case domain.CheckerPassed:
		return "✓✓", ColorCheckerPassed
	case domain.CheckerFailed:
		return "✕", ColorFailed
	default:
		return "…", ColorNeutral
	}
}

func DeliveryVisual(status domain.DeliveryStatus) (string, color.Color) {
	switch status {
	case domain.DeliveryRead:
		return "✓✓", ColorDeliveryRead
	case domain.DeliveryDelivered:
		return "✓✓", ColorNeutral
	case domain.DeliverySent:
		return "✓", ColorNeutral
	default:
		return "…", ColorNeutral
	}
}

func StatusLegend(message domain.Message) string {
	checker := string(message.CheckerStatus)
	if checker == "" {
		checker = string(domain.CheckerPending)
	}
	delivery := string(message.DeliveryStatus)
	if delivery == "" {
		delivery = string(domain.DeliveryPending)
	}
	if message.ErrorText != "" {
		return fmt.Sprintf("checker: %s • delivery: %s • %s", checker, delivery, message.ErrorText)
	}
	return fmt.Sprintf("checker: %s • delivery: %s", checker, delivery)
}
