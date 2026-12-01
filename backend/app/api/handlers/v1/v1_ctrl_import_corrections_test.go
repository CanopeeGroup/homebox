package v1

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestParseCSVModelCorrections(t *testing.T) {
	id := uuid.New()
	got, err := parseCSVModelCorrections(`{"54":"","55":"` + id.String() + `"}`)
	require.NoError(t, err)
	require.Equal(t, map[int]uuid.UUID{55: id}, got)

	_, err = parseCSVModelCorrections(`{"54":"CAGA 5"}`)
	require.ErrorContains(t, err, "ligne 54")
}
