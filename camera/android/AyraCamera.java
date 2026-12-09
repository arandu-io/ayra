package io.arandu.ayra.camera;

import android.Manifest;
import android.app.Activity;
import android.app.Application;
import android.content.Context;
import android.content.pm.PackageManager;
import android.graphics.ImageFormat;
import android.hardware.camera2.CameraAccessException;
import android.hardware.camera2.CameraCaptureSession;
import android.hardware.camera2.CameraCharacteristics;
import android.hardware.camera2.CameraDevice;
import android.hardware.camera2.CameraManager;
import android.hardware.camera2.CaptureRequest;
import android.hardware.camera2.params.StreamConfigurationMap;
import android.media.Image;
import android.media.ImageReader;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.util.Size;
import android.view.Display;
import android.view.Surface;

import io.arandu.ayra.Ayra;

import java.nio.ByteBuffer;
import java.util.Collections;

/**
 * AyraCamera is the Java half of the live camera: Camera2 delivering
 * YUV_420_888 pictures through an ImageReader, handed to Go by pointer.
 *
 * The planes of an Image are direct buffers owned by the camera, so Go reads
 * them in place while the native call runs and the picture is closed when it
 * returns: nothing is copied between the camera and the application. Only the
 * newest picture is taken from the reader, and a Go handler that is busy
 * answers at once, which is how pictures are dropped and never queued.
 *
 * The permission is asked once per start: a refusal is reported, and is not
 * asked again until the application starts the camera again. The camera is
 * released when the activity pauses -- the permission dialog included -- and
 * opened again when it resumes.
 */
public final class AyraCamera implements Ayra.PermissionListener, Application.ActivityLifecycleCallbacks {
	/** The states Go is told about, in the order of camera.State. */
	static final int IDLE = 0, NEEDS_PERMISSION = 1, OPENING = 2, RUNNING = 3, PAUSED = 4, FAILED = 5;
	/** The lenses, in the order of camera.Facing. */
	static final int BACK = 0, FRONT = 1;

	private static final int REQUEST_CODE = 0x4143;
	private static final AyraCamera instance = new AyraCamera();
	private static final Handler main = new Handler(Looper.getMainLooper());

	private final Object lock = new Object();
	private Context app;
	private int wantWidth = 1280, wantHeight = 720, facing = BACK;
	private boolean wanted, listening, asking, denied, torch;

	private HandlerThread thread;
	private Handler handler;
	private CameraDevice camera;
	private CameraCaptureSession session;
	private CaptureRequest.Builder request;
	private ImageReader reader;
	private int sensorOrientation;
	private int openFacing = BACK;
	private boolean hasTorch;
	private boolean opening;

	private AyraCamera() {}

	/** start asks for the camera at about width by height, on the lens facing. */
	public static void start(Context context, int width, int height, int facing) {
		instance.begin(context.getApplicationContext(), width, height, facing);
	}

	/** stop releases the camera and forgets that it was wanted. */
	public static void stop() {
		instance.end();
	}

	/** facing changes the lens: "" when asked, or the reason it was not. */
	public static String facing(int facing) {
		return instance.changeFacing(facing);
	}

	/** torch lights or turns off the torch: "" when done, or the reason it was not. */
	public static String torch(boolean on) {
		return instance.changeTorch(on);
	}

	private void begin(Context context, int width, int height, int lens) {
		boolean reopen;
		synchronized (lock) {
			app = context;
			reopen = wanted && (width != wantWidth || height != wantHeight || lens != facing);
			wantWidth = width;
			wantHeight = height;
			facing = lens;
			wanted = true;
			denied = false;
			if (!listening) {
				listening = true;
				Ayra.addPermissionListener(this);
				((Application) context).registerActivityLifecycleCallbacks(this);
			}
		}
		if (reopen) {
			close();
		}
		openWhenAllowed();
	}

	private void end() {
		synchronized (lock) {
			wanted = false;
			torch = false;
		}
		close();
		report(IDLE, "", "");
	}

