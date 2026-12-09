package io.arandu.ayra.appsettings;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.provider.Settings;

import io.arandu.ayra.Ayra;

/**
 * The Java half of package appsettings: the application details page of the
 * system's settings, opened from the current activity when there is one, so
 * that Back returns to the application.
 */
public final class AyraAppSettings {
	private AyraAppSettings() {}

	public static boolean open(Context context) {
		Intent intent = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
				Uri.fromParts("package", context.getPackageName(), null));
		Activity activity = Ayra.currentActivity();
		try {
			if (activity != null) {
				activity.startActivity(intent);
			} else {
				intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
				context.startActivity(intent);
			}
			return true;
		} catch (ActivityNotFoundException e) {
			return false;
		}
	}
}
