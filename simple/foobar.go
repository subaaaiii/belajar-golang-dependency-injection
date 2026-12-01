package simple

type BarFooService struct {
	*BarService
	*FooService
}

func NewBarFooService(bar *BarService, foo *FooService) *BarFooService {
	return &BarFooService{BarService: bar, FooService: foo}
}
