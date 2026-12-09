package io.arandu.ayra.camera;

import android.Manifest;
import android.app.Activity;
import android.app.Application;
import android.content.Context;
import android.content.pm.PackageManager;
import android.graphics.ImageFormat;
import android.graphics.Rect;
import android.hardware.camera2.CameraAccessException;
import android.hardware.camera2.CameraCaptureSession;
import android.hardware.camera2.CameraCharacteristics;
import android.hardware.camera2.CameraDevice;
import android.hardware.camera2.CameraManager;
import android.hardware.camera2.CameraMetadata;
import android.hardware.camera2.CaptureRequest;
import android.hardware.camera2.params.StreamConfigurationMap;
import android.media.Image;
import android.media.ImageReader;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.util.Range;
import android.util.Rational;
import android.util.Size;
import android.view.Display;
import android.view.Gravity;
import android.view.Surface;
import android.view.SurfaceHolder;
import android.view.SurfaceView;
import android.view.View;
import android.widget.FrameLayout;

import io.arandu.ayra.Ayra;
import io.arandu.ayra.AyraActivity;
import io.arandu.ayra.AyraView;

import java.nio.ByteBuffer;
import java.util.ArrayList;
import java.util.List;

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
 * released when the activity stops -- the application hidden -- and opened
 * again when it starts. A pause alone keeps it: a window of another
 * application floating over this one (a chat bubble, a picture-in-picture
 * video, the permission dialog) pauses the activity without hiding it, and
 * the person still sees the camera.
 *
 * With the preview asked for, the session has a second output: a SurfaceView
 * placed first in the activity's layer, under Ayra's view, which is made
 * translucent. The camera draws its video there itself, in the analysis
 * stream's shape and at the camera's frame rate, turned upright by the
 * compositor and scaled to cover the window; Go never sees those pictures and
 * the video does not wait for the application.
 *
 * A black and white preview is a MonoPreview in place of the SurfaceView: a
 * GLSurfaceView that draws each picture without its colour. It sits behind
 * Ayra's view as the plain preview does (a TextureView would be in the
 * window, where Ayra's SurfaceView cuts its hole). Only the preview loses its
 * colour: the reader's pictures keep theirs. The zoom crops the sensor for every
 * output alike, so the reader sees the field the person sees.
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
	private boolean wantPreview, wantStabilization, wantMono;
	private int wantFps;
	/** The zoom and the exposure compensation asked for, kept across reopenings. */
	private float wantZoom = 1f, wantEv = 0f;

	// The preview: its view (touched on the main thread only), the surface it
	// gives once it has the size asked for, and that size.
	private View previewView;
	private boolean previewMono;
	private Surface previewSurface;
	private Size previewSize;
	private final View.OnLayoutChangeListener resized = new View.OnLayoutChangeListener() {
		@Override public void onLayoutChange(View v, int l, int t, int r, int b, int ol, int ot, int or, int ob) {
			if (r - l != or - ol || b - t != ob - ot) {
				cover();
			}
		}
	};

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
	private boolean configuring;
	private Range<Integer> fpsRange;
	private boolean stabilization;
	// What the open lens takes: its zoom (by ratio where the system has it, by
	// cropping the sensor otherwise) and its exposure compensation.
	private float maxZoom = 1f;
	private boolean zoomByRatio;
	private Rect activeArray;
	private Range<Integer> evRange;
	private Rational evStep;

	private AyraCamera() {}

	/** start asks for the camera at about width by height, on the lens facing. */
	public static void start(Context context, int width, int height, int facing) {
		instance.begin(context.getApplicationContext(), width, height, facing, false, 0, false, 1000, 0, false);
	}

	/**
	 * start asks for the camera at about width by height, on the lens facing,
	 * with the native preview under the window when preview is set, at about
	 * fps pictures a second (0: the camera's choice) and with the camera's
	 * video stabilization when stabilization is set and the lens has it.
	 */
	public static void start(Context context, int width, int height, int facing, boolean preview, int fps, boolean stabilization) {
		instance.begin(context.getApplicationContext(), width, height, facing, preview, fps, stabilization, 1000, 0, false);
	}

	/**
	 * start also opens with a zoom and an exposure compensation, given in
	 * thousandths (1000 is 1x, -1000 is -1 EV), and with the preview in black
	 * and white when mono is set.
	 */
	public static void start(Context context, int width, int height, int facing, boolean preview, int fps, boolean stabilization,
			int zoomMilli, int evMilli, boolean mono) {
		instance.begin(context.getApplicationContext(), width, height, facing, preview, fps, stabilization, zoomMilli, evMilli, mono);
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

	/** zoom changes the zoom, in thousandths: "" when done, or the reason it was not. */
	public static String zoom(int milli) {
		return instance.changeZoom(milli / 1000f);
	}

	/** exposure changes the exposure compensation, in thousandths of EV. */
	public static String exposure(int milli) {
		return instance.changeExposure(milli / 1000f);
	}

	/** monochrome shows the preview in black and white, or in colour. */
	public static String monochrome(boolean on) {
		return instance.changeMono(on);
	}

	private void begin(Context context, int width, int height, int lens, boolean preview, int fps, boolean stabilization,
			int zoomMilli, int evMilli, boolean mono) {
		boolean reopen;
		synchronized (lock) {
			app = context;
			reopen = wanted && (width != wantWidth || height != wantHeight || lens != facing
				|| preview != wantPreview || fps != wantFps || stabilization != wantStabilization
				|| (preview && mono != wantMono));
			if (reopen && preview && mono != wantMono) {
				previewSurface = null; // the view is exchanged, see changeMono
			}
			wantWidth = width;
			wantHeight = height;
			facing = lens;
			wantPreview = preview;
			wantFps = fps;
			wantStabilization = stabilization;
			wantMono = mono;
			wantZoom = Math.max(1f, zoomMilli / 1000f);
			wantEv = evMilli / 1000f;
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
		} else {
			applyControls();
		}
		openWhenAllowed();
	}

	private void end() {
		synchronized (lock) {
			wanted = false;
			torch = false;
			wantPreview = false;
			// The view goes away on the main thread, later: a camera opened
			// before then must not take its surface, which is about to end.
			previewSurface = null;
		}
		close();
		main.post(new Runnable() {
			@Override public void run() {
				detachPreview();
			}
		});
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

	private String changeZoom(float ratio) {
		synchronized (lock) {
			if (!wanted) {
				return "not_running";
			}
			wantZoom = Math.max(1f, ratio);
		}
		return applyControls();
	}

	private String changeExposure(float ev) {
		synchronized (lock) {
			if (!wanted) {
				return "not_running";
			}
			if (camera != null && evRange == null) {
				return "no_exposure";
			}
			wantEv = ev;
		}
		return applyControls();
	}

	private String changeMono(boolean on) {
		boolean reopen;
		synchronized (lock) {
			if (!wanted) {
				return "not_running";
			}
			if (on == wantMono) {
				return "";
			}
			wantMono = on;
			// The preview's view is exchanged: the session is made again with
			// the other surface, never with the old one, which ends with its view.
			reopen = wantPreview;
			if (reopen) {
				previewSurface = null;
			}
		}
		if (reopen) {
			close();
			openWhenAllowed();
		}
		return "";
	}

	/**
	 * applyControls sends the zoom, the exposure and the torch asked for to a
	 * running session: "" when done or when there is no session yet (the next
	 * one takes them), or the reason it failed.
	 */
	private String applyControls() {
		CameraCaptureSession s;
		CaptureRequest.Builder b;
		synchronized (lock) {
			s = session;
			b = request;
			if (s == null || b == null) {
				return "";
			}
			controls(b);
		}
		try {
			s.setRepeatingRequest(b.build(), null, handler);
		} catch (CameraAccessException | IllegalStateException e) {
			return String.valueOf(e.getMessage());
		}
		return "";
	}

	/** controls writes the zoom and the exposure asked for into b. Lock held. */
	private void controls(CaptureRequest.Builder b) {
		float z = Math.max(1f, Math.min(wantZoom, maxZoom));
		if (zoomByRatio && Build.VERSION.SDK_INT >= 30) {
			b.set(CaptureRequest.CONTROL_ZOOM_RATIO, z);
		} else if (activeArray != null) {
			int w = Math.round(activeArray.width() / z), h = Math.round(activeArray.height() / z);
			int x = activeArray.left + (activeArray.width() - w) / 2, y = activeArray.top + (activeArray.height() - h) / 2;
			b.set(CaptureRequest.SCALER_CROP_REGION, new Rect(x, y, x + w, y + h));
		}
		if (evRange != null && evStep != null && evStep.floatValue() > 0) {
			int steps = Math.round(wantEv / evStep.floatValue());
			b.set(CaptureRequest.CONTROL_AE_EXPOSURE_COMPENSATION, Math.max(evRange.getLower(), Math.min(evRange.getUpper(), steps)));
		}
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

	@Override public void onActivityStarted(Activity activity) {
		reopen();
	}

	@Override public void onActivityResumed(Activity activity) {
		// Back from the permission dialog, or from a camera another
		// application took while this one was paused.
		reopen();
	}

	private void reopen() {
		boolean want;
		synchronized (lock) {
			want = wanted;
		}
		if (want) {
			openWhenAllowed();
		}
	}

	/**
	 * onActivityStopped releases the camera: the application is hidden. A
	 * pause alone keeps it running (see the class's comment).
	 */
	@Override public void onActivityStopped(Activity activity) {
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
	@Override public void onActivityPaused(Activity activity) {}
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

			if (wantPreview && map != null) {
				previewSize = pickPreview(map.getOutputSizes(SurfaceHolder.class), size);
				final Size want = previewSize;
				final boolean mono = wantMono;
				main.post(new Runnable() {
					@Override public void run() {
						attachPreview(want, mono);
					}
				});
			} else {
				previewSize = null;
			}
			fpsRange = pickFps(chars.get(CameraCharacteristics.CONTROL_AE_AVAILABLE_TARGET_FPS_RANGES), wantFps);
			lens(chars);
			stabilization = false;
			int[] modes = chars.get(CameraCharacteristics.CONTROL_AVAILABLE_VIDEO_STABILIZATION_MODES);
			if (wantStabilization && modes != null) {
				for (int m : modes) {
					stabilization |= m == CameraMetadata.CONTROL_VIDEO_STABILIZATION_MODE_ON;
				}
			}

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

	/**
	 * lens reads what the lens takes: its zoom range (CONTROL_ZOOM_RATIO from
	 * Android 11, the sensor's crop before; never below 1x, which would move to
	 * an ultra-wide lens and shrink the plate) and its exposure compensation.
	 * Lock held.
	 */
	private void lens(CameraCharacteristics chars) {
		maxZoom = 1f;
		zoomByRatio = false;
		activeArray = chars.get(CameraCharacteristics.SENSOR_INFO_ACTIVE_ARRAY_SIZE);
		if (Build.VERSION.SDK_INT >= 30) {
			Range<Float> ratio = chars.get(CameraCharacteristics.CONTROL_ZOOM_RATIO_RANGE);
			if (ratio != null && ratio.getUpper() > 1f) {
				zoomByRatio = true;
				maxZoom = ratio.getUpper();
			}
		}
		if (!zoomByRatio) {
			Float digital = chars.get(CameraCharacteristics.SCALER_AVAILABLE_MAX_DIGITAL_ZOOM);
			if (digital != null && digital > 1f && activeArray != null) {
				maxZoom = digital;
			}
		}
		evRange = chars.get(CameraCharacteristics.CONTROL_AE_COMPENSATION_RANGE);
		evStep = chars.get(CameraCharacteristics.CONTROL_AE_COMPENSATION_STEP);
		if (evRange != null && evRange.getLower() == 0 && evRange.getUpper() == 0) {
			evRange = null;
		}
	}

	/** forget drops a device that went away, if it is still the one held. */
	private void forget(CameraDevice device) {
		synchronized (lock) {
			if (camera == device || camera == null) {
				camera = null;
				session = null;
				request = null;
				opening = false;
				configuring = false;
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
		final List<Surface> outputs = new ArrayList<>();
		synchronized (lock) {
			if (!wanted || reader == null) {
				device.close();
				opening = false;
				return;
			}
			camera = device;
			if (session != null || configuring) {
				return;
			}
			if (previewSize != null && previewSurface == null) {
				return; // configured again when the preview's surface arrives
			}
			configuring = true;
			outputs.add(reader.getSurface());
			if (previewSize != null) {
				outputs.add(previewSurface);
			}
		}
		try {
			device.createCaptureSession(outputs, new CameraCaptureSession.StateCallback() {
				@Override public void onConfigured(CameraCaptureSession s) {
					try {
						CaptureRequest.Builder b = device.createCaptureRequest(CameraDevice.TEMPLATE_PREVIEW);
						boolean light;
						synchronized (lock) {
							configuring = false;
							if (camera != device || reader == null) {
								s.close();
								return;
							}
							session = s;
							request = b;
							for (Surface out : outputs) {
								b.addTarget(out);
							}
							light = torch && hasTorch;
							controls(b);
						}
						// The camera's own continuous focus, as the phone's
						// camera application has it: a point fixed in the
						// middle focuses on what is behind the plate.
						b.set(CaptureRequest.CONTROL_AF_MODE, CaptureRequest.CONTROL_AF_MODE_CONTINUOUS_PICTURE);
						b.set(CaptureRequest.CONTROL_AE_MODE, CaptureRequest.CONTROL_AE_MODE_ON);
						if (fpsRange != null) {
							b.set(CaptureRequest.CONTROL_AE_TARGET_FPS_RANGE, fpsRange);
						}
						if (stabilization) {
							b.set(CaptureRequest.CONTROL_VIDEO_STABILIZATION_MODE, CaptureRequest.CONTROL_VIDEO_STABILIZATION_MODE_ON);
						}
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
						configuring = false;
					}
					report(FAILED, "error", "the camera refused the configuration");
				}
			}, handler);
		} catch (CameraAccessException | IllegalStateException | IllegalArgumentException e) {
			synchronized (lock) {
				opening = false;
				configuring = false;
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
			configuring = false;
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

	// ---- preview ---------------------------------------------------------

	/** pickPreview chooses the largest preview size of the analysis stream's shape, up to 1920 a side. */
	private static Size pickPreview(Size[] sizes, Size analysis) {
		if (sizes == null || sizes.length == 0) {
			return analysis;
		}
		double aspect = (double) analysis.getWidth() / analysis.getHeight();
		Size best = null;
		for (Size s : sizes) {
			if (Math.abs((double) s.getWidth() / s.getHeight() - aspect) > 0.01 || s.getWidth() > 1920 || s.getHeight() > 1920) {
				continue;
			}
			if (best == null || (long) s.getWidth() * s.getHeight() > (long) best.getWidth() * best.getHeight()) {
				best = s;
			}
		}
		return best != null ? best : analysis;
	}

	/**
	 * pickFps chooses the frame-rate range that ends at fps with the highest
	 * floor -- fixed at fps when the lens has it, which keeps each exposure
	 * short enough for a moving plate -- or null for the camera's choice.
	 */
	private static Range<Integer> pickFps(Range<Integer>[] ranges, int fps) {
		if (fps <= 0 || ranges == null) {
			return null;
		}
		Range<Integer> best = null;
		for (Range<Integer> r : ranges) {
			if (r.getUpper() != fps) {
				continue;
			}
			if (best == null || r.getLower() > best.getLower()) {
				best = r;
			}
		}
		return best;
	}

	/**
	 * attachPreview puts the preview's view under Ayra's: a SurfaceView, or a
	 * MonoPreview drawn without colour when mono is set. Main thread.
	 */
	private void attachPreview(Size size, boolean mono) {
		boolean want;
		synchronized (lock) {
			want = wanted && wantPreview && size.equals(previewSize) && mono == wantMono;
		}
		Activity activity = Ayra.currentActivity();
		if (!want || !(activity instanceof AyraActivity)) {
			return;
		}
		final FrameLayout layer = ((AyraActivity) activity).layer;
		if (previewView != null && (previewView.getParent() != layer || previewMono != mono)) {
			detachPreview(previewView.getParent() == layer);
		}
		if (previewView == null) {
			previewMono = mono;
			if (mono) {
				previewView = new MonoPreview(activity, size.getWidth(), size.getHeight(), new MonoPreview.Ready() {
					@Override public void ready(Surface surface, int width, int height) {
						previewReady(surface, width, height);
					}
				});
			} else {
				SurfaceView view = new SurfaceView(activity);
				view.getHolder().addCallback(new SurfaceHolder.Callback() {
					@Override public void surfaceCreated(SurfaceHolder holder) {}
					@Override public void surfaceChanged(SurfaceHolder holder, int format, int width, int height) {
						previewReady(holder.getSurface(), width, height);
					}
					@Override public void surfaceDestroyed(SurfaceHolder holder) {
						synchronized (lock) {
							previewSurface = null;
						}
					}
				});
				previewView = view;
			}
			layer.addView(previewView, 0, new FrameLayout.LayoutParams(1, 1, Gravity.CENTER));
			layer.addOnLayoutChangeListener(resized);
			for (int i = 0; i < layer.getChildCount(); i++) {
				if (layer.getChildAt(i) instanceof AyraView) {
					((AyraView) layer.getChildAt(i)).setTranslucent(true);
				}
			}
		}
		if (!(previewView instanceof MonoPreview)) {
			((SurfaceView) previewView).getHolder().setFixedSize(size.getWidth(), size.getHeight());
		}
		cover();
	}

	/** detachPreview takes the preview's view away and makes Ayra's opaque again. Main thread. */
	private void detachPreview() {
		detachPreview(false);
	}

	/**
	 * detachPreview(replacing) takes the preview's view away; replacing keeps
	 * Ayra's view translucent for the view that takes its place. Main thread.
	 */
	private void detachPreview(boolean replacing) {
		if (previewView == null) {
			return;
		}
		if (previewView.getParent() instanceof FrameLayout) {
			FrameLayout layer = (FrameLayout) previewView.getParent();
			layer.removeView(previewView);
			layer.removeOnLayoutChangeListener(resized);
			for (int i = 0; i < layer.getChildCount() && !replacing; i++) {
				if (layer.getChildAt(i) instanceof AyraView) {
					((AyraView) layer.getChildAt(i)).setTranslucent(false);
				}
			}
		}
		if (previewView instanceof MonoPreview) {
			((MonoPreview) previewView).release();
		}
		previewView = null;
		synchronized (lock) {
			previewSurface = null;
		}
	}

	/**
	 * cover sizes the preview's view so that the picture, turned upright by
	 * the compositor, fills the layer without being stretched: the view has the
	 * picture's shape, is at least as large as the layer and is centred, and
	 * the layer cuts what overflows. Main thread.
	 *
	 * A MonoPreview draws the picture as the device holds it in its natural
	 * orientation; it is told the display's rotation to turn it back.
	 */
	private void cover() {
		View view = previewView;
		Size size;
		int lens;
		synchronized (lock) {
			size = previewSize;
			lens = openFacing;
		}
		if (view == null || size == null || !(view.getParent() instanceof View)) {
			return;
		}
		View layer = (View) view.getParent();
		int lw = layer.getWidth(), lh = layer.getHeight();
		if (lw == 0 || lh == 0) {
			return;
		}
		int turn = rotation(lens);
		double pw = turn % 180 == 0 ? size.getWidth() : size.getHeight();
		double ph = turn % 180 == 0 ? size.getHeight() : size.getWidth();
		double scale = Math.max(lw / pw, lh / ph);
		int vw = (int) Math.ceil(pw * scale), vh = (int) Math.ceil(ph * scale);
		FrameLayout.LayoutParams lp = (FrameLayout.LayoutParams) view.getLayoutParams();
		if (lp.width != vw || lp.height != vh) {
			lp.width = vw;
			lp.height = vh;
			lp.gravity = Gravity.CENTER;
			view.setLayoutParams(lp);
		}
		if (view instanceof MonoPreview) {
			((MonoPreview) view).display = displayRotation();
		}
	}

	/** previewReady takes the preview's surface once it has the size the camera writes. */
	private void previewReady(Surface surface, int width, int height) {
		final CameraDevice device;
		synchronized (lock) {
			if (previewSize == null || width != previewSize.getWidth() || height != previewSize.getHeight()) {
				return; // the fixed size has not been applied yet
			}
			previewSurface = surface;
			device = camera;
		}
		if (device != null && handler != null) {
			handler.post(new Runnable() {
				@Override public void run() {
					configure(device);
				}
			});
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
		int display = displayRotation();
		if (lens == FRONT) {
			return (sensorOrientation + display) % 360;
		}
		return (sensorOrientation - display + 360) % 360;
	}

	/** displayRotation is how many degrees the display is turned from its natural orientation. */
	private static int displayRotation() {
		Activity activity = Ayra.currentActivity();
		if (activity == null) {
			return 0;
		}
		Display d = Build.VERSION.SDK_INT >= 30 ? activity.getDisplay() : activity.getWindowManager().getDefaultDisplay();
		if (d == null) {
			return 0;
		}
		switch (d.getRotation()) {
			case Surface.ROTATION_90: return 90;
			case Surface.ROTATION_180: return 180;
			case Surface.ROTATION_270: return 270;
		}
		return 0;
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
		int lens, width = 0, height = 0, zoom = 0;
		boolean light, exposure;
		synchronized (lock) {
			lens = camera != null || opening ? openFacing : facing;
			light = hasTorch;
			exposure = evRange != null;
			if (state == RUNNING && reader != null) {
				width = reader.getWidth();
				height = reader.getHeight();
				zoom = Math.round(maxZoom * 1000);
			}
		}
		onStatus(state, lens, width, height, light, zoom, exposure, true, code, detail);
	}

	/** onFrame is implemented in Go (camera/export_android.go). */
	private static native void onFrame(ByteBuffer y, ByteBuffer u, ByteBuffer v,
		int yRowStride, int uvRowStride, int uvPixelStride, int width, int height, int rotation, int facing, long timestampNanos);

	/** onStatus is implemented in Go (camera/export_android.go). */
	private static native void onStatus(int state, int facing, int width, int height, boolean torch,
		int maxZoomMilli, boolean exposure, boolean monochrome, String code, String detail);
}
