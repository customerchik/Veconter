package preview

import (
	"log"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtract(t *testing.T) {
	preview, err := Extract("https://www.ixbt.com/news/2026/12/22/igrovym-studiiam-stoit-napriacsia-novaia-model-openai-po-tekstovomu-opisaniiu-sobrala-fotorealisticnuiu-ralliinuiu-scenu-s-fizikoi-i-zvukom.html")
	if err != nil {
		log.Fatal(err)
	}

	require.NotEqual(t, "", preview.Description)
	require.NotEqual(t, "", preview.Image)
}
