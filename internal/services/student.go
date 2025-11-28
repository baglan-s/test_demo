package services

import (
	"context"
	"fmt"

	"gitlab.com/baglan-s/test-demo/internal/config"
	"gitlab.com/baglan-s/test-demo/internal/utils"
)

type StudentService struct {
	Config *config.Config
}

func NewStudentService(config *config.Config) *StudentService {
	return &StudentService{Config: config}
}

func (s *StudentService) GetReport(ctx context.Context, id int) ([]byte, error) {
	nodeClient := NewNodeClient(s.Config.NodeApiHost, s.Config.NodeApiToken)
	nodeStudent, err := nodeClient.GetStudent(ctx, id)
	if err != nil {
		return nil, err
	}

	pdfGenerator := utils.NewGenerator()
	pdfBytes, err := pdfGenerator.GenerateStudentReport(nodeStudent)
	if err != nil {
		return nil, fmt.Errorf("failed to generate pdf: %v", err)
	}

	return pdfBytes, nil
}
