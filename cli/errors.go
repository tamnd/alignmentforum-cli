package cli

import (
	"errors"

	"github.com/tamnd/alignmentforum-cli/alignmentforum"
)

func isNotFound(err error) bool {
	return errors.Is(err, alignmentforum.ErrNotFound)
}
