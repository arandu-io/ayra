package io.arandu.ayra.camera;

import android.content.Context;
import android.graphics.SurfaceTexture;
import android.hardware.display.DisplayManager;
import android.opengl.GLES11Ext;
import android.opengl.GLES20;
import android.opengl.GLSurfaceView;
import android.opengl.Matrix;
import android.os.Handler;
import android.os.Looper;
import android.view.Display;
import android.view.Surface;

import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.FloatBuffer;

import javax.microedition.khronos.egl.EGLConfig;
import javax.microedition.khronos.opengles.GL10;

/**
 * MonoPreview is the camera's preview in black and white: the camera writes
 * into a SurfaceTexture, and each picture is drawn on a GLSurfaceView with its
 * colour taken out (BT.601 luma). Being a SurfaceView, it sits behind Ayra's
 * view exactly as the plain preview does; only what the person sees loses its
 * colour, the reader's ImageReader is another output of the session.
 *
 * The SurfaceTexture's transform stands the picture as the device holds it in
 * its natural orientation; a turned display turns it back by its rotation. A
 * display listener follows the rotation, half turns included, which change no
 * size and so lay nothing out again.
 */
final class MonoPreview extends GLSurfaceView implements GLSurfaceView.Renderer, SurfaceTexture.OnFrameAvailableListener, DisplayManager.DisplayListener {
	/** Ready hears the surface the camera writes into, each time it is (re)made. */
	interface Ready {
		void ready(Surface surface, int width, int height);
	}

	private static final String VERTEX =
		"attribute vec4 aPos;\n" +
		"attribute vec4 aTex;\n" +
		"uniform mat4 uTex;\n" +
		"varying vec2 vTex;\n" +
		"void main() {\n" +
		"  gl_Position = aPos;\n" +
		"  vTex = (uTex * aTex).xy;\n" +
		"}\n";

	private static final String FRAGMENT =
		"#extension GL_OES_EGL_image_external : require\n" +
		"precision mediump float;\n" +
		"varying vec2 vTex;\n" +
		"uniform samplerExternalOES sTex;\n" +
		"void main() {\n" +
		"  float l = dot(texture2D(sTex, vTex).rgb, vec3(0.299, 0.587, 0.114));\n" +
		"  gl_FragColor = vec4(l, l, l, 1.0);\n" +
		"}\n";

	private final int bufferWidth, bufferHeight;
	private final Ready ready;
	private final FloatBuffer quad;
	private final float[] st = new float[16], turn = new float[16], tex = new float[16];

	/** display is the display's rotation in degrees, set by the main thread. */
	volatile int display;

	private DisplayManager displays;

	// The GL thread's, and the main thread's once that thread has ended.
	private volatile SurfaceTexture texture;
	private volatile Surface surface;
	private int program, aPos, aTex, uTex;

	MonoPreview(Context context, int bufferWidth, int bufferHeight, Ready ready) {
		super(context);
		this.bufferWidth = bufferWidth;
		this.bufferHeight = bufferHeight;
		this.ready = ready;
		// x, y, u, v: a strip of two triangles over the whole view.
		float[] corners = {
			-1, -1, 0, 0,
			1, -1, 1, 0,
			-1, 1, 0, 1,
			1, 1, 1, 1,
		};
		quad = ByteBuffer.allocateDirect(corners.length * 4).order(ByteOrder.nativeOrder()).asFloatBuffer();
		quad.put(corners).position(0);
		setEGLContextClientVersion(2);
		setPreserveEGLContextOnPause(true);
		setRenderer(this);
		setRenderMode(RENDERMODE_WHEN_DIRTY);
	}

	@Override protected void onAttachedToWindow() {
		super.onAttachedToWindow();
		displays = (DisplayManager) getContext().getSystemService(Context.DISPLAY_SERVICE);
		if (displays != null) {
			displays.registerDisplayListener(this, new Handler(Looper.getMainLooper()));
		}
		turned();
	}

	@Override protected void onDetachedFromWindow() {
		if (displays != null) {
			displays.unregisterDisplayListener(this);
			displays = null;
		}
		super.onDetachedFromWindow();
	}

	@Override public void onDisplayAdded(int id) {}

	@Override public void onDisplayRemoved(int id) {}

	@Override public void onDisplayChanged(int id) {
		Display d = getDisplay();
		if (d != null && d.getDisplayId() == id) {
			turned();
		}
	}