	private String changeFacing(int lens) {
		synchronized (lock) {
			if (!wanted) {
				return "not_running";
			}
			if (lens == facing) {
				return "";
			}
			facing = lens;
			torch = false;
		}
		close();
		openWhenAllowed();
		return "";
	}

	private String changeTorch(boolean on) {
		CameraCaptureSession s;
		CaptureRequest.Builder b;
		synchronized (lock) {
			if (!wanted) {
				return "not_running";
			}
			if (camera != null && !hasTorch) {
				return "no_torch";
			}
			torch = on;
			s = session;
			b = request;
		}
		if (s == null || b == null) {
			return ""; // applied when the session starts
		}
		try {
			b.set(CaptureRequest.FLASH_MODE, on ? CaptureRequest.FLASH_MODE_TORCH : CaptureRequest.FLASH_MODE_OFF);
			s.setRepeatingRequest(b.build(), null, handler);
		} catch (CameraAccessException | IllegalStateException e) {
			return String.valueOf(e.getMessage());
		}
		return "";
	}

	// ---- permission ------------------------------------------------------

	private void openWhenAllowed() {
		synchronized (lock) {
			if (!wanted || camera != null || opening) {
				return;
			}
			if (app.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
				open();
				return;
			}
			if (denied) {
				return;
			}
		}
		report(NEEDS_PERMISSION, "", "");
		final Activity activity = Ayra.currentActivity();
		synchronized (lock) {
			if (activity == null || asking || Build.VERSION.SDK_INT < 23) {
				return; // asked again when an activity resumes
			}
			asking = true;
		}
		main.post(new Runnable() {
			@Override public void run() {
				activity.requestPermissions(new String[] {Manifest.permission.CAMERA}, REQUEST_CODE);
			}
		});
	}

	@Override public void onPermissionResult(int requestCode, String[] permissions, int[] grantResults) {
		if (requestCode != REQUEST_CODE) {
			return;
		}
		boolean granted = grantResults.length > 0 && grantResults[0] == PackageManager.PERMISSION_GRANTED;
		synchronized (lock) {
			asking = false;
			denied = !granted;
		}
		if (granted) {
			openWhenAllowed();
		} else {
			report(FAILED, "permission_denied", "");
		}
	}

	// ---- lifecycle -------------------------------------------------------

	@Override public void onActivityResumed(Activity activity) {
		boolean want;
		synchronized (lock) {
			want = wanted;
		}
		if (want) {
			openWhenAllowed();
		}
	}

	@Override public void onActivityPaused(Activity activity) {
		boolean open;
		synchronized (lock) {
			open = wanted && (camera != null || opening);
		}
		if (open) {
			close();
			report(PAUSED, "", "");
		}
	}

	@Override public void onActivityCreated(Activity activity, Bundle state) {}
	@Override public void onActivityStarted(Activity activity) {}
	@Override public void onActivityStopped(Activity activity) {}
	@Override public void onActivitySaveInstanceState(Activity activity, Bundle state) {}
	@Override public void onActivityDestroyed(Activity activity) {}

	// ---- camera ----------------------------------------------------------

