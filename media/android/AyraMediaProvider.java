package io.arandu.ayra.media;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;

import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;
import java.util.List;

/**
 * AyraMediaProvider lends one file of the application's cache to another
 * application, by a content address the system grants for that one request:
 * the camera application writes the photo into "capture", a viewer reads a
 * document from "open". It is not exported, and nothing outside those two
 * directories, nor a write to "open", is ever answered. It is what the
 * support library's FileProvider does, written here because the packager
 * links no support library.
 */
public final class AyraMediaProvider extends ContentProvider {
	static Uri uriOf(Context context, String dir, String name) {
		return new Uri.Builder().scheme("content").authority(context.getPackageName() + ".ayra.media")
				.appendPath(dir).appendPath(name).build();
	}

	@Override public boolean onCreate() {
		return true;
	}

	private File fileOf(Uri uri) throws FileNotFoundException {
		List<String> parts = uri.getPathSegments();
		if (parts.size() != 2) {
			throw new FileNotFoundException(uri.toString());
		}
		String dir = parts.get(0);
		if (!"capture".equals(dir) && !"open".equals(dir)) {
			throw new FileNotFoundException(uri.toString());
		}
		File base = AyraMedia.dir(getContext(), dir);
		File file = new File(base, parts.get(1));
		try {
			if (!file.getCanonicalFile().getParentFile().equals(base.getCanonicalFile())) {
				throw new FileNotFoundException(uri.toString());
			}
		} catch (IOException e) {
			throw new FileNotFoundException(uri.toString());
		}
		return file;
	}

	@Override public ParcelFileDescriptor openFile(Uri uri, String mode) throws FileNotFoundException {
		File file = fileOf(uri);
		boolean writes = mode.indexOf('w') >= 0 || mode.indexOf('a') >= 0 || mode.indexOf('t') >= 0;
		if (writes && !"capture".equals(uri.getPathSegments().get(0))) {
			throw new SecurityException("read only");
		}
		return ParcelFileDescriptor.open(file, ParcelFileDescriptor.parseMode(mode));
	}

	@Override public Cursor query(Uri uri, String[] projection, String selection, String[] selectionArgs, String sortOrder) {
		File file;
		try {
			file = fileOf(uri);
		} catch (FileNotFoundException e) {
			return null;
		}
		if (projection == null) {
			projection = new String[] {OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE};
		}
		int n = 0;
		String[] cols = new String[projection.length];
		Object[] values = new Object[projection.length];
		for (String col : projection) {
			if (OpenableColumns.DISPLAY_NAME.equals(col)) {
				cols[n] = col;
				values[n++] = file.getName();
			} else if (OpenableColumns.SIZE.equals(col)) {
				cols[n] = col;
				values[n++] = file.length();
			}
		}
		String[] c = new String[n];
		Object[] v = new Object[n];
		System.arraycopy(cols, 0, c, 0, n);
		System.arraycopy(values, 0, v, 0, n);
		MatrixCursor cursor = new MatrixCursor(c, 1);
		cursor.addRow(v);
		return cursor;
	}

	@Override public String getType(Uri uri) {
		String name = uri.getLastPathSegment();
		return name == null ? "application/octet-stream" : AyraMedia.typeOf(name);
	}

	@Override public Uri insert(Uri uri, ContentValues values) {
		return null;
	}

	@Override public int delete(Uri uri, String selection, String[] selectionArgs) {
		return 0;
	}

	@Override public int update(Uri uri, ContentValues values, String selection, String[] selectionArgs) {
		return 0;
	}
}
