package io.arandu.ayra.location;

import android.Manifest;
import android.app.Activity;
import android.content.Context;
import android.content.pm.PackageManager;
import android.location.Location;
import android.location.LocationListener;
import android.location.LocationManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Looper;

import io.arandu.ayra.Ayra;

/**
 * The Java half of package location: LocationManager's GPS and network
 * providers, updates delivered on the main looper, the best position kept
 * here for Go to read, and the two location permissions asked together
 * through the application's activity. No Google Play services.
 */
public final class AyraLocation implements Ayra.PermissionListener {
	private static final int REQUEST_CODE = 0x4c4f;
	// The states, in the order of location.State.
	private static final int OFF = 0, ASKING = 1, DENIED = 2, DISABLED = 3, ON = 4;
	// How often a provider is asked for a position while the updates run.
	private static final long INTERVAL_MS = 1000;
	// A position this much newer replaces the kept one whatever its accuracy.
	private static final long STALE_MS = 30000;

	private static final AyraLocation self = new AyraLocation();
	private static boolean listening, asking, denied, running;
	private static LocationManager manager;
	private static Location best;

	private static final LocationListener listener = new LocationListener() {
		@Override public void onLocationChanged(Location l) {
			offer(l);
		}
		// The three below are abstract before API 29, so they are written out.
		@Override public void onProviderEnabled(String provider) {}
		@Override public void onProviderDisabled(String provider) {}
		@Override public void onStatusChanged(String provider, int status, Bundle extras) {}
	};

	private AyraLocation() {}

	private static boolean has(Context context, String permission) {
		return Build.VERSION.SDK_INT < 23 || context.checkSelfPermission(permission) == PackageManager.PERMISSION_GRANTED;
	}

	private static boolean granted(Context context) {
		return has(context, Manifest.permission.ACCESS_FINE_LOCATION) || has(context, Manifest.permission.ACCESS_COARSE_LOCATION);
	}

	public static synchronized String start(Context context) {
		if (!granted(context)) {
			final Activity activity = Ayra.currentActivity();
			if (activity == null) {
				return "permission_denied";
			}
			if (denied && !activity.shouldShowRequestPermissionRationale(Manifest.permission.ACCESS_FINE_LOCATION)
					&& !activity.shouldShowRequestPermissionRationale(Manifest.permission.ACCESS_COARSE_LOCATION)) {
				// Refused for good: the system no longer shows its question.
				return "permission_denied";
			}
			if (!listening) {
				Ayra.addPermissionListener(self);
				listening = true;
			}
			if (!asking) {
				asking = true;
				activity.runOnUiThread(new Runnable() {
					@Override public void run() {
						activity.requestPermissions(new String[] {
							Manifest.permission.ACCESS_FINE_LOCATION,
							Manifest.permission.ACCESS_COARSE_LOCATION,
						}, REQUEST_CODE);
					}
				});
			}
			return "asking";
		}
		LocationManager lm = (LocationManager) context.getSystemService(Context.LOCATION_SERVICE);
		if (lm == null) {
			return "unavailable";
		}
		manager = lm;
		boolean fine = has(context, Manifest.permission.ACCESS_FINE_LOCATION);
		String[] providers = fine
				? new String[] {LocationManager.GPS_PROVIDER, LocationManager.NETWORK_PROVIDER}
				: new String[] {LocationManager.NETWORK_PROVIDER};
		try {
			// The position the system already knew, so a reading made in the
			// first seconds has a place too.
			for (String p : new String[] {LocationManager.GPS_PROVIDER, LocationManager.NETWORK_PROVIDER, LocationManager.PASSIVE_PROVIDER}) {
				if (!fine && LocationManager.GPS_PROVIDER.equals(p)) {
					continue;
				}
				try {
					Location l = lm.getLastKnownLocation(p);
					if (l != null) {
						offer(l);
					}
				} catch (IllegalArgumentException e) {
					// A provider this device does not have.
				}
			}
			if (!running) {
				int asked = 0;
				for (String p : providers) {
					try {
						lm.requestLocationUpdates(p, INTERVAL_MS, 0f, listener, Looper.getMainLooper());
						asked++;
					} catch (IllegalArgumentException e) {
						// A provider this device does not have.
					}
				}
				if (asked == 0) {
					return "unavailable";
				}
				running = true;
			}
		} catch (SecurityException e) {
			return "permission_denied";
		}
		// Updates asked while the location is switched off begin by themselves
		// when the person switches it on.
		return enabled(lm) ? "" : "disabled";
	}

	public static synchronized void stop() {
		if (manager != null && running) {
			manager.removeUpdates(listener);
		}
		running = false;
	}

	public static synchronized int state(Context context) {
		if (asking) {
			return ASKING;
		}
		if (!granted(context)) {
			return denied ? DENIED : OFF;
		}
		if (!running) {
			return OFF;
		}
		return manager != null && !enabled(manager) ? DISABLED : ON;
	}

	/** last is the kept position as "latitude;longitude;accuracy;unix ms", or empty. */
	public static synchronized String last() {
		Location l = best;
		if (l == null) {
			return "";
		}
		float accuracy = l.hasAccuracy() ? l.getAccuracy() : 0f;
		return Double.toString(l.getLatitude()) + ";" + Double.toString(l.getLongitude()) + ";"
				+ Float.toString(accuracy) + ";" + Long.toString(l.getTime());
	}

	private static boolean enabled(LocationManager lm) {
		if (Build.VERSION.SDK_INT >= 28) {
			return lm.isLocationEnabled();
		}
		return lm.isProviderEnabled(LocationManager.GPS_PROVIDER) || lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER);
	}

	private static synchronized void offer(Location l) {
		if (better(l, best)) {
			best = l;
		}
	}

	/** better says l should replace the kept position: newer by far, or as new and more precise. */
	private static boolean better(Location l, Location kept) {
		if (kept == null) {
			return true;
		}
		long newer = l.getTime() - kept.getTime();
		if (newer > STALE_MS) {
			return true;
		}
		if (newer < -STALE_MS) {
			return false;
		}
		float a = l.hasAccuracy() ? l.getAccuracy() : Float.MAX_VALUE;
		float b = kept.hasAccuracy() ? kept.getAccuracy() : Float.MAX_VALUE;
		if (a < b) {
			return true;
		}
		// A newer position a little less precise still follows the device.
		return newer > 0 && a <= b * 1.5f + 5f;
	}

	@Override public void onPermissionResult(int requestCode, String[] permissions, int[] grantResults) {
		if (requestCode != REQUEST_CODE) {
			return;
		}
		synchronized (AyraLocation.class) {
			asking = false;
			if (grantResults.length == 0) {
				// The question was dropped, not answered (another one was on
				// screen): it is asked again at the next Start.
				return;
			}
			boolean any = false;
			for (int g : grantResults) {
				any |= g == PackageManager.PERMISSION_GRANTED;
			}
			denied = !any;
		}
	}
}
