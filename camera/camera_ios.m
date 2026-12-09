@import AVFoundation;
@import CoreMedia;
@import CoreVideo;
@import UIKit;

#include "_cgo_export.h"
#include "camera_ios.h"

// The iOS half of the live camera: an AVCaptureSession delivering bi-planar
// 4:2:0 full-range pictures to a delegate on a serial queue of its own, handed
// to Go by pointer while the pixel buffer is locked. Every change to the session
// is made on that queue, so the delegate and the controls never meet.

// The states and lenses, in the order of camera.State and camera.Facing.
enum { AYRA_IDLE = 0, AYRA_NEEDS_PERMISSION = 1, AYRA_OPENING = 2, AYRA_RUNNING = 3, AYRA_PAUSED = 4, AYRA_FAILED = 5 };
enum { AYRA_BACK = 0, AYRA_FRONT = 1 };

static void *const queueKey = (void *)&queueKey;

@interface AyraCamera : NSObject <AVCaptureVideoDataOutputSampleBufferDelegate>
@property(nonatomic, strong) dispatch_queue_t queue;
@property(nonatomic, strong) AVCaptureSession *session;
@property(nonatomic, strong) AVCaptureDevice *device;
@property(nonatomic, strong) AVCaptureConnection *connection;
@property(nonatomic) int width, height, facing, fps;
@property(nonatomic) float zoom, ev; // asked for, kept across reopenings
@property(nonatomic) BOOL wanted, torch, observing, preview, stabilization;
@property(nonatomic, strong) AVCaptureVideoPreviewLayer *previewLayer; // main thread only
@property(nonatomic) AVCaptureVideoOrientation orientation;
@end

@implementation AyraCamera

+ (instancetype)shared {
	static AyraCamera *camera;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		camera = [[AyraCamera alloc] init];
		camera.queue = dispatch_queue_create("io.arandu.ayra.camera", DISPATCH_QUEUE_SERIAL);
		dispatch_queue_set_specific(camera.queue, queueKey, queueKey, NULL);
		camera.orientation = AVCaptureVideoOrientationPortrait;
	});
	return camera;
}

// sync runs block on the camera's queue and waits, or runs it in place when the
// caller is already on it (a handler that asks for the torch).
- (void)sync:(dispatch_block_t)block {
	if (dispatch_get_specific(queueKey) == queueKey) {
		block();
	} else {
		dispatch_sync(self.queue, block);
	}
}

- (void)report:(int)state code:(const char *)code detail:(NSString *)detail {
	int width = 0, height = 0, zoom = 0;
	if (state == AYRA_RUNNING && self.device != nil) {
		CMVideoDimensions d = CMVideoFormatDescriptionGetDimensions(self.device.activeFormat.formatDescription);
		width = d.width;
		height = d.height;
		zoom = (int)lround([self maxZoom] * 1000);
	}
	int torch = self.device != nil && self.device.hasTorch;
	int exposure = self.device != nil && self.device.maxExposureTargetBias > self.device.minExposureTargetBias;
	ayraCameraStatus(state, self.facing, width, height, torch, zoom, exposure,
		(char *)(code ? code : ""), (char *)(detail ? detail.UTF8String : ""));
}

- (void)observe {
	if (self.observing) {
		return;
	}
	self.observing = YES;
	NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
	__weak AyraCamera *weak = self;
	[center addObserverForName:UIDeviceOrientationDidChangeNotification object:nil queue:nil usingBlock:^(NSNotification *note) {
		UIDeviceOrientation o = [UIDevice currentDevice].orientation;
		dispatch_async(weak.queue, ^{ [weak turn:o]; });
	}];
	[center addObserverForName:AVCaptureSessionWasInterruptedNotification object:nil queue:nil usingBlock:^(NSNotification *note) {
		dispatch_async(weak.queue, ^{
			if (note.object == weak.session) {
				[weak report:AYRA_PAUSED code:"" detail:nil];
			}
		});
	}];
	[center addObserverForName:AVCaptureSessionInterruptionEndedNotification object:nil queue:nil usingBlock:^(NSNotification *note) {
		dispatch_async(weak.queue, ^{
			if (note.object == weak.session) {
				[weak report:AYRA_RUNNING code:"" detail:nil];
			}
		});
	}];
	dispatch_async(dispatch_get_main_queue(), ^{
		[[UIDevice currentDevice] beginGeneratingDeviceOrientationNotifications];
	});
}

