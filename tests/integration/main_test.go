package integration

import (
	"os"
	"testing"
	"time"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
)

func TestMain(m *testing.M) {
	common.SetServerErrorRetryWait(80 * time.Millisecond)
	os.Exit(m.Run())
}
