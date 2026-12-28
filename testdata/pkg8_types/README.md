# pkg1

Package pkg1 is a testing package.

## Types

### type [ExampleType](/pkg.go#L5)

```go
type ExampleType struct { ... }
```

ExampleType is a type

### Assignment

ExampleExampleType tests using the type ExampleType

```go

example := new(ExampleType)
example.val = 1

```

### type [ExampleType2](/pkg.go#L20)

```go
type ExampleType2 struct { ... }
```

ExampleType2 is a type with an array

### type [ExampleTypeInt](/pkg.go#L26)

```go
type ExampleTypeInt struct { ... }
```

ExampleTypeInt is a one-liner type

## Examples

### ExampleType.ExampleMethod

ExampleMethod is a method on ExampleType.

```go

var example ExampleType
example.ExampleMethod()

```

### ExampleType.ExampleMethod (Pointer)

ExampleMethod is a method on ExampleType.

```go

example := new(ExampleType)
example.ExampleMethod()

```
