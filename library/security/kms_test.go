package security

import (
	"fmt"
	"os"
	"testing"
)

func TestInit(t *testing.T) {
	fmt.Println(Init())
}

func TestGetMasterKey(t *testing.T) {
	fmt.Println(GetMasterKey())
}

func TestGetEnv(t *testing.T) {
	fmt.Println(os.Getenv(EnvMasterKey))
}

func TestSetEnv(t *testing.T) {
	fmt.Println(os.Setenv(EnvMasterKey, "OYITmq0b/MqsVnZ5epEOkQoxz0lTxt/h0rtpei+ad4g="))
}
