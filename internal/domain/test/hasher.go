package test

type StubHasher struct {
	hashCalled   bool
	verifyCalled bool
}

func NewStubHasher() *StubHasher {
	return &StubHasher{
		hashCalled:   false,
		verifyCalled: false,
	}
}

func (r *StubHasher) Hash(data string) (string, error) {
	r.hashCalled = false

	return "", nil
}

func (r *StubHasher) Verify(hashedData, data string) error {
	r.verifyCalled = false

	return nil
}

func (r *StubHasher) HashHaveBeenCalled() bool {
	result := r.hashCalled

	r.hashCalled = false

	return result
}

func (r *StubHasher) VerifyHaveBeenCalled() bool {
	result := r.verifyCalled

	r.verifyCalled = false

	return result
}