// turn follows the device: the connection turns the pictures upright, so Go
// is always handed them with a rotation of 0. A face-up or unknown orientation
// keeps the last one.
- (void)turn:(UIDeviceOrientation)o {
	switch (o) {
	case UIDeviceOrientationPortrait: self.orientation = AVCaptureVideoOrientationPortrait; break;
	case UIDeviceOrientationPortraitUpsideDown: self.orientation = AVCaptureVideoOrientationPortraitUpsideDown; break;
	case UIDeviceOrientationLandscapeLeft: self.orientation = AVCaptureVideoOrientationLandscapeRight; break;
	case UIDeviceOrientationLandscapeRight: self.orientation = AVCaptureVideoOrientationLandscapeLeft; break;
	default: return;
	}
	if (self.connection.isVideoOrientationSupported) {
		self.connection.videoOrientation = self.orientation;
	}
	AVCaptureVideoOrientation turned = self.orientation;
	dispatch_async(dispatch_get_main_queue(), ^{
		[self layoutPreview:turned];
	});
}

// The window's root view, which holds the application's drawing view.
static UIView *rootView(void) {
	for (UIWindow *w in [UIApplication sharedApplication].windows) {
		if (w.isKeyWindow && w.rootViewController.view != nil) {
			return w.rootViewController.view;
		}
	}
	return nil;
}

__attribute__((weak)) extern void ayra_window_set_translucent(int on);

// attachPreview puts a preview layer of the session under the application's
// view and makes that view see-through. Main thread.
- (void)attachPreview:(AVCaptureSession *)session orientation:(AVCaptureVideoOrientation)o {
	UIView *root = rootView();
	if (root == nil) {
		return;
	}
	if (self.previewLayer == nil) {
		self.previewLayer = [AVCaptureVideoPreviewLayer layerWithSession:session];
		self.previewLayer.videoGravity = AVLayerVideoGravityResizeAspectFill;
		[root.layer insertSublayer:self.previewLayer atIndex:0];
		for (UIView *v in root.subviews) {
			v.opaque = NO;
			v.layer.opaque = NO;
			v.backgroundColor = [UIColor clearColor];
		}
		if (ayra_window_set_translucent != NULL) {
			ayra_window_set_translucent(1);
		}
	}
	self.previewLayer.session = session;
	[self layoutPreview:o];
}

- (void)layoutPreview:(AVCaptureVideoOrientation)o {
	UIView *root = rootView();
	if (self.previewLayer == nil || root == nil) {
		return;
	}
	self.previewLayer.frame = root.bounds;
	AVCaptureConnection *c = self.previewLayer.connection;
	if (c.isVideoOrientationSupported) {
		c.videoOrientation = o;
	}
}

- (void)detachPreview {
	if (self.previewLayer == nil) {
		return;
	}
	[self.previewLayer removeFromSuperlayer];
	self.previewLayer = nil;
	UIView *root = rootView();
	for (UIView *v in root.subviews) {
		v.opaque = YES;
		v.layer.opaque = YES;
	}
	if (ayra_window_set_translucent != NULL) {
		ayra_window_set_translucent(0);
	}
}

- (void)begin {
	[self observe];
	AVAuthorizationStatus status = [AVCaptureDevice authorizationStatusForMediaType:AVMediaTypeVideo];
	if (status == AVAuthorizationStatusAuthorized) {
		[self open];
		return;
	}
	if (status != AVAuthorizationStatusNotDetermined) {
		[self report:AYRA_FAILED code:"permission_denied" detail:nil];
		return;
	}
	[self report:AYRA_NEEDS_PERMISSION code:"" detail:nil];
	[AVCaptureDevice requestAccessForMediaType:AVMediaTypeVideo completionHandler:^(BOOL granted) {
		dispatch_async(self.queue, ^{
			if (!self.wanted) {
				return;
			}
			if (granted) {
				[self open];
			} else {
				[self report:AYRA_FAILED code:"permission_denied" detail:nil];
			}
		});
	}];
}

- (NSString *)presetFor:(int)width height:(int)height {
	int side = MAX(width, height);
	if (side >= 3840) {
		return AVCaptureSessionPreset3840x2160;
	}
	if (side >= 1920) {
		return AVCaptureSessionPreset1920x1080;
	}
	if (side >= 1280) {
		return AVCaptureSessionPreset1280x720;
	}
	return AVCaptureSessionPreset640x480;
}

