package services

type HealthService struct {
}

func NewHealthService() *HealthService {
	return &HealthService{}
}

// Метод для проверки здоровья сервера
func (s *HealthService) Check() bool {
	return true
}
