package io.arandu.ayra.recorder;

import android.Manifest;
import android.app.Activity;
import android.content.Context;
import android.content.pm.PackageManager;
import android.media.MediaRecorder;
import android.os.Build;
import android.os.SystemClock;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;

import io.arandu.ayra.Ayra;

/**
 * The Java half of package recorder: one MediaRecorder writing AAC in an
 * MPEG-4 file under the application's cache, the microphone permission asked
 * through the application's activity, and the loudness read from the
 * recorder's peak since the last read.
 */
public final class AyraRecorder implements Ayra.PermissionListener {
	private static final int REQUEST_CODE = 0x4152;
	private static final int IDLE = 0, RECORDING = 1, FINISHED = 2;

	private static final AyraRecorder self = new AyraRecorder();
	private static boolean listening, asking, denied;

	private static MediaRecorder recorder;
	private static File file;
	private static int state = IDLE;
	private static long startedAt, lastMs;
	private static String lastCode = "";

	private AyraRecorder() {}

	public static synchronized String start(Context context, long maxMs) {
		if (state != IDLE) {
			return "busy";
		}
		if (Build.VERSION.SDK_INT >= 23 && context.checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
			final Activity activity = Ayra.currentActivity();
			if (activity == null) {
				return "permission_denied";
			}
			if (denied && !activity.shouldShowRequestPermissionRationale(Manifest.permission.RECORD_AUDIO)) {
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
						activity.requestPermissions(new String[] {Manifest.permission.RECORD_AUDIO}, REQUEST_CODE);
					}
				});
			}
			return "asking";
		}
		File dir = new File(context.getCacheDir(), "ayra-recorder");
		if (!dir.isDirectory()) {
			dir.mkdirs();
		}
		File[] old = dir.listFiles();
		if (old != null) {
			for (File f : old) {
				f.delete();
			}
		}
		file = new File(dir, "voz-" + System.currentTimeMillis() + ".m4a");
		MediaRecorder r = Build.VERSION.SDK_INT >= 31 ? new MediaRecorder(context) : new MediaRecorder();
		try {
			r.setAudioSource(MediaRecorder.AudioSource.MIC);
			r.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4);
			r.setAudioEncoder(MediaRecorder.AudioEncoder.AAC);
			r.setAudioChannels(1);
			r.setAudioSamplingRate(44100);
			r.setAudioEncodingBitRate(64000);
			r.setMaxDuration((int) Math.min(maxMs, Integer.MAX_VALUE));
			r.setOutputFile(file.getAbsolutePath());
			r.setOnInfoListener(new MediaRecorder.OnInfoListener() {
				@Override public void onInfo(MediaRecorder mr, int what, int extra) {
					if (what == MediaRecorder.MEDIA_RECORDER_INFO_MAX_DURATION_REACHED) {
						reachedMax(mr);
					}
				}
			});
			r.prepare();
			r.start();
		} catch (IOException e) {
			r.release();
			file.delete();
			return "unavailable";
		} catch (RuntimeException e) {
			// The microphone is taken: a call, another application recording.
			r.release();
			file.delete();
			return "busy";
		}
		recorder = r;
		startedAt = SystemClock.elapsedRealtime();
		state = RECORDING;
		return "";
	}

	/** reachedMax keeps the recording that ran to its longest; stop hands it over. */
	private static synchronized void reachedMax(MediaRecorder mr) {
		if (mr != recorder || state != RECORDING) {
			return;
		}
		lastMs = SystemClock.elapsedRealtime() - startedAt;
		try {
			recorder.stop();
		} catch (RuntimeException e) {
			// The recorder stopped itself already at its limit.
		}
		recorder.release();
		recorder = null;
		state = FINISHED;
	}

	/**
	 * stop ends the recording and answers its bytes, or null with lastCode
	 * saying why; lastDuration is how long it ran.
	 */
	public static synchronized byte[] stop() {
		lastCode = "";
		if (state == IDLE) {
			lastCode = "not_recording";
			return null;
		}
		if (state == RECORDING) {
			lastMs = SystemClock.elapsedRealtime() - startedAt;
			try {
				recorder.stop();
			} catch (RuntimeException e) {
				// Stopped before the encoder wrote anything: a tap.
				lastCode = "too_short";
			}
			recorder.release();
			recorder = null;
		}
		state = IDLE;
		byte[] data = null;
		if (lastCode.isEmpty()) {
			try {
				data = readAll(file);
			} catch (IOException e) {
				lastCode = "unreadable";
			}
		}
		file.delete();
		file = null;
		return data;
	}

	public static synchronized String lastCode() {
		return lastCode;
	}

	public static synchronized long lastDuration() {
		return lastMs;
	}

	public static synchronized void cancel() {
		if (recorder != null) {
			try {
				recorder.stop();
			} catch (RuntimeException e) {
				// Nothing was recorded; it goes all the same.
			}
			recorder.release();
			recorder = null;
		}
		if (file != null) {
			file.delete();
			file = null;
		}
		state = IDLE;
	}

	public static synchronized int state() {
		return state;
	}

	public static synchronized long elapsed() {
		switch (state) {
		case RECORDING:
			return SystemClock.elapsedRealtime() - startedAt;
		case FINISHED:
			return lastMs;
		default:
			return 0;
		}
	}

	/** level is the loudest moment since the last call, in thousandths of a decibel below full scale. */
	public static synchronized long level() {
		if (recorder == null) {
			return -160000;
		}
		int amp;
		try {
			amp = recorder.getMaxAmplitude();
		} catch (RuntimeException e) {
			return -160000;
		}
		if (amp <= 0) {
			return -160000;
		}
		return Math.round(20 * Math.log10(amp / 32767.0) * 1000);
	}

	@Override public void onPermissionResult(int requestCode, String[] permissions, int[] grantResults) {
		if (requestCode != REQUEST_CODE) {
			return;
		}
		synchronized (AyraRecorder.class) {
			asking = false;
			denied = !(grantResults.length > 0 && grantResults[0] == PackageManager.PERMISSION_GRANTED);
		}
	}

	private static byte[] readAll(File f) throws IOException {
		FileInputStream in = new FileInputStream(f);
		try {
			ByteArrayOutputStream out = new ByteArrayOutputStream((int) Math.max(f.length(), 1024));
			byte[] buf = new byte[64 * 1024];
			for (int n; (n = in.read(buf)) > 0; ) {
				out.write(buf, 0, n);
			}
			return out.toByteArray();
		} finally {
			in.close();
		}
	}
}
