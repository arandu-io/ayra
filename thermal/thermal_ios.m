//go:build ios

@import Foundation;

// ayra_thermal_state is the process's NSProcessInfoThermalState.
int ayra_thermal_state(void) {
	return (int)[NSProcessInfo processInfo].thermalState;
}