	/** open runs with lock held. */
	private void open() {
		opening = true;
		if (thread == null) {
			thread = new HandlerThread("ayra-camera");
			thread.start();
			handler = new Handler(thread.getLooper());
		}
		final int lens = facing;
		try {
			CameraManager manager = (CameraManager) app.getSystemService(Context.CAMERA_SERVICE);
			String id = pickCamera(manager, lens);
			if (id == null) {
				opening = false;
				reportLater(FAILED, "no_camera", "");
				return;
			}
			CameraCharacteristics chars = manager.getCameraCharacteristics(id);
			Integer orientation = chars.get(CameraCharacteristics.SENSOR_ORIENTATION);
			sensorOrientation = orientation == null ? 90 : orientation;
			Boolean flash = chars.get(CameraCharacteristics.FLASH_INFO_AVAILABLE);
			hasTorch = flash != null && flash;
			openFacing = lens;
			StreamConfigurationMap map = chars.get(CameraCharacteristics.SCALER_STREAM_CONFIGURATION_MAP);
			Size size = pick(map == null ? null : map.getOutputSizes(ImageFormat.YUV_420_888));

			reader = ImageReader.newInstance(size.getWidth(), size.getHeight(), ImageFormat.YUV_420_888, 3);
			reader.setOnImageAvailableListener(new ImageReader.OnImageAvailableListener() {
				@Override public void onImageAvailable(ImageReader r) {
					deliver(r);
				}
			}, handler);
			reportLater(OPENING, "", "");

			manager.openCamera(id, new CameraDevice.StateCallback() {
				@Override public void onOpened(CameraDevice device) {
					configure(device);
				}
				@Override public void onDisconnected(CameraDevice device) {
					device.close();
					forget(device);
					report(FAILED, "disconnected", "the camera was disconnected");
				}
				@Override public void onError(CameraDevice device, int error) {
					device.close();
					forget(device);
					report(FAILED, "error", "camera error " + error);
				}
			}, handler);
		} catch (SecurityException e) {
			opening = false;
			reportLater(FAILED, "permission_denied", "");
		} catch (CameraAccessException | IllegalArgumentException e) {
			opening = false;
			reportLater(FAILED, "error", "the camera could not be opened: " + e.getMessage());
		}
	}

	/** pickCamera answers the first camera facing the way asked, or null. */
	private static String pickCamera(CameraManager manager, int lens) throws CameraAccessException {
		int want = lens == FRONT ? CameraCharacteristics.LENS_FACING_FRONT : CameraCharacteristics.LENS_FACING_BACK;
		for (String candidate : manager.getCameraIdList()) {
			Integer f = manager.getCameraCharacteristics(candidate).get(CameraCharacteristics.LENS_FACING);
			if (f != null && f == want) {
				return candidate;
			}
		}
		return null;
	}

	/** forget drops a device that went away, if it is still the one held. */
	private void forget(CameraDevice device) {
		synchronized (lock) {
			if (camera == device || camera == null) {
				camera = null;
				session = null;
				request = null;
				opening = false;
			}
		}
	}

	/** pick chooses the YUV size closest to the one wanted, preferring the same shape. */
	private Size pick(Size[] sizes) {
		if (sizes == null || sizes.length == 0) {
			return new Size(wantWidth, wantHeight);
		}
		Size best = sizes[0];
		double bestScore = Double.MAX_VALUE;
		double wantAspect = (double) wantWidth / wantHeight;
		for (Size s : sizes) {
			double aspect = (double) s.getWidth() / s.getHeight();
			double score = Math.abs(Math.log((double) s.getWidth() * s.getHeight() / ((double) wantWidth * wantHeight)))
				+ 4 * Math.abs(aspect - wantAspect);
			if (score < bestScore) {
				bestScore = score;
				best = s;
			}
		}
		return best;
	}

	private void configure(final CameraDevice device) {
		ImageReader current;
		synchronized (lock) {
			if (!wanted || reader == null) {
				device.close();
				opening = false;
				return;
			}
			camera = device;
			current = reader;
		}
		try {
			device.createCaptureSession(Collections.singletonList(current.getSurface()), new CameraCaptureSession.StateCallback() {
				@Override public void onConfigured(CameraCaptureSession s) {
					try {
						CaptureRequest.Builder b = device.createCaptureRequest(CameraDevice.TEMPLATE_PREVIEW);
						boolean light;
						synchronized (lock) {
							if (camera != device || reader == null) {
								s.close();
								return;
							}
							session = s;
							request = b;
							b.addTarget(reader.getSurface());
							light = torch && hasTorch;
						}
						b.set(CaptureRequest.CONTROL_AF_MODE, CaptureRequest.CONTROL_AF_MODE_CONTINUOUS_PICTURE);
						b.set(CaptureRequest.CONTROL_AE_MODE, CaptureRequest.CONTROL_AE_MODE_ON);
						if (light) {
							b.set(CaptureRequest.FLASH_MODE, CaptureRequest.FLASH_MODE_TORCH);
						}
						s.setRepeatingRequest(b.build(), null, handler);
						synchronized (lock) {
							opening = false;
						}
						report(RUNNING, "", "");
					} catch (CameraAccessException | IllegalStateException e) {
						synchronized (lock) {
							opening = false;
						}
						report(FAILED, "error", "the camera could not start: " + e.getMessage());
					}
				}
				@Override public void onConfigureFailed(CameraCaptureSession s) {
					synchronized (lock) {
						opening = false;
					}
					report(FAILED, "error", "the camera refused the configuration");
				}
			}, handler);
		} catch (CameraAccessException | IllegalStateException e) {
			synchronized (lock) {
				opening = false;
			}
			report(FAILED, "error", "the camera could not be configured: " + e.getMessage());
		}
	}