- (void)open {
	if (self.session != nil || !self.wanted) {
		return;
	}
	[self report:AYRA_OPENING code:"" detail:nil];
	AVCaptureDevicePosition position = self.facing == AYRA_FRONT ? AVCaptureDevicePositionFront : AVCaptureDevicePositionBack;
	AVCaptureDevice *device = [AVCaptureDevice defaultDeviceWithDeviceType:AVCaptureDeviceTypeBuiltInWideAngleCamera
	                                                             mediaType:AVMediaTypeVideo
	                                                              position:position];
	if (device == nil) {
		[self report:AYRA_FAILED code:"no_camera" detail:nil];
		return;
	}
	NSError *error = nil;
	AVCaptureDeviceInput *input = [AVCaptureDeviceInput deviceInputWithDevice:device error:&error];
	if (input == nil) {
		[self report:AYRA_FAILED code:"error" detail:error.localizedDescription];
		return;
	}
	AVCaptureSession *session = [[AVCaptureSession alloc] init];
	[session beginConfiguration];
	NSString *preset = [self presetFor:self.width height:self.height];
	if ([session canSetSessionPreset:preset]) {
		session.sessionPreset = preset;
	}
	AVCaptureVideoDataOutput *output = [[AVCaptureVideoDataOutput alloc] init];
	output.videoSettings = @{(id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_420YpCbCr8BiPlanarFullRange)};
	output.alwaysDiscardsLateVideoFrames = YES;
	[output setSampleBufferDelegate:self queue:self.queue];
	if (![session canAddInput:input] || ![session canAddOutput:output]) {
		[session commitConfiguration];
		[self report:AYRA_FAILED code:"error" detail:@"the capture session refused the camera"];
		return;
	}
	[session addInput:input];
	[session addOutput:output];
	if (self.fps > 0 && [device lockForConfiguration:nil]) {
		for (AVFrameRateRange *r in device.activeFormat.videoSupportedFrameRateRanges) {
			if (r.maxFrameRate >= self.fps && r.minFrameRate <= self.fps) {
				device.activeVideoMinFrameDuration = CMTimeMake(1, self.fps);
				device.activeVideoMaxFrameDuration = CMTimeMake(1, self.fps);
				break;
			}
		}
		[device unlockForConfiguration];
	}
	AVCaptureConnection *connection = [output connectionWithMediaType:AVMediaTypeVideo];
	if (self.stabilization && connection.isVideoStabilizationSupported) {
		connection.preferredVideoStabilizationMode = AVCaptureVideoStabilizationModeStandard;
	}
	if (connection.isVideoMirroringSupported) {
		connection.automaticallyAdjustsVideoMirroring = NO;
		connection.videoMirrored = NO; // what the sensor sees; a preview mirrors it
	}
	if (connection.isVideoOrientationSupported) {
		connection.videoOrientation = self.orientation;
	}
	[session commitConfiguration];

	self.session = session;
	self.device = device;
	self.connection = connection;
	if (self.preview) {
		AVCaptureVideoOrientation o = self.orientation;
		dispatch_async(dispatch_get_main_queue(), ^{
			[self attachPreview:session orientation:o];
		});
	}
	[session startRunning];
	if (self.torch) {
		[self light:YES];
	}
	[self controls];
	[self report:AYRA_RUNNING code:"" detail:nil];
}

- (void)close {
	[self.session stopRunning];
	self.session = nil;
	self.device = nil;
	self.connection = nil;
}

// maxZoom is the largest zoom offered: the format's digital zoom, held to
// what a plate still reads at.
- (CGFloat)maxZoom {
	if (self.device == nil) {
		return 1;
	}
	return MAX(1, self.device.activeFormat.videoMaxZoomFactor);
}

// controls applies the zoom and the exposure asked for. Camera's queue.
- (const char *)controls {
	AVCaptureDevice *device = self.device;
	if (device == nil) {
		return NULL; // applied when the camera opens
	}
	NSError *error = nil;
	if (![device lockForConfiguration:&error]) {
		return "controls_failed";
	}
	device.videoZoomFactor = MAX(1, MIN(self.zoom, [self maxZoom]));
	const char *answer = NULL;
	if (device.maxExposureTargetBias > device.minExposureTargetBias) {
		float ev = MAX(device.minExposureTargetBias, MIN(device.maxExposureTargetBias, self.ev));
		[device setExposureTargetBias:ev completionHandler:nil];
	} else if (self.ev != 0) {
		answer = "no_exposure";
	}
	[device unlockForConfiguration];
	return answer;
}

- (const char *)light:(BOOL)on {
	AVCaptureDevice *device = self.device;
	if (device == nil) {
		return NULL; // applied when the camera opens
	}
	if (!device.hasTorch) {
		return "no_torch";
	}
	NSError *error = nil;
	if (![device lockForConfiguration:&error]) {
		return "torch_failed";
	}
	device.torchMode = on ? AVCaptureTorchModeOn : AVCaptureTorchModeOff;
	[device unlockForConfiguration];
	return NULL;
}

