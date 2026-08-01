package example_storage

type ExampleStorage struct {
	rootPath string
}

func NewExampleStorage(
	rootPath string,
) *ExampleStorage {
	return &ExampleStorage{
		rootPath: rootPath,
	}
}
