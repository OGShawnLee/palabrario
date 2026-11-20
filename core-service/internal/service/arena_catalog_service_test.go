package service_test

import (
	"strings"
	"testing"

	"palabrario/core-service/internal/service"
)

func TestFormatFallbackWordToDefinition_NoFlagsOrRegionCodes(t *testing.T) {
	prompt, explanation := service.FormatFallbackWordToDefinition(
		"Guagua",
		"Cuba",
		"sustantivo femenino",
		"Ómnibus de servicio urbano o interurbano.",
	)

	if !strings.Contains(prompt, "«Guagua»") || !strings.Contains(prompt, "(Cuba)") {
		t.Fatalf("expected prompt to contain lemma and full region name, got %q", prompt)
	}
	if !strings.Contains(explanation, "En Cuba, «Guagua» (sustantivo femenino) significa: Ómnibus de servicio urbano o interurbano.") {
		t.Fatalf("unexpected explanation format: %q", explanation)
	}

	for _, forbidden := range []string{"🇨🇺", "🇲🇽", "🇨🇱", "🇨🇴", "(CU)", "(MX)", "(CL)", "(CO)"} {
		if strings.Contains(prompt, forbidden) || strings.Contains(explanation, forbidden) {
			t.Fatalf("generated fallback text must not contain %q; prompt=%q explanation=%q", forbidden, prompt, explanation)
		}
	}
}