	/** turned reads the display's rotation again and draws the last picture turned. */
	private void turned() {
		Display d = getDisplay();
		if (d == null) {
			return;
		}
		int degrees = 0;
		switch (d.getRotation()) {
			case Surface.ROTATION_90: degrees = 90; break;
			case Surface.ROTATION_180: degrees = 180; break;
			case Surface.ROTATION_270: degrees = 270; break;
		}
		if (degrees != display) {
			display = degrees;
			requestRender();
		}
	}

	@Override public void onSurfaceCreated(GL10 unused, EGLConfig config) {
		int[] id = new int[1];
		GLES20.glGenTextures(1, id, 0);
		GLES20.glBindTexture(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, id[0]);
		GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_MIN_FILTER, GLES20.GL_LINEAR);
		GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_MAG_FILTER, GLES20.GL_LINEAR);
		GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_WRAP_S, GLES20.GL_CLAMP_TO_EDGE);
		GLES20.glTexParameteri(GLES11Ext.GL_TEXTURE_EXTERNAL_OES, GLES20.GL_TEXTURE_WRAP_T, GLES20.GL_CLAMP_TO_EDGE);
		program = link(VERTEX, FRAGMENT);
		aPos = GLES20.glGetAttribLocation(program, "aPos");
		aTex = GLES20.glGetAttribLocation(program, "aTex");
		uTex = GLES20.glGetUniformLocation(program, "uTex");
		if (surface != null) {
			surface.release();
		}
		if (texture != null) {
			texture.release();
		}
		texture = new SurfaceTexture(id[0]);
		texture.setDefaultBufferSize(bufferWidth, bufferHeight);
		texture.setOnFrameAvailableListener(this);
		surface = new Surface(texture);
	}

	@Override public void onSurfaceChanged(GL10 unused, int width, int height) {
		GLES20.glViewport(0, 0, width, height);
		// The view's surface is (re)made: the camera's surface is announced
		// again, so a session opened after a trip to the background finds it.
		if (surface != null) {
			ready.ready(surface, bufferWidth, bufferHeight);
		}
	}

	@Override public void onDrawFrame(GL10 unused) {
		if (texture == null) {
			return;
		}
		texture.updateTexImage();
		texture.getTransformMatrix(st);
		Matrix.setIdentityM(turn, 0);
		int d = display;
		if (d != 0) {
			Matrix.translateM(turn, 0, 0.5f, 0.5f, 0);
			Matrix.rotateM(turn, 0, -d, 0, 0, 1);
			Matrix.translateM(turn, 0, -0.5f, -0.5f, 0);
		}
		Matrix.multiplyMM(tex, 0, st, 0, turn, 0);
		GLES20.glUseProgram(program);
		quad.position(0);
		GLES20.glVertexAttribPointer(aPos, 2, GLES20.GL_FLOAT, false, 16, quad);
		GLES20.glEnableVertexAttribArray(aPos);
		quad.position(2);
		GLES20.glVertexAttribPointer(aTex, 2, GLES20.GL_FLOAT, false, 16, quad);
		GLES20.glEnableVertexAttribArray(aTex);
		GLES20.glUniformMatrix4fv(uTex, 1, false, tex, 0);
		GLES20.glDrawArrays(GLES20.GL_TRIANGLE_STRIP, 0, 4);
	}

	@Override public void onFrameAvailable(SurfaceTexture t) {
		requestRender();
	}

	/**
	 * release frees the camera's surface. Main thread, once the view is off
	 * the window: its GL thread has ended, so nothing else touches them.
	 */
	void release() {
		if (surface != null) {
			surface.release();
			surface = null;
		}
		if (texture != null) {
			texture.release();
			texture = null;
		}
	}

	private static int link(String vertex, String fragment) {
		int p = GLES20.glCreateProgram();
		GLES20.glAttachShader(p, shader(GLES20.GL_VERTEX_SHADER, vertex));
		GLES20.glAttachShader(p, shader(GLES20.GL_FRAGMENT_SHADER, fragment));
		GLES20.glLinkProgram(p);
		return p;
	}

	private static int shader(int kind, String source) {
		int s = GLES20.glCreateShader(kind);
		GLES20.glShaderSource(s, source);
		GLES20.glCompileShader(s);
		return s;
	}
}
