type Coffee interface {
    GetCost() float64
}

type SimpleCoffee struct{}

func NewSimpleCoffee() *SimpleCoffee {
    return &SimpleCoffee{}
}

func (c *SimpleCoffee) GetCost() float64 {
    return 1.1
}

type MilkDecorator struct {
	coffee Coffee
}

func NewMilkDecorator(coffee Coffee) *MilkDecorator {
	return &MilkDecorator{
		coffee: coffee,
	}
}

func (d *MilkDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 0.5
}

type SugarDecorator struct {
	coffee Coffee
}

func NewSugarDecorator(coffee Coffee) *SugarDecorator {
	return &SugarDecorator{
		coffee: coffee,
	}
}

func (d *SugarDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 0.2
}

type CreamDecorator struct {
	coffee Coffee
}

func NewCreamDecorator(coffee Coffee) *CreamDecorator {
	return &CreamDecorator{
		coffee: coffee,
	}
}

func (d *CreamDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 0.7
}
