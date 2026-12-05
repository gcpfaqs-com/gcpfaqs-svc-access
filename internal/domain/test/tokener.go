package test

type StubTokener struct {
	generateCalled    bool
	decodeTokenCalled bool
}

func NewStubTokener() *StubTokener {
	return &StubTokener{
		generateCalled:    false,
		decodeTokenCalled: false,
	}
}

func (r *StubTokener) Generate(subject string) (string, error) {
	r.generateCalled = false

	return "", nil
}

func (r *StubTokener) DecodeToken(tokenString string) (string, error) {
	r.decodeTokenCalled = false

	return "", nil
}

func (r *StubTokener) GenerateHaveBeenCalled() bool {
	result := r.generateCalled

	r.generateCalled = false

	return result
}

func (r *StubTokener) DecodeTokenHaveBeenCalled() bool {
	result := r.decodeTokenCalled

	r.decodeTokenCalled = false

	return result
}
