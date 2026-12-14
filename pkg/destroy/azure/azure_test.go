package azure

import (
	"fmt"
	"testing"

	"github.com/microsoftgraph/msgraph-sdk-go/models/odataerrors"
	"github.com/stretchr/testify/assert"
)

func TestExtractODataError(t *testing.T) {
	code := "InvalidAuthenticationToken"
	message := "Access token has expired"
	mainError := odataerrors.NewMainError()
	mainError.SetCode(&code)
	mainError.SetMessage(&message)
	odataError := odataerrors.NewODataError()
	odataError.SetErrorEscaped(mainError)

	err := fmt.Errorf("graph request failed: %w", odataError)
	assert.EqualError(t, extractODataError(err), code+": "+message)
}
