package roles

// RequiredRoles returns role names whose required_for matches any of the scopes.
func RequiredRoles(bundles map[string]*Bundle, scopes []string) []string {
	var out []string
	for name, b := range bundles {
		if b.MatchesRequired(scopes) {
			out = append(out, name)
		}
	}
	return out
}
