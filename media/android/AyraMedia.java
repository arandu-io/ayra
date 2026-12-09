package io.arandu.ayra.media;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ContentResolver;
import android.content.Context;
import android.content.Intent;
import android.database.Cursor;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Matrix;
import android.graphics.Paint;
import android.graphics.RectF;
import android.media.ExifInterface;
import android.net.Uri;
import android.os.Build;
import android.provider.OpenableColumns;
import android.webkit.MimeTypeMap;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;

import io.arandu.ayra.Ayra;

/**
 * The Java half of package media: it starts AyraMediaActivity for a picker,
 * hands the file chosen back to Go, writes a file the viewer opens, and holds
 * what the pickers share -- reading a content address, making a picture ready
 * to send, the directories under the application's cache.
 */
public final class AyraMedia {
	private AyraMedia() {}

	/** The kinds of picker, as media.go numbers them. */
	static final int GALLERY = 0, CAMERA = 1, DOCUMENT = 2;

	/** onPicked is media's answer to a picker: the file, or a code saying why there is none. */
	static native void onPicked(int id, byte[] data, String name, String type, String code, String detail);

	/** deliver answers Go once; a failure to reach it (the library unloaded) is dropped. */
	static void deliver(int id, byte[] data, String name, String type, String code, String detail) {
		try {
			onPicked(id, data, name == null ? "" : name, type == null ? "" : type, code == null ? "" : code, detail == null ? "" : detail);
		} catch (UnsatisfiedLinkError e) {
			// The process is going away.
		}
	}

	/**
	 * pick opens a picker through the transparent activity, which is what can
	 * receive the picker's result. Types are separated by new lines.
	 */
	public static String pick(Context context, int id, int kind, String types, int maxSide, int quality, long maxBytes) {
		Activity activity = Ayra.currentActivity();
		Intent intent = new Intent(context, AyraMediaActivity.class);
		intent.putExtra(AyraMediaActivity.EXTRA_ID, id);
		intent.putExtra(AyraMediaActivity.EXTRA_KIND, kind);
		intent.putExtra(AyraMediaActivity.EXTRA_TYPES, types);
		intent.putExtra(AyraMediaActivity.EXTRA_SIDE, maxSide);
		intent.putExtra(AyraMediaActivity.EXTRA_QUALITY, quality);
		intent.putExtra(AyraMediaActivity.EXTRA_MAX, maxBytes);
		try {
			if (activity != null) {
				activity.startActivity(intent);
				activity.overridePendingTransition(0, 0);
			} else {
				intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
				context.startActivity(intent);
			}
			return "";
		} catch (RuntimeException e) {
			return "no_app";
		}
	}

	/**
	 * open writes the file under the cache's "open" directory and asks the
	 * system for the application that views its type, lent this one file only.
	 */
	public static String open(Context context, byte[] data, String name, String type) {
		File dir = dir(context, "open");
		// A file opened before may still be read by its viewer; one of more
		// than a day is not, and goes.
		File[] old = dir.listFiles();
		if (old != null) {
			long stale = System.currentTimeMillis() - 24L * 3600 * 1000;
			for (File f : old) {
				if (f.lastModified() < stale) {
					f.delete();
				}
			}
		}
		File file = new File(dir, name);
		try {
			write(file, data);
		} catch (IOException e) {
			return "unwritable";
		}
		if (type == null || type.isEmpty()) {
			type = typeOf(name);
		}
		Uri uri = AyraMediaProvider.uriOf(context, "open", name);
		Intent intent = new Intent(Intent.ACTION_VIEW);
		intent.setDataAndType(uri, type);
		intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
		Activity activity = Ayra.currentActivity();
		try {
			if (activity != null) {
				activity.startActivity(intent);
			} else {
				intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
				context.startActivity(intent);
			}
			return "";
		} catch (ActivityNotFoundException e) {
			return "no_app";
		} catch (SecurityException e) {
			return "no_app";
		}
	}

	/** dir is a directory of this package under the application's cache, made when missing. */
	static File dir(Context context, String name) {
		File d = new File(new File(context.getCacheDir(), "ayra-media"), name);
		if (!d.isDirectory()) {
			d.mkdirs();
		}
		return d;
	}

	static void write(File file, byte[] data) throws IOException {
		FileOutputStream out = new FileOutputStream(file);
		try {
			out.write(data);
		} finally {
			out.close();
		}
	}

