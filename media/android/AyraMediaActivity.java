package io.arandu.ayra.media;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ContentResolver;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.MediaStore;

import java.io.File;
import java.io.IOException;

/**
 * AyraMediaActivity opens one picker and receives its result. It exists
 * because the application's own activity is a single instance, and the
 * system cancels at once the result of anything a single instance starts:
 * this activity is a plain one, transparent and out of the recent list, that
 * starts the picker, waits for it, reads what came back off the main thread
 * (while the grant to read it lasts, which is as long as this activity), hands
 * it to Go and finishes.
 */
public final class AyraMediaActivity extends Activity {
	static final String EXTRA_ID = "io.arandu.ayra.media.id";
	static final String EXTRA_KIND = "io.arandu.ayra.media.kind";
	static final String EXTRA_TYPES = "io.arandu.ayra.media.types";
	static final String EXTRA_SIDE = "io.arandu.ayra.media.side";
	static final String EXTRA_QUALITY = "io.arandu.ayra.media.quality";
	static final String EXTRA_MAX = "io.arandu.ayra.media.max";

	private static final int PICK = 0x4d41;
	private static final int CAMERA_PERMISSION = 0x4d42;

	private int id, kind, side, quality;
	private long maxBytes;
	private String[] types;
	private Uri capture;
	private boolean launched, answered;

	@Override protected void onCreate(Bundle state) {
		super.onCreate(state);
		Intent in = getIntent();
		id = in.getIntExtra(EXTRA_ID, 0);
		kind = in.getIntExtra(EXTRA_KIND, AyraMedia.GALLERY);
		side = in.getIntExtra(EXTRA_SIDE, 1600);
		quality = in.getIntExtra(EXTRA_QUALITY, 80);
		maxBytes = in.getLongExtra(EXTRA_MAX, 0);
		String joined = in.getStringExtra(EXTRA_TYPES);
		types = joined == null || joined.isEmpty() ? new String[0] : joined.split("\n");
		if (state != null) {
			// The system made this activity again while the picker was open
			// (the process was kept, the activity was not): the picker's
			// answer comes to this one.
			launched = state.getBoolean("launched");
			capture = state.getParcelable("capture");
			if (launched) {
				return;
			}
		}
		begin();
	}

	@Override protected void onSaveInstanceState(Bundle out) {
		super.onSaveInstanceState(out);
		out.putBoolean("launched", launched);
		out.putParcelable("capture", capture);
	}

	@Override protected void onDestroy() {
		// A finish that never answered (the system took the activity away)
		// answers canceled, so the application's button works again.
		if (isFinishing() && !answered) {
			answered = true;
			AyraMedia.deliver(id, null, "", "", "canceled", "");
		}
		super.onDestroy();
	}

	private void begin() {
		if (kind == AyraMedia.CAMERA && cameraRefused()) {
			requestPermissions(new String[] {Manifest.permission.CAMERA}, CAMERA_PERMISSION);
			return;
		}
		launch();
	}

	/**
	 * cameraRefused says the application declares the camera and the person
	 * has not allowed it: the system then refuses to open the camera
	 * application for it, so the permission is asked first.
	 */
	private boolean cameraRefused() {
		if (Build.VERSION.SDK_INT < 23 || checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
			return false;
		}
		try {
			PackageInfo info = getPackageManager().getPackageInfo(getPackageName(), PackageManager.GET_PERMISSIONS);
			if (info.requestedPermissions != null) {
				for (String p : info.requestedPermissions) {
					if (Manifest.permission.CAMERA.equals(p)) {
						return true;
					}
				}
			}
		} catch (PackageManager.NameNotFoundException e) {
			// Not reachable for the application's own package.
		}
		return false;
	}

	@Override public void onRequestPermissionsResult(int requestCode, String[] permissions, int[] grantResults) {
		if (requestCode != CAMERA_PERMISSION) {
			return;
		}
		if (grantResults.length > 0 && grantResults[0] == PackageManager.PERMISSION_GRANTED) {
			launch();
		} else {
			answer(null, "", "", "permission_denied", "");
		}
	}

