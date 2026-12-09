package file

import (
	"context"
	"testing"

	"template-go/conf"
	"template-go/library/minio"
)

func TestFile(t *testing.T) {
	conf.Init()

	err := minio.Init()
	if err != nil {
		t.Error(err)
		return
	}

	err = minio.DeleteImage(context.Background(), "/moment/1/568993986325266432.png")
	if err != nil {
		t.Error(err)
		return
	}
}
