package cli

import "git.buetow.org/goprecords/internal/goprecords"

func runTests() error {
	return goprecords.RunIntegrationTests("./fixtures")
}
