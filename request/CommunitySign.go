package request

import (
	"github.com/pkg/errors"
)

func CommunitySign(webToken string) error {
	apiUrl := `https://gf2-bbs-api.sunborngame.com/community/task/common_sign_in`

	_, err := CommunityPost(apiUrl, nil, webToken)
	if err != nil {
		return errors.WithStack(err)
	}

	return nil
}