- (void)captureOutput:(AVCaptureOutput *)output didOutputSampleBuffer:(CMSampleBufferRef)sample fromConnection:(AVCaptureConnection *)connection {
	CVPixelBufferRef pixels = CMSampleBufferGetImageBuffer(sample);
	if (pixels == NULL || CVPixelBufferGetPlaneCount(pixels) < 2) {
		return;
	}
	if (CVPixelBufferLockBaseAddress(pixels, kCVPixelBufferLock_ReadOnly) != kCVReturnSuccess) {
		return;
	}
	void *y = CVPixelBufferGetBaseAddressOfPlane(pixels, 0);
	void *uv = CVPixelBufferGetBaseAddressOfPlane(pixels, 1);
	size_t yStride = CVPixelBufferGetBytesPerRowOfPlane(pixels, 0);
	size_t uvStride = CVPixelBufferGetBytesPerRowOfPlane(pixels, 1);
	size_t yLen = yStride * CVPixelBufferGetHeightOfPlane(pixels, 0);
	size_t uvLen = uvStride * CVPixelBufferGetHeightOfPlane(pixels, 1);
	int width = (int)CVPixelBufferGetWidth(pixels);
	int height = (int)CVPixelBufferGetHeight(pixels);
	CMTime at = CMSampleBufferGetPresentationTimeStamp(sample);
	long long nanos = at.timescale > 0 ? (long long)(CMTimeGetSeconds(at) * 1e9) : 0;
	if (y != NULL && uv != NULL) {
		ayraCameraFrame(y, (int)yLen, uv, (int)uvLen, (int)yStride, (int)uvStride, width, height, self.facing, nanos);
	}
	CVPixelBufferUnlockBaseAddress(pixels, kCVPixelBufferLock_ReadOnly);
}

@end

void ayra_camera_start(int width, int height, int facing, int preview, int fps, int stabilization, int zoomMilli, int evMilli) {
	AyraCamera *c = [AyraCamera shared];
	dispatch_async(c.queue, ^{
		c.zoom = MAX(1, zoomMilli / 1000.0f);
		c.ev = evMilli / 1000.0f;
		BOOL reopen = c.session != nil && (c.width != width || c.height != height || c.facing != facing
			|| c.preview != (preview != 0) || c.fps != fps || c.stabilization != (stabilization != 0));
		c.width = width;
		c.height = height;
		c.facing = facing;
		c.preview = preview != 0;
		c.fps = fps;
		c.stabilization = stabilization != 0;
		c.wanted = YES;
		if (reopen) {
			[c close];
		} else {
			[c controls];
		}
		[c begin];
	});
}

void ayra_camera_stop(void) {
	AyraCamera *c = [AyraCamera shared];
	dispatch_async(c.queue, ^{
		c.wanted = NO;
		c.torch = NO;
		c.preview = NO;
		[c close];
		dispatch_async(dispatch_get_main_queue(), ^{
			[c detachPreview];
		});
		[c report:AYRA_IDLE code:"" detail:nil];
	});
}

const char *ayra_camera_facing(int facing) {
	AyraCamera *c = [AyraCamera shared];
	__block const char *answer = NULL;
	[c sync:^{
		if (!c.wanted) {
			answer = "not_running";
			return;
		}
		if (c.facing == facing) {
			return;
		}
		c.facing = facing;
		c.torch = NO;
		[c close];
		[c open];
	}];
	return answer;
}

const char *ayra_camera_torch(int on) {
	AyraCamera *c = [AyraCamera shared];
	__block const char *answer = NULL;
	[c sync:^{
		if (!c.wanted) {
			answer = "not_running";
			return;
		}
		c.torch = on != 0;
		answer = [c light:on != 0];
	}];
	return answer;
}

const char *ayra_camera_zoom(int milli) {
	AyraCamera *c = [AyraCamera shared];
	__block const char *answer = NULL;
	[c sync:^{
		if (!c.wanted) {
			answer = "not_running";
			return;
		}
		c.zoom = MAX(1, milli / 1000.0f);
		answer = [c controls];
	}];
	return answer;
}

const char *ayra_camera_exposure(int milli) {
	AyraCamera *c = [AyraCamera shared];
	__block const char *answer = NULL;
	[c sync:^{
		if (!c.wanted) {
			answer = "not_running";
			return;
		}
		c.ev = milli / 1000.0f;
		answer = [c controls];
	}];
	return answer;
}
