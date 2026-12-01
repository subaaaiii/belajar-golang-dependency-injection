package test

import (
	"belajar-golang-restfull-api/simple"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimpleSuccess(t *testing.T) {
	simpleService, err := simple.InitializedService(false)
	assert.Nil(t, err)
	assert.NotNil(t, simpleService)
}
func TestSimpleError(t *testing.T) {
	simpleService, err := simple.InitializedService(true)
	assert.NotNil(t, err)
	assert.Nil(t, simpleService)
}
