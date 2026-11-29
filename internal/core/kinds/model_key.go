package kinds

type CatalogKey struct {
	Provider  Provider
	ModelName string
	ModelType ModelType
}

type DiffractLLMModel struct {
	Provider Provider
	Name     string
	Created  int64
}

func (c CatalogKey) SlashKey() string {
	return string(c.Provider) + "/" + c.ModelName
}

func (c CatalogKey) RouteKey() CatalogKey {
	c.ModelType = ModelTypeUnknown
	return c
}

func (c CatalogKey) CustomPricingKey() CatalogKey {
	c.Provider = ""
	return c
}
