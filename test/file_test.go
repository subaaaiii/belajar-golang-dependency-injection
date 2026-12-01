package test

import (
	"belajar-golang-restfull-api/simple"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConnection(t *testing.T) {
	connection, cleanUp := simple.InitializeConnection("Database")
	assert.NotNil(t, connection)

	cleanUp()
}
