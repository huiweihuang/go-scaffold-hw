package oss

import (
	"fmt"

	cloudStorage "github.com/huiweihuang/cloud-storage-sdk-go-hw/v3"
)

type StorageOSS struct {
	client *cloudStorage.Client
	config Config
}

func NewStorageOSS(config Config) (*StorageOSS, error) {
	var err error
	s := &StorageOSS{
		config: config,
	}
	if s.client, err = cloudStorage.NewStorageClient(s.config.AccessKeyID, s.config.AccessKeySecret); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *StorageOSS) Upload(fileName string, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("data is empty")
	}

	putObjectRequest := cloudStorage.PutObjectRequest{}
	putObjectRequest.SetBucket(s.config.BucketName)
	putObjectRequest.SetObject(fileName)
	putObjectRequest.SetResource(data)
	return s.client.PutObject(putObjectRequest)
}

func (s *StorageOSS) UploadFile(fileName string, f string) error {
	putObjectRequest := cloudStorage.PutObjectRequest{}
	putObjectRequest.SetBucket(s.config.BucketName)
	putObjectRequest.SetObject(fileName)
	putObjectRequest.SetResource(f)
	return s.client.PutObject(putObjectRequest)
}

func (s *StorageOSS) GetURL(fileName string) string {
	return fmt.Sprintf("https://%s/%s/%s", s.config.CdnHost, s.config.BucketName, fileName)
}
