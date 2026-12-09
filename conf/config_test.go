package conf

import (
	"fmt"
	"testing"

	"template-go/utils"
)

func TestInitConfig(t *testing.T) {
	Init()
	fmt.Println(utils.ToJson(config))
}
