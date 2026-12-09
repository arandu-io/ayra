package io.arandu.ayra.media;

import android.content.Context;
import android.media.AudioAttributes;
import android.media.MediaPlayer;
import android.os.Build;

import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;

/**
 * The player of package media: one MediaPlayer, playing a file written to the
 * cache's "play" directory from the bytes Go handed over. At its end it goes
 * back to the start and stops, as a voice message does.
 */
public final class AyraMediaPlayer {
	private AyraMediaPlayer() {}

	private static final Object lock = new Object();
	private static MediaPlayer player;

	public static String load(Context context, byte[] data, String name) {
		synchronized (lock) {
			releaseLocked();
			File dir = AyraMedia.dir(context, "play");
			File[] old = dir.listFiles();
			if (old != null) {
				for (File f : old) {
					f.delete();
				}
			}
			File file = new File(dir, name);
			try {
				AyraMedia.write(file, data);
				MediaPlayer p = new MediaPlayer();
				if (Build.VERSION.SDK_INT >= 21) {
					p.setAudioAttributes(new AudioAttributes.Builder()
							.setUsage(AudioAttributes.USAGE_MEDIA)
							.setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
							.build());
				}
				FileInputStream in = new FileInputStream(file);
				try {
					p.setDataSource(in.getFD());
				} finally {
					in.close();
				}
				p.setOnCompletionListener(new MediaPlayer.OnCompletionListener() {
					@Override public void onCompletion(MediaPlayer mp) {
						synchronized (lock) {
							if (mp == player) {
								mp.seekTo(0);
							}
						}
					}
				});
				p.prepare();
				player = p;
				return "";
			} catch (IOException e) {
				return "unplayable";
			} catch (RuntimeException e) {
				return "unplayable";
			}
		}
	}

	public static String start() {
		synchronized (lock) {
			if (player == null) {
				return "not_loaded";
			}
			try {
				player.start();
				return "";
			} catch (IllegalStateException e) {
				return "unplayable";
			}
		}
	}

	public static void pause() {
		synchronized (lock) {
			if (player != null && player.isPlaying()) {
				player.pause();
			}
		}
	}

	public static void seek(long ms) {
		synchronized (lock) {
			if (player != null) {
				int to = (int) Math.min(ms, Math.max(player.getDuration(), 0));
				player.seekTo(to);
			}
		}
	}

	public static void release() {
		synchronized (lock) {
			releaseLocked();
		}
	}

	private static void releaseLocked() {
		if (player != null) {
			try {
				player.release();
			} catch (RuntimeException e) {
				// Released already.
			}
			player = null;
		}
	}

	public static boolean playing() {
		synchronized (lock) {
			try {
				return player != null && player.isPlaying();
			} catch (IllegalStateException e) {
				return false;
			}
		}
	}

	public static long position() {
		synchronized (lock) {
			try {
				return player == null ? 0 : player.getCurrentPosition();
			} catch (IllegalStateException e) {
				return 0;
			}
		}
	}

	public static long duration() {
		synchronized (lock) {
			try {
				return player == null ? 0 : Math.max(player.getDuration(), 0);
			} catch (IllegalStateException e) {
				return 0;
			}
		}
	}
}