	private void launch() {
		Intent intent;
		switch (kind) {
		case AyraMedia.CAMERA:
			File file = new File(AyraMedia.dir(this, "capture"), "foto-" + System.currentTimeMillis() + ".jpg");
			capture = AyraMediaProvider.uriOf(this, "capture", file.getName());
			intent = new Intent(MediaStore.ACTION_IMAGE_CAPTURE);
			intent.putExtra(MediaStore.EXTRA_OUTPUT, capture);
			intent.setClipData(ClipData.newRawUri("", capture));
			intent.addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION | Intent.FLAG_GRANT_READ_URI_PERMISSION);
			break;
		case AyraMedia.DOCUMENT:
			intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
			intent.addCategory(Intent.CATEGORY_OPENABLE);
			if (types.length == 1) {
				intent.setType(types[0]);
			} else {
				intent.setType("*/*");
				if (types.length > 1) {
					intent.putExtra(Intent.EXTRA_MIME_TYPES, types);
				}
			}
			break;
		default:
			if (Build.VERSION.SDK_INT >= 33) {
				// The system's photo picker: no permission, only what the
				// person chooses.
				intent = new Intent("android.provider.action.PICK_IMAGES");
			} else {
				intent = new Intent(Intent.ACTION_GET_CONTENT);
				intent.addCategory(Intent.CATEGORY_OPENABLE);
			}
			intent.setType("image/*");
			break;
		}
		try {
			startActivityForResult(intent, PICK);
			launched = true;
		} catch (ActivityNotFoundException e) {
			answer(null, "", "", "no_app", "");
		} catch (SecurityException e) {
			answer(null, "", "", "permission_denied", e.getMessage());
		}
	}

	@Override protected void onActivityResult(int requestCode, int resultCode, Intent data) {
		if (requestCode != PICK) {
			return;
		}
		if (resultCode != RESULT_OK) {
			discardCapture();
			answer(null, "", "", "canceled", "");
			return;
		}
		Uri uri = null;
		if (kind == AyraMedia.CAMERA) {
			uri = capture;
		} else if (data != null) {
			uri = data.getData();
			if (uri == null && data.getClipData() != null && data.getClipData().getItemCount() > 0) {
				uri = data.getClipData().getItemAt(0).getUri();
			}
		}
		if (uri == null) {
			answer(null, "", "", "canceled", "");
			return;
		}
		final Uri chosen = uri;
		new Thread(new Runnable() {
			@Override public void run() {
				read(chosen);
			}
		}, "ayra-media").start();
	}

	/** read reads the file chosen, off the main thread, and answers. */
	private void read(Uri uri) {
		ContentResolver resolver = getContentResolver();
		try {
			if (kind == AyraMedia.DOCUMENT) {
				AyraMedia.Described d = AyraMedia.describe(resolver, uri);
				if (maxBytes > 0 && d.size > maxBytes) {
					answer(null, "", "", "too_large", "");
					return;
				}
				String type = resolver.getType(uri);
				if (type == null || type.isEmpty()) {
					type = AyraMedia.typeOf(d.name);
				}
				byte[] data = AyraMedia.readAll(resolver, uri, maxBytes);
				answer(data, d.name, type, data.length == 0 ? "empty" : "", "");
				return;
			}
			byte[] jpeg = AyraMedia.fitJpeg(resolver, uri, side, quality);
			answer(jpeg, "foto.jpg", "image/jpeg", "", "");
		} catch (AyraMedia.TooLarge e) {
			answer(null, "", "", "too_large", "");
		} catch (IOException e) {
			answer(null, "", "", "unreadable", e.getMessage());
		} catch (RuntimeException e) {
			answer(null, "", "", "unreadable", e.toString());
		} catch (OutOfMemoryError e) {
			answer(null, "", "", "unreadable", "out of memory");
		} finally {
			discardCapture();
		}
	}

	/** discardCapture deletes the photo file once read, or when none was taken. */
	private void discardCapture() {
		if (kind == AyraMedia.CAMERA && capture != null) {
			String name = capture.getLastPathSegment();
			if (name != null) {
				new File(AyraMedia.dir(this, "capture"), name).delete();
			}
		}
	}

	/** answer hands Go the result once and finishes, without an animation. */
	private void answer(final byte[] data, final String name, final String type, final String code, final String detail) {
		synchronized (this) {
			if (answered) {
				return;
			}
			answered = true;
		}
		AyraMedia.deliver(id, data, name, type, code, detail);
		runOnUiThread(new Runnable() {
			@Override public void run() {
				finish();
				overridePendingTransition(0, 0);
			}
		});
	}
}