	/** typeOf is a file's media type by its extension, or a generic one. */
	static String typeOf(String name) {
		int dot = name.lastIndexOf('.');
		if (dot >= 0) {
			String t = MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substring(dot + 1).toLowerCase());
			if (t != null) {
				return t;
			}
		}
		return "application/octet-stream";
	}

	/** TooLarge is a document over the size the application takes. */
	static final class TooLarge extends IOException {
		TooLarge() {
			super("too large");
		}
	}

	/**
	 * Described is what the provider of a content address says of it: its
	 * name and its size, -1 when it does not say.
	 */
	static final class Described {
		String name = "";
		long size = -1;
	}

	static Described describe(ContentResolver resolver, Uri uri) {
		Described d = new Described();
		Cursor c = null;
		try {
			c = resolver.query(uri, new String[] {OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE}, null, null, null);
			if (c != null && c.moveToFirst()) {
				int n = c.getColumnIndex(OpenableColumns.DISPLAY_NAME);
				int s = c.getColumnIndex(OpenableColumns.SIZE);
				if (n >= 0 && !c.isNull(n)) {
					d.name = c.getString(n);
				}
				if (s >= 0 && !c.isNull(s)) {
					d.size = c.getLong(s);
				}
			}
		} catch (RuntimeException e) {
			// A provider that cannot answer leaves the name and size unknown.
		} finally {
			if (c != null) {
				c.close();
			}
		}
		if (d.name == null || d.name.isEmpty()) {
			String last = uri.getLastPathSegment();
			d.name = last == null ? "" : last;
		}
		return d;
	}

	/** readAll reads a content address whole, refusing more than max bytes when max is positive. */
	static byte[] readAll(ContentResolver resolver, Uri uri, long max) throws IOException {
		InputStream in = resolver.openInputStream(uri);
		if (in == null) {
			throw new IOException("no stream");
		}
		try {
			ByteArrayOutputStream out = new ByteArrayOutputStream();
			byte[] buf = new byte[64 * 1024];
			long total = 0;
			for (int n; (n = in.read(buf)) > 0; ) {
				total += n;
				if (max > 0 && total > max) {
					throw new TooLarge();
				}
				out.write(buf, 0, n);
			}
			return out.toByteArray();
		} finally {
			in.close();
		}
	}

	/**
	 * fitJpeg reads a picture, turns it upright by its EXIF orientation,
	 * scales it so its longer side is at most maxSide, lays it on white (a
	 * transparent PNG would turn black in a JPEG) and answers it as a JPEG of
	 * the quality asked. The decoder subsamples by a power of two first, so a
	 * photo of fifty megapixels never stands whole in memory.
	 */
	static byte[] fitJpeg(ContentResolver resolver, Uri uri, int maxSide, int quality) throws IOException {
		BitmapFactory.Options bounds = new BitmapFactory.Options();
		bounds.inJustDecodeBounds = true;
		InputStream in = resolver.openInputStream(uri);
		if (in == null) {
			throw new IOException("no stream");
		}
		try {
			BitmapFactory.decodeStream(in, null, bounds);
		} finally {
			in.close();
		}
		if (bounds.outWidth <= 0 || bounds.outHeight <= 0) {
			throw new IOException("not a picture");
		}
		int sample = 1;
		while (Math.max(bounds.outWidth, bounds.outHeight) / (sample * 2) >= maxSide) {
			sample *= 2;
		}
		BitmapFactory.Options opts = new BitmapFactory.Options();
		opts.inSampleSize = sample;
		Bitmap source;
		in = resolver.openInputStream(uri);
		if (in == null) {
			throw new IOException("no stream");
		}
		try {
			source = BitmapFactory.decodeStream(in, null, opts);
		} finally {
			in.close();
		}
		if (source == null) {
			throw new IOException("not a picture");
		}
		int orientation = ExifInterface.ORIENTATION_NORMAL;
		if (Build.VERSION.SDK_INT >= 24) {
			in = resolver.openInputStream(uri);
			if (in != null) {
				try {
					orientation = new ExifInterface(in).getAttributeInt(ExifInterface.TAG_ORIENTATION, ExifInterface.ORIENTATION_NORMAL);
				} catch (IOException e) {
					// A picture without EXIF stands as it was decoded.
				} finally {
					in.close();
				}
			}
		}
		float scale = Math.min(1f, (float) maxSide / Math.max(source.getWidth(), source.getHeight()));
		Matrix m = new Matrix();
		m.postScale(scale, scale);
		switch (orientation) {
		case ExifInterface.ORIENTATION_FLIP_HORIZONTAL:
			m.postScale(-1, 1);
			break;
		case ExifInterface.ORIENTATION_ROTATE_180:
			m.postRotate(180);
			break;
		case ExifInterface.ORIENTATION_FLIP_VERTICAL:
			m.postScale(1, -1);
			break;
		case ExifInterface.ORIENTATION_TRANSPOSE:
			m.postRotate(90);
			m.postScale(-1, 1);
			break;
		case ExifInterface.ORIENTATION_ROTATE_90:
			m.postRotate(90);
			break;
		case ExifInterface.ORIENTATION_TRANSVERSE:
			m.postRotate(270);
			m.postScale(-1, 1);
			break;
		case ExifInterface.ORIENTATION_ROTATE_270:
			m.postRotate(270);
			break;
		default:
			break;
		}
		RectF box = new RectF(0, 0, source.getWidth(), source.getHeight());
		m.mapRect(box);
		m.postTranslate(-box.left, -box.top);
		int w = Math.max(1, Math.round(box.width())), h = Math.max(1, Math.round(box.height()));
		Bitmap out = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888);
		Canvas canvas = new Canvas(out);
		canvas.drawColor(Color.WHITE);
		canvas.drawBitmap(source, m, new Paint(Paint.FILTER_BITMAP_FLAG));
		source.recycle();
		ByteArrayOutputStream jpeg = new ByteArrayOutputStream();
		out.compress(Bitmap.CompressFormat.JPEG, quality, jpeg);
		out.recycle();
		return jpeg.toByteArray();
	}
}
