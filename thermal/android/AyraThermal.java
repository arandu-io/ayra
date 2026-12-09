package io.arandu.ayra.thermal;

import android.content.Context;
import android.os.Build;
import android.os.PowerManager;

/**
 * The Java half of package thermal: PowerManager's thermal status, from
 * Android 10. An older Android answers -1, which Go reads as unknown.
 */
public final class AyraThermal {
	private AyraThermal() {}

	public static int status(Context context) {
		if (Build.VERSION.SDK_INT < 29) {
			return -1;
		}
		PowerManager power = (PowerManager) context.getSystemService(Context.POWER_SERVICE);
		if (power == null) {
			return -1;
		}
		return power.getCurrentThermalStatus();
	}
}
