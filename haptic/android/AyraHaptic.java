package io.arandu.ayra.haptic;

import android.app.Activity;
import android.os.Build;
import android.view.HapticFeedbackConstants;
import android.view.View;

import io.arandu.ayra.Ayra;

/**
 * The Java half of package haptic: the window's view plays the platform's
 * pattern for the effect, on the main thread, under the person's touch
 * feedback setting. No permission is needed for it.
 */
public final class AyraHaptic {
	// The effects, in the order of haptic.Effect.
	private static final int TAP = 0;
	private static final int CONFIRM = 1;
	private static final int REJECT = 2;

	private AyraHaptic() {}

	public static void play(final int effect) {
		final Activity activity = Ayra.currentActivity();
		if (activity == null) {
			return;
		}
		activity.runOnUiThread(new Runnable() {
			@Override public void run() {
				if (activity.getWindow() == null) {
					return;
				}
				View view = activity.getWindow().getDecorView();
				view.performHapticFeedback(constant(effect));
			}
		});
	}

	private static int constant(int effect) {
		boolean api30 = Build.VERSION.SDK_INT >= 30;
		switch (effect) {
		case CONFIRM:
			return api30 ? HapticFeedbackConstants.CONFIRM : HapticFeedbackConstants.VIRTUAL_KEY;
		case REJECT:
			return api30 ? HapticFeedbackConstants.REJECT : HapticFeedbackConstants.LONG_PRESS;
		default:
			return HapticFeedbackConstants.VIRTUAL_KEY;
		}
	}
}
