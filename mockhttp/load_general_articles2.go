package mockhttp

import (
	"github.com/Ptt-official-app/go-pttbbs/api"
	"github.com/Ptt-official-app/go-pttbbs/bbs"
	"github.com/Ptt-official-app/go-pttbbs/types"
	"github.com/sirupsen/logrus"
)

func LoadGeneralArticles2(params *api.LoadGeneralArticlesParams) (ret *api.LoadGeneralArticlesResult) {
	logrus.Infof("mockhttp.LoadGeneralArticles2: params: %v", params)
	if params.StartIdx == "" {
		return LoadGeneralArticles(params)
	}

	var articleSummary *bbs.ArticleSummary
	nextIdx := "1234560000@19bUG021"

	switch params.StartIdx {
	case "1607937174@1VrooM21":
		articleSummary = &bbs.ArticleSummary{
			BBoardID:   bbs.BBoardID("10_WhoAmI"),
			ArticleID:  bbs.ArticleID("1VrooM21"),
			IsDeleted:  false,
			Filename:   "M.1607937174.A.081",
			CreateTime: types.Time4(1607937174),
			MTime:      types.Time4(1607937100),
			Recommend:  3,
			Owner:      bbs.UUserID("SYSOP"),
			Class:      []byte{0xb0, 0xdd, 0xc3, 0x44},
			FullTitle:  []byte{0x5b, 0xb0, 0xdd, 0xc3, 0x44, 0x5d, 0xa6, 0x41, 0xa8, 0xd3, 0xa9, 0x4f, 0xa1, 0x48, 0xa1, 0xe3}, //[問題]再來呢？～
			Money:      12,
			Filemode:   0,
			Read:       false,
			Idx:        "1607937174@1VrooM21",
			RealTitle:  []byte{0xa6, 0x41, 0xa8, 0xd3, 0xa9, 0x4f, 0xa1, 0x48, 0xa1, 0xe3},
		}
	case "1608386280@1VtWRel9":
		articleSummary = &bbs.ArticleSummary{
			BBoardID:   bbs.BBoardID("10_WhoAmI"),
			ArticleID:  bbs.ArticleID("1VtWRel9"),
			IsDeleted:  false,
			Filename:   "M.1608386280.A.BC9",
			CreateTime: types.Time4(1608386280),
			MTime:      types.Time4(1608386280),
			Recommend:  8,
			Owner:      bbs.UUserID("SYSOP"),
			Class:      []byte{0xb0, 0xdd, 0xc3, 0x44},
			FullTitle:  []byte{0x5b, 0xb0, 0xdd, 0xc3, 0x44, 0x5d, 0xb5, 0x4d, 0xab, 0xe1, 0xa9, 0x4f, 0xa1, 0x48, 0xa1, 0xe3}, //[問題]然後呢？～
			Money:      3,
			Filemode:   0,
			Read:       false,
			Idx:        "1608386280@1VtWRel9",
			RealTitle:  []byte{0xb5, 0x4d, 0xab, 0xe1, 0xa9, 0x4f, 0xa1, 0x48, 0xa1, 0xe3},
		}
	case "1607202240@1Vo_N0CD":
		articleSummary = &bbs.ArticleSummary{
			BBoardID:   bbs.BBoardID("10_WhoAmI"),
			ArticleID:  bbs.ArticleID("1Vo_N0CD"),
			IsDeleted:  false,
			Filename:   "M.1607202240.A.30D",
			CreateTime: types.Time4(1608386280),
			MTime:      types.Time4(1608386280),
			Recommend:  8,
			Owner:      bbs.UUserID("SYSOP"),
			Class:      []byte{0xb0, 0xdd, 0xc3, 0x44},
			FullTitle:  []byte{0x5b, 0xb0, 0xdd, 0xc3, 0x44, 0x5d, 0xb5, 0x4d, 0xab, 0xe1, 0xa9, 0x4f, 0xa1, 0x48, 0xa1, 0xe3}, //[問題]然後呢？～
			Money:      3,
			Filemode:   0,
			Read:       false,
			Idx:        "11607202240@1Vo_N0CD",
			RealTitle:  []byte{0xb5, 0x4d, 0xab, 0xe1, 0xa9, 0x4f, 0xa1, 0x48, 0xa1, 0xe3},
		}
	case "1234560000@19bUG021":
		// the oldest article: the last page, so callers following NextIdx terminate.
		articleSummary = &bbs.ArticleSummary{
			BBoardID:   bbs.BBoardID("10_WhoAmI"),
			ArticleID:  bbs.ArticleID("19bUG021"),
			IsDeleted:  false,
			Filename:   "M.1234560000.A.081",
			CreateTime: types.Time4(1234560000),
			MTime:      types.Time4(1234560000),
			Recommend:  13,
			Owner:      bbs.UUserID("SYSOP"),
			Class:      []byte{0xb0, 0xdd, 0xc3, 0x44},
			FullTitle:  []byte{0x5b, 0xb0, 0xdd, 0xc3, 0x44, 0x5d, 0xb3, 0x6f, 0xac, 0x4f, 0x20, 0x53, 0x59, 0x53, 0x4f, 0x50}, //[問題]這是 SYSOP
			Money:      0,
			Filemode:   0,
			Read:       false,
			Idx:        "1234560000@19bUG021",
			RealTitle:  []byte{0xb3, 0x6f, 0xac, 0x4f, 0x20, 0x53, 0x59, 0x53, 0x4f, 0x50},
		}
		nextIdx = ""
	}
	ret = &api.LoadGeneralArticlesResult{
		Articles: []*bbs.ArticleSummary{
			articleSummary,
		},
		IsNewest:       true,
		NextIdx:        nextIdx,
		NextCreateTime: 1234560000,
	}

	return ret
}
