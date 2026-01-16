package checkers

// DefaultParams returns default module parameters.
// Called when initializing a new genesis state.
func DefaultParams() Params {
	return Params{
		// Set default values here.
	}
}

// Validate does the sanity check on the params.
// Called by validation of GenesisState.
func (p Params) Validate() error {
	// Sanity check goes here.
	return nil
}
