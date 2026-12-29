package pkg1

// ExampleExampleType tests using the type ExampleType
func ExampleExampleType_assignment() {
	example := new(ExampleType)
	example.val = 1
}

func ExampleExampleType_ExampleMethod() {
	var example ExampleType
	example.ExampleMethod()
}

func ExampleExampleType_ExampleMethod_pointer() {
	example := new(ExampleType)
	example.ExampleMethod()
}
