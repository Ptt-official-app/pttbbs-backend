package cron

import (
	"testing"

	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadManArticleDetails_fetchesContentOfChangedArticles(t *testing.T) {
	setupTest()
	defer teardownTest()

	seedWhoAmIBoard(t)
	require.NoError(t, LoadManArticles())
	before, err := schema.GetManArticleDetailSummary("10_WhoAmI", "M.1608386280.A.BC9")
	require.NoError(t, err)
	require.NotNil(t, before)
	require.Empty(t, before.ContentMD5)

	err = LoadManArticleDetails()

	require.NoError(t, err)
	got, err := schema.GetManArticleDetailSummary("10_WhoAmI", "M.1608386280.A.BC9")
	require.NoError(t, err)
	assert.NotEmpty(t, got.ContentMD5)
}
