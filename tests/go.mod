// k1's test suite, deliberately its own module. This is permanent, not a workaround:
// it is what lets k1's own go.mod stay at zero requirements, so importing k1 adds
// nothing to anyone's module graph. It also decouples the two Go floors, which both
// read 1.26 today - `be` needs it, and k1 now promises it. That convergence is a
// coincidence, not a constraint: the split is what keeps raising one floor from
// silently raising the other.
module github.com/amberpixels/k1/tests

go 1.26.0

require (
	github.com/amberpixels/k1 v0.3.0
	github.com/expectto/be v1.0.0-rc.10
)

require (
	github.com/IGLOU-EU/go-wildcard v1.0.3 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/onsi/gomega v1.43.0 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/net v0.57.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

// The k1 version in the require block above is a placeholder. This replace resolves
// the module from disk, so it is never fetched and no such tag has to exist - which is
// why go.sum carries no k1 entry. Bump it after tagging if you like, never before.
replace github.com/amberpixels/k1 => ../
