package cron

import (
	"testing"

	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadArticleDetails_fetchesContentOfChangedArticles(t *testing.T) {
	setupTest()
	defer teardownTest()

	seedWhoAmIBoard(t)
	_, _, err := loadGeneralArticlesCorePtt("10_WhoAmI", "", types.NowNanoTS())
	require.NoError(t, err)
	before, err := schema.GetArticleDetailSummary("10_WhoAmI", "1VrooM21")
	require.NoError(t, err)
	require.Empty(t, before.ContentMD5)

	err = LoadArticleDetails()

	require.NoError(t, err)
	got, err := schema.GetArticleDetailSummary("10_WhoAmI", "1VrooM21")
	require.NoError(t, err)
	assert.NotEmpty(t, got.ContentMD5)
}