	private void close() {
		CameraCaptureSession s;
		CameraDevice d;
		ImageReader r;
		synchronized (lock) {
			s = session;
			d = camera;
			r = reader;
			session = null;
			request = null;
			camera = null;
			reader = null;
			opening = false;
		}
		try {
			if (s != null) {
				s.close();
			}
			if (d != null) {
				d.close();
			}
			if (r != null) {
				r.close();
			}
		} catch (RuntimeException e) {
			// Closing a camera that already went away is not a reason to fail.
		}
	}

	/** deliver hands the newest picture to Go, and closes it when Go returns. */
	private void deliver(ImageReader r) {
		Image image = null;
		try {
			image = r.acquireLatestImage();
			if (image == null) {
				return;
			}
			Image.Plane[] planes = image.getPlanes();
			if (planes.length < 3) {
				return;
			}
			int lens;
			synchronized (lock) {
				lens = openFacing;
			}
			onFrame(planes[0].getBuffer(), planes[1].getBuffer(), planes[2].getBuffer(),
				planes[0].getRowStride(), planes[1].getRowStride(), planes[1].getPixelStride(),
				image.getWidth(), image.getHeight(), rotation(lens), lens, image.getTimestamp());
		} catch (IllegalStateException e) {
			// The reader was closed under the callback: the picture is gone.
		} finally {
			if (image != null) {
				image.close();
			}
		}
	}

	/** rotation is how many degrees clockwise the sensor's picture turns to stand upright on screen. */
	private int rotation(int lens) {
		int display = 0;
		Activity activity = Ayra.currentActivity();
		if (activity != null) {
			Display d = Build.VERSION.SDK_INT >= 30 ? activity.getDisplay() : activity.getWindowManager().getDefaultDisplay();
			if (d != null) {
				switch (d.getRotation()) {
					case Surface.ROTATION_90: display = 90; break;
					case Surface.ROTATION_180: display = 180; break;
					case Surface.ROTATION_270: display = 270; break;
					default: display = 0;
				}
			}
		}
		if (lens == FRONT) {
			return (sensorOrientation + display) % 360;
		}
		return (sensorOrientation - display + 360) % 360;
	}

	/** reportLater reports from the camera's thread, for a caller holding the lock. */
	private void reportLater(final int state, final String code, final String detail) {
		Handler h = handler;
		if (h == null) {
			report(state, code, detail);
			return;
		}
		h.post(new Runnable() {
			@Override public void run() {
				report(state, code, detail);
			}
		});
	}

	private void report(int state, String code, String detail) {
		int lens, width = 0, height = 0;
		boolean light;
		synchronized (lock) {
			lens = camera != null || opening ? openFacing : facing;
			light = hasTorch;
			if (state == RUNNING && reader != null) {
				width = reader.getWidth();
				height = reader.getHeight();
			}
		}
		onStatus(state, lens, width, height, light, code, detail);
	}

	/** onFrame is implemented in Go (camera/export_android.go). */
	private static native void onFrame(ByteBuffer y, ByteBuffer u, ByteBuffer v,
		int yRowStride, int uvRowStride, int uvPixelStride, int width, int height, int rotation, int facing, long timestampNanos);

	/** onStatus is implemented in Go (camera/export_android.go). */
	private static native void onStatus(int state, int facing, int width, int height, boolean torch, String code, String detail);
}
