package cli

import "errors"

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	var ee *ExitError
	if errors.As(err, &ee) {
		return ee.Code == exitNoData
	}
	return false
}

func mapFetchErr(err error) error {
	if err == nil {
		return nil
	}
	return codeError(exitError, err)
}
