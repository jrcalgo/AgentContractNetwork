package updater

import "fmt"

// CanaryProgress decides the next ring percentage.
func CanaryProgress(rings []int, current int, soakOK bool) (next int, done bool, err error) {
	if len(rings) == 0 {
		return 100, true, nil
	}
	if !soakOK {
		return current, false, fmt.Errorf("soak not healthy")
	}
	for i, r := range rings {
		if current < r {
			return r, i == len(rings)-1, nil
		}
	}
	return rings[len(rings)-1], true, nil
}
