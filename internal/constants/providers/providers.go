package providers

const (
	// Custom is the VPN provider name for custom
	// VPN configurations.
	Custom    = "custom"
	Protonvpn = "protonvpn"
)

// All returns all the providers except the custom provider.
func All() []string {
	return []string{
		Protonvpn,
	}
}

func AllWithCustom() []string {
	allProviders := All()
	allProvidersWithCustom := make([]string, len(allProviders)+1)
	copy(allProvidersWithCustom, allProviders)
	allProvidersWithCustom[len(allProvidersWithCustom)-1] = Custom
	return allProvidersWithCustom
}
